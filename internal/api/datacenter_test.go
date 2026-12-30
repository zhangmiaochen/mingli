package api_test

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"

	"mingli.local/platform/internal/modules/datacenter"
	"mingli.local/platform/internal/rules"
	core "mingli.local/platform/pkg/core/samplecalc"
)

// All fixtures in this file are synthetic (keys such as 明/地/甲 and fake
// sources). They only exercise validation, review, import, rollback and
// export; no real dictionary, classic or frequency data is seeded or imported.

type dcPage[T any] struct {
	Items []T `json:"items"`
	Total int `json:"total"`
}

type dcFieldErrorsDetails struct {
	FieldErrors []datacenter.FieldError `json:"fieldErrors"`
}

type dcImportErrorDetails struct {
	DatasetID string                  `json:"datasetId"`
	TotalRows int                     `json:"totalRows"`
	ValidRows int                     `json:"validRows"`
	ErrorRows int                     `json:"errorRows"`
	Errors    []datacenter.FieldError `json:"errors"`
}

type dcDatasetImpact struct {
	Dataset        datacenter.Dataset      `json:"dataset"`
	Rules          []rules.DataImpactRule  `json:"rules"`
	Modules        []string                `json:"modules"`
	AffectedFields []string                `json:"affectedFields"`
	PublishedRules int                     `json:"publishedRules"`
	AutoRecompute  bool                    `json:"autoRecompute"`
	History        rules.DataImpactHistory `json:"history"`
	Note           string                  `json:"note"`
}

type dcSourceAuthDetails struct {
	SourceID                    string `json:"sourceId"`
	SourceCode                  string `json:"sourceCode"`
	AuthorizationStatus         string `json:"authorizationStatus"`
	RequiredAuthorizationStatus string `json:"requiredAuthorizationStatus"`
	Hint                        string `json:"hint"`
}

type dcRecordIDDetails struct {
	RecordID     string `json:"recordId"`
	Version      int    `json:"version"`
	ReviewStatus string `json:"reviewStatus"`
}

func dcFieldsPresent(details dcFieldErrorsDetails, field, code string) bool {
	for _, item := range details.FieldErrors {
		if item.Field == field && item.Code == code {
			return true
		}
	}
	return false
}

func errorDetails[T any](t *testing.T, body []byte) (string, string, T) {
	t.Helper()
	var raw struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
			Details T      `json:"details"`
		} `json:"error"`
	}
	if err := json.Unmarshal(body, &raw); err != nil {
		t.Fatalf("decode error envelope: %v (%s)", err, body)
	}
	return raw.Error.Code, raw.Error.Message, raw.Error.Details
}

func mustStatus(t *testing.T, status int, body []byte, want int) {
	t.Helper()
	if status != want {
		t.Fatalf("status=%d want=%d body=%s", status, want, body)
	}
}

// upload sends a multipart import request. fileName == "" omits the file part.
func (e *testEnv) upload(client *http.Client, path string, fields map[string]string, fileName string, data []byte, csrf string) (int, []byte, http.Header) {
	e.t.Helper()
	var buffer bytes.Buffer
	writer := multipart.NewWriter(&buffer)
	if fileName != "" {
		part, err := writer.CreateFormFile("file", fileName)
		if err != nil {
			e.t.Fatalf("create multipart file: %v", err)
		}
		if _, err := part.Write(data); err != nil {
			e.t.Fatalf("write multipart file: %v", err)
		}
	}
	for key, value := range fields {
		if err := writer.WriteField(key, value); err != nil {
			e.t.Fatalf("write multipart field: %v", err)
		}
	}
	if err := writer.Close(); err != nil {
		e.t.Fatalf("close multipart: %v", err)
	}
	request, err := http.NewRequest(http.MethodPost, e.server.URL+path, &buffer)
	if err != nil {
		e.t.Fatalf("create multipart request: %v", err)
	}
	request.Header.Set("Content-Type", writer.FormDataContentType())
	if csrf != "" {
		request.Header.Set("X-CSRF-Token", csrf)
	}
	response, err := client.Do(request)
	if err != nil {
		e.t.Fatalf("POST %s: %v", path, err)
	}
	defer func() { _ = response.Body.Close() }()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		e.t.Fatalf("read multipart response: %v", err)
	}
	return response.StatusCode, body, response.Header
}

func (e *testEnv) getRaw(client *http.Client, path string) (int, []byte, http.Header) {
	e.t.Helper()
	request, err := http.NewRequest(http.MethodGet, e.server.URL+path, nil)
	if err != nil {
		e.t.Fatalf("create GET request: %v", err)
	}
	response, err := client.Do(request)
	if err != nil {
		e.t.Fatalf("GET %s: %v", path, err)
	}
	defer func() { _ = response.Body.Close() }()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		e.t.Fatalf("read GET response: %v", err)
	}
	return response.StatusCode, body, response.Header
}

func (e *testEnv) createSourceOK(client *http.Client, csrf string, input map[string]any) datacenter.Source {
	e.t.Helper()
	status, body := e.do(client, http.MethodPost, "/api/v1/admin/data/sources", input, csrf, nil)
	if status != http.StatusCreated {
		e.t.Fatalf("create source: %d %s", status, body)
	}
	return decode[datacenter.Source](e.t, body)
}

func (e *testEnv) createRecordOK(client *http.Client, csrf string, input map[string]any) datacenter.Record {
	e.t.Helper()
	status, body := e.do(client, http.MethodPost, "/api/v1/admin/data/records", input, csrf, nil)
	if status != http.StatusCreated {
		e.t.Fatalf("create record: %d %s", status, body)
	}
	return decode[datacenter.Record](e.t, body)
}

func (e *testEnv) createReviewer(admin *http.Client, csrf, email, password string) (*http.Client, sessionResponse) {
	e.t.Helper()
	e.createUser(admin, csrf, email, password, "只读审核员", []string{"reviewer"})
	return e.userLogin(email, password, "admin")
}

func (e *testEnv) createDataAdmin(admin *http.Client, csrf, email, password string) (*http.Client, sessionResponse) {
	e.t.Helper()
	e.createUser(admin, csrf, email, password, "数据管理员乙", []string{"data_admin"})
	return e.userLogin(email, password, "admin")
}

func sourceInput(code, name, kind, auth string) map[string]any {
	return map[string]any{
		"code": code, "name": name, "kind": kind, "publisher": "合成出版社",
		"licenseName": "合成许可", "licenseUrl": "https://example.test/license",
		"authorizationStatus": auth, "sourceVersion": "2026.1", "notes": "仅用于测试的合成来源",
	}
}

func dcHanziPayload(char string) map[string]any {
	return map[string]any{
		"char": char,
		"strokeSystems": []any{
			map[string]any{"system": "modern", "strokes": 8, "source": "合成现代规范"},
			map[string]any{"system": "kangxi", "strokes": 8, "source": "合成康熙字典"},
		},
		"categories": []any{"high_frequency", "name_common"},
		"wuxing": []any{
			map[string]any{"method": "meaning", "element": "火", "school": "合成流派甲", "source": "合成资料A"},
		},
	}
}

func dcHanziBody(datasetID, key, sourceID string, payload map[string]any) map[string]any {
	return map[string]any{"datasetId": datasetID, "key": key, "sourceId": sourceID, "payload": payload}
}

func dcStrokesJSON() string {
	return `[{"system":"modern","strokes":8,"source":"合成现代规范"},{"system":"kangxi","strokes":8,"source":"合成康熙字典"}]`
}

func dcWuxingJSON() string {
	return `[{"method":"meaning","element":"火","school":"合成流派甲","source":"合成资料A"}]`
}

func makeDCCSV(t *testing.T, rows [][]string) []byte {
	t.Helper()
	var buffer bytes.Buffer
	writer := csv.NewWriter(&buffer)
	if err := writer.WriteAll(rows); err != nil {
		t.Fatalf("write CSV fixture: %v", err)
	}
	return buffer.Bytes()
}

func makeDCXLSX(t *testing.T, rows [][]string) []byte {
	t.Helper()
	file := excelize.NewFile()
	defer func() { _ = file.Close() }()
	for index, row := range rows {
		cell, err := excelize.CoordinatesToCellName(1, index+1)
		if err != nil {
			t.Fatalf("xlsx cell: %v", err)
		}
		values := make([]any, len(row))
		for i, value := range row {
			values[i] = value
		}
		if err := file.SetSheetRow("Sheet1", cell, &values); err != nil {
			t.Fatalf("xlsx row: %v", err)
		}
	}
	buffer, err := file.WriteToBuffer()
	if err != nil {
		t.Fatalf("encode xlsx fixture: %v", err)
	}
	return buffer.Bytes()
}

func importFields(datasetID, format string, extra map[string]string) map[string]string {
	fields := map[string]string{"datasetId": datasetID, "format": format}
	for key, value := range extra {
		fields[key] = value
	}
	return fields
}

func dcMappingJSON(t *testing.T, mapping map[string]string) string {
	t.Helper()
	encoded, err := json.Marshal(mapping)
	if err != nil {
		t.Fatalf("marshal mapping: %v", err)
	}
	return string(encoded)
}

func dcRecordID(t *testing.T, env *testEnv, dataset, key string) string {
	t.Helper()
	var id string
	if err := env.db.Get(&id, `SELECT id FROM reference_records WHERE dataset_id = ? AND key = ?`, dataset, key); err != nil {
		t.Fatalf("find record %s/%s: %v", dataset, key, err)
	}
	return id
}

func TestDataCenterPermissionsCSRFAndSourceProtection(t *testing.T) {
	env := newTestEnv(t)
	admin, csrf := env.adminLogin()

	reviewer, reviewerSession := env.createReviewer(admin, csrf, "data-reviewer@example.test", "ReviewerPassw0rd-2026!")
	env.createUser(admin, csrf, "data-ruleadmin@example.test", "RuleAdminPassw0rd-2026!", "规则管理员", []string{"rule_admin"})
	ruleAdmin, _ := env.userLogin("data-ruleadmin@example.test", "RuleAdminPassw0rd-2026!", "admin")
	env.createUser(admin, csrf, "data-web@example.test", "WebPassw0rd-2026!", "普通用户", []string{"user"})
	anon := newClient(t)
	webUser, _ := env.userLogin("data-web@example.test", "WebPassw0rd-2026!", "user")

	// Anonymous and web sessions must not reach the admin data surface.
	status, body := env.do(anon, http.MethodGet, "/api/v1/admin/data/datasets", nil, "", nil)
	expectError(t, status, body, http.StatusUnauthorized, "unauthenticated")
	status, body = env.do(webUser, http.MethodGet, "/api/v1/admin/data/datasets", nil, "", nil)
	expectError(t, status, body, http.StatusUnauthorized, "unauthenticated")

	// A role without admin.data.read is forbidden.
	status, body = env.do(ruleAdmin, http.MethodGet, "/api/v1/admin/data/datasets", nil, "", nil)
	expectError(t, status, body, http.StatusForbidden, "forbidden")
	status, body = env.do(ruleAdmin, http.MethodGet, "/api/v1/admin/data/sources", nil, "", nil)
	expectError(t, status, body, http.StatusForbidden, "forbidden")

	// Reviewer has admin.data.read but not admin.data.manage.
	status, body = env.do(reviewer, http.MethodGet, "/api/v1/admin/data/sources", nil, "", nil)
	mustStatus(t, status, body, http.StatusOK)
	status, body = env.do(reviewer, http.MethodGet, "/api/v1/admin/data/records", nil, "", nil)
	mustStatus(t, status, body, http.StatusOK)
	status, body = env.do(reviewer, http.MethodPost, "/api/v1/admin/data/sources", sourceInput("synthetic-denied", "合成无权限来源", "other", "pending"), reviewerSession.CSRFToken, nil)
	expectError(t, status, body, http.StatusForbidden, "forbidden")
	status, body = env.do(reviewer, http.MethodPost, "/api/v1/admin/data/records", map[string]any{"datasetId": "hanzi"}, reviewerSession.CSRFToken, nil)
	expectError(t, status, body, http.StatusForbidden, "forbidden")

	// Write operations require CSRF.
	status, body = env.do(admin, http.MethodPost, "/api/v1/admin/data/sources", sourceInput("synthetic-csrf", "合成CSRF来源", "other", "pending"), "", nil)
	expectError(t, status, body, http.StatusForbidden, "csrf_invalid")
	status, body = env.do(admin, http.MethodPost, "/api/v1/admin/data/records", dcHanziBody("hanzi", "明", "missing", dcHanziPayload("明")), "", nil)
	expectError(t, status, body, http.StatusForbidden, "csrf_invalid")

	// Validation errors are 422 with fieldErrors details.
	badKind := sourceInput("synthetic-bad-kind", "合成非法类型", "hanzi_source", "pending")
	status, body = env.do(admin, http.MethodPost, "/api/v1/admin/data/sources", badKind, csrf, nil)
	expectError(t, status, body, http.StatusUnprocessableEntity, "validation_failed")
	_, _, details := errorDetails[dcFieldErrorsDetails](t, body)
	if !dcFieldsPresent(details, "kind", "invalid_enum") {
		t.Fatalf("kind validation detail missing: %s", body)
	}
	// A bare authorized status cannot unlock record approval without licence
	// evidence: require a licence name and either a URL or a written basis.
	noEvidence := sourceInput("synthetic-no-evidence", "合成无授权依据来源", "dictionary", "authorized")
	delete(noEvidence, "licenseName")
	delete(noEvidence, "licenseUrl")
	delete(noEvidence, "notes")
	status, body = env.do(admin, http.MethodPost, "/api/v1/admin/data/sources", noEvidence, csrf, nil)
	expectError(t, status, body, http.StatusUnprocessableEntity, "validation_failed")
	_, _, evidenceDetails := errorDetails[dcFieldErrorsDetails](t, body)
	if !dcFieldsPresent(evidenceDetails, "licenseName", "missing_required") || !dcFieldsPresent(evidenceDetails, "licenseUrl", "missing_required") {
		t.Fatalf("authorized source licence evidence details missing: %s", body)
	}

	// Create the authorized synthetic source used by fixtures.
	authorized := env.createSourceOK(admin, csrf, sourceInput("synthetic-authorized-01", "合成已授权来源", "dictionary", "authorized"))
	if authorized.ID == "" || authorized.AuthorizationStatus != "authorized" || authorized.RecordCount != 0 || authorized.CreatedBy == "" || authorized.CreatedByEmail != "root@example.test" {
		t.Fatalf("unexpected created source: %+v", authorized)
	}
	if authorized.LicenseURL != "https://example.test/license" || authorized.SourceVersion != "2026.1" {
		t.Fatalf("source fields not persisted: %+v", authorized)
	}

	// Duplicate source code is a conflict.
	status, body = env.do(admin, http.MethodPost, "/api/v1/admin/data/sources", sourceInput("synthetic-authorized-01", "合成重复编码", "other", "pending"), csrf, nil)
	expectError(t, status, body, http.StatusConflict, "source_exists")

	// Read/list/detail.
	status, body = env.do(reviewer, http.MethodGet, "/api/v1/admin/data/sources", nil, "", nil)
	mustStatus(t, status, body, http.StatusOK)
	sources := decode[dcPage[datacenter.Source]](t, body)
	if sources.Total != 1 || len(sources.Items) != 1 || sources.Items[0].ID != authorized.ID {
		t.Fatalf("unexpected source list: %s", body)
	}
	status, body = env.do(reviewer, http.MethodGet, "/api/v1/admin/data/sources/"+authorized.ID, nil, "", nil)
	mustStatus(t, status, body, http.StatusOK)
	status, body = env.do(admin, http.MethodGet, "/api/v1/admin/data/sources/does-not-exist", nil, "", nil)
	expectError(t, status, body, http.StatusNotFound, "not_found")

	// PATCH requires CSRF, accepts `code` only when unchanged, and audits updates.
	patch := map[string]any{"name": "合成已授权来源（更新）", "authorizationStatus": "restricted", "notes": "合成更新备注"}
	status, body = env.do(admin, http.MethodPatch, "/api/v1/admin/data/sources/"+authorized.ID, patch, "", nil)
	expectError(t, status, body, http.StatusForbidden, "csrf_invalid")
	status, body = env.do(admin, http.MethodPatch, "/api/v1/admin/data/sources/"+authorized.ID, patch, csrf, nil)
	mustStatus(t, status, body, http.StatusOK)
	updated := decode[datacenter.Source](t, body)
	if updated.Name != "合成已授权来源（更新）" || updated.AuthorizationStatus != "restricted" || updated.Notes != "合成更新备注" || updated.Code != "synthetic-authorized-01" {
		t.Fatalf("unexpected updated source: %+v", updated)
	}
	status, body = env.do(admin, http.MethodPatch, "/api/v1/admin/data/sources/"+authorized.ID, map[string]any{"code": "synthetic-changed"}, csrf, nil)
	expectError(t, status, body, http.StatusUnprocessableEntity, "validation_failed")
	status, body = env.do(admin, http.MethodPatch, "/api/v1/admin/data/sources/"+authorized.ID, map[string]any{"code": "synthetic-authorized-01", "name": "合成已授权来源"}, csrf, nil)
	mustStatus(t, status, body, http.StatusOK)
	status, body = env.do(admin, http.MethodPatch, "/api/v1/admin/data/sources/does-not-exist", map[string]any{"name": "不存在"}, csrf, nil)
	expectError(t, status, body, http.StatusNotFound, "not_found")
	// Restore authorized status for later mutations.
	status, body = env.do(admin, http.MethodPatch, "/api/v1/admin/data/sources/"+authorized.ID, map[string]any{"authorizationStatus": "authorized"}, csrf, nil)
	mustStatus(t, status, body, http.StatusOK)

	// Unreferenced sources are retained: DELETE never physically removes rows.
	unused := env.createSourceOK(admin, csrf, sourceInput("synthetic-unused-01", "合成未引用来源", "other", "pending"))
	status, body = env.do(reviewer, http.MethodDelete, "/api/v1/admin/data/sources/"+unused.ID, nil, reviewerSession.CSRFToken, nil)
	expectError(t, status, body, http.StatusForbidden, "forbidden")
	status, body = env.do(admin, http.MethodDelete, "/api/v1/admin/data/sources/"+unused.ID, nil, "", nil)
	expectError(t, status, body, http.StatusForbidden, "csrf_invalid")
	status, body = env.do(admin, http.MethodDelete, "/api/v1/admin/data/sources/"+unused.ID, nil, csrf, nil)
	expectError(t, status, body, http.StatusConflict, "source_retention_required")
	status, body = env.do(admin, http.MethodGet, "/api/v1/admin/data/sources/"+unused.ID, nil, "", nil)
	mustStatus(t, status, body, http.StatusOK)
	status, body = env.do(admin, http.MethodDelete, "/api/v1/admin/data/sources/does-not-exist", nil, csrf, nil)
	expectError(t, status, body, http.StatusNotFound, "not_found")

	// A referenced source cannot be deleted and remains readable.
	record := env.createRecordOK(admin, csrf, dcHanziBody("hanzi", "明", authorized.ID, dcHanziPayload("明")))
	status, body = env.do(admin, http.MethodDelete, "/api/v1/admin/data/sources/"+authorized.ID, nil, csrf, nil)
	expectError(t, status, body, http.StatusConflict, "source_in_use")
	_, _, inUse := errorDetails[struct {
		RecordCount      int `json:"recordCount"`
		ImportBatchCount int `json:"importBatchCount"`
	}](t, body)
	if inUse.RecordCount != 1 {
		t.Fatalf("source_in_use must report reference counts: %s", body)
	}
	status, body = env.do(admin, http.MethodGet, "/api/v1/admin/data/sources/"+authorized.ID, nil, "", nil)
	mustStatus(t, status, body, http.StatusOK)
	status, body = env.do(admin, http.MethodGet, "/api/v1/admin/data/records/"+record.ID, nil, "", nil)
	mustStatus(t, status, body, http.StatusOK)

	// Source audits were written.
	status, body = env.do(admin, http.MethodGet, "/api/v1/admin/audit-logs?limit=100", nil, "", nil)
	mustStatus(t, status, body, http.StatusOK)
	for _, action := range []string{"source.created", "source.updated"} {
		if !strings.Contains(string(body), action) {
			t.Fatalf("audit action %s missing: %s", action, body)
		}
	}

	// A data_admin can manage sources as well.
	dataAdmin, dataAdminSession := env.createDataAdmin(admin, csrf, "data-admin-source@example.test", "DataAdminPassw0rd-2026!")
	createdByB := env.createSourceOK(dataAdmin, dataAdminSession.CSRFToken, sourceInput("synthetic-by-admin2", "合成第二管理员来源", "knowledge", "pending"))
	if createdByB.CreatedByEmail != "data-admin-source@example.test" {
		t.Fatalf("source creator not recorded: %+v", createdByB)
	}
}

func TestDataCenterSeededDatasets(t *testing.T) {
	env := newTestEnv(t)
	admin, csrf := env.adminLogin()
	reviewer, _ := env.createReviewer(admin, csrf, "dataset-reviewer@example.test", "ReviewerPassw0rd-2026!")

	status, body := env.do(reviewer, http.MethodGet, "/api/v1/admin/data/datasets", nil, "", nil)
	mustStatus(t, status, body, http.StatusOK)
	datasets := decode[dcPage[datacenter.Dataset]](t, body)
	wantKeys := []string{"hanzi", "dictionary", "classics", "astronomy", "astrology", "calendar", "knowledge"}
	if datasets.Total != 7 || len(datasets.Items) != 7 {
		t.Fatalf("datasets total=%d len=%d want 7: %s", datasets.Total, len(datasets.Items), body)
	}
	for i, key := range wantKeys {
		item := datasets.Items[i]
		if item.Key != key {
			t.Fatalf("dataset[%d]=%s want=%s", i, item.Key, key)
		}
		if item.Name == "" || item.SchemaVersion == "" || len(item.Fields) == 0 || item.RecordCount != 0 || item.ActiveRecordCount != 0 {
			t.Fatalf("dataset %s malformed or not empty: %+v", key, item)
		}
		for _, field := range item.Fields {
			if field.Key == "" || field.Label == "" || field.Options == nil {
				t.Fatalf("dataset %s field malformed: %+v", key, field)
			}
		}
	}

	// Hanzi field schema exposes the five types and the seven categories.
	hanzi := datasets.Items[0]
	fieldTypes := map[string]string{}
	required := map[string]bool{}
	for _, field := range hanzi.Fields {
		fieldTypes[field.Key] = field.Type
		required[field.Key] = field.Required
	}
	if fieldTypes["char"] != "text" || fieldTypes["strokeSystems"] != "json" || fieldTypes["structure"] != "select" || fieldTypes["notes"] != "textarea" {
		t.Fatalf("unexpected hanzi field types: %#v", fieldTypes)
	}
	if fieldTypes["kangxiRadical"] != "text" || fieldTypes["normLevel"] != "select" || fieldTypes["compatibilityRisk"] != "json" {
		t.Fatalf("hanzi DATA-01/02 coverage fields missing: %#v", fieldTypes)
	}
	for _, key := range []string{"char", "strokeSystems", "categories", "wuxing"} {
		if !required[key] {
			t.Fatalf("hanzi field %s must be required", key)
		}
	}
	for _, field := range hanzi.Fields {
		if field.Key == "categories" {
			if len(field.Options) != 7 {
				t.Fatalf("categories options=%d want 7", len(field.Options))
			}
			optionLabels := map[string]string{}
			for _, option := range field.Options {
				optionLabels[option.Value] = option.Label
			}
			if optionLabels["high_frequency"] != "高频常用字" || optionLabels["compatibility_risk"] != "兼容性风险字" {
				t.Fatalf("category option labels missing: %#v", optionLabels)
			}
		}
		if field.Key == "wuxing" && (!strings.Contains(field.Help, "meaning") || !strings.Contains(field.Help, "字义")) {
			t.Fatalf("wuxing help must document English methods and accepted Chinese aliases: %s", field.Help)
		}
	}
	// The other datasets carry the aligned field schemas.
	fieldKeys := map[string][]string{}
	for _, item := range datasets.Items {
		keys := make([]string, 0, len(item.Fields))
		for _, field := range item.Fields {
			keys = append(keys, field.Key)
		}
		fieldKeys[item.Key] = keys
	}
	expectFieldKeys := func(dataset string, want []string) {
		t.Helper()
		got := fieldKeys[dataset]
		if len(got) != len(want) {
			t.Fatalf("%s fields=%v want=%v", dataset, got, want)
		}
		for i := range want {
			if got[i] != want[i] {
				t.Fatalf("%s fields=%v want=%v", dataset, got, want)
			}
		}
	}
	expectFieldKeys("dictionary", []string{"headword", "reading", "definition", "edition", "source", "notes"})
	expectFieldKeys("classics", []string{"title", "author", "collection", "sourceBook", "content", "interpretation", "relatedChars", "tags", "notes", "licenseNote"})
	expectFieldKeys("astronomy", []string{"name", "category", "definition", "parameters", "source", "version", "notes"})
	expectFieldKeys("astrology", []string{"name", "category", "definition", "parameters", "source", "version", "notes"})
	expectFieldKeys("calendar", []string{"name", "category", "definition", "parameters", "source", "version", "notes"})
	expectFieldKeys("knowledge", []string{"title", "category", "content", "source", "tags", "notes", "relatedEntries"})

	status, body = env.do(reviewer, http.MethodGet, "/api/v1/admin/data/datasets/hanzi", nil, "", nil)
	mustStatus(t, status, body, http.StatusOK)
	detail := decode[datacenter.Dataset](t, body)
	if detail.Key != "hanzi" || len(detail.Fields) != 18 || detail.SchemaVersion != "3" {
		t.Fatalf("unexpected hanzi detail: %s", body)
	}
	status, body = env.do(reviewer, http.MethodGet, "/api/v1/admin/data/datasets/knowledge", nil, "", nil)
	mustStatus(t, status, body, http.StatusOK)
	knowledgeDetail := decode[datacenter.Dataset](t, body)
	if knowledgeDetail.Key != "knowledge" || len(knowledgeDetail.Fields) != 7 || knowledgeDetail.SchemaVersion != "3" {
		t.Fatalf("unexpected knowledge detail: %s", body)
	}
	status, body = env.do(reviewer, http.MethodGet, "/api/v1/admin/data/datasets/does-not-exist", nil, "", nil)
	expectError(t, status, body, http.StatusNotFound, "not_found")

	// Only dataset schemas are seeded: no sources, records, versions or batches.
	for table, want := range map[string]int{
		"data_sources": 0, "reference_records": 0, "reference_record_versions": 0, "reference_import_batches": 0, "reference_import_rows": 0,
	} {
		var count int
		if err := env.db.Get(&count, "SELECT COUNT(*) FROM "+table); err != nil {
			t.Fatalf("count %s: %v", table, err)
		}
		if count != want {
			t.Fatalf("table %s has %d rows, want %d (no seeded records/fixtures)", table, count, want)
		}
	}
	var datasetCount int
	if err := env.db.Get(&datasetCount, "SELECT COUNT(*) FROM reference_datasets"); err != nil || datasetCount != 7 {
		t.Fatalf("dataset rows=%d err=%v", datasetCount, err)
	}
	status, body = env.do(reviewer, http.MethodGet, "/api/v1/admin/data/records?dataset=hanzi", nil, "", nil)
	mustStatus(t, status, body, http.StatusOK)
	if !strings.Contains(string(body), `"total":0`) {
		t.Fatalf("hanzi dataset must have zero records: %s", body)
	}
}

func TestDataCenterDatasetImpact(t *testing.T) {
	env := newTestEnv(t)
	admin, csrf := env.adminLogin()
	reviewer, _ := env.createReviewer(admin, csrf, "impact-reviewer@example.test", "ImpactReviewerPassw0rd-2026!")
	env.createUser(admin, csrf, "impact-ruleadmin@example.test", "ImpactRuleAdminPassw0rd-2026!", "规则管理员", []string{"rule_admin"})
	ruleAdmin, _ := env.userLogin("impact-ruleadmin@example.test", "ImpactRuleAdminPassw0rd-2026!", "admin")
	anon := newClient(t)

	ctx := context.Background()
	ruleService, err := rules.NewService(ctx, env.db)
	if err != nil {
		t.Fatalf("rules service: %v", err)
	}
	draft, err := ruleService.CreateRule(ctx,
		rules.Actor{UserID: "impact-rule-root", Email: "impact-rule-root@example.test", RequestID: "req-impact", IP: "127.0.0.1"},
		rules.RuleDraftInput{
			RuleKey: rules.RuleKeySample, Name: "合成数据影响规则", Module: rules.ModuleSample, Version: "9.9.9",
			AlgorithmVersion: core.AlgorithmVersion, Scope: "数据影响测试", Description: "仅用于数据影响分析的合成规则",
			Params: json.RawMessage(`{"coefficient":3,"offset":7}`), DataRefs: []string{"hanzi"},
			AffectedFields: []string{"result", "formula"}, ChangeNote: "数据影响分析测试",
		})
	if err != nil {
		t.Fatalf("create draft rule: %v", err)
	}

	// Anonymous and admin roles without admin.data.read cannot read this view.
	status, body := env.do(anon, http.MethodGet, "/api/v1/admin/data/datasets/hanzi/impact", nil, "", nil)
	expectError(t, status, body, http.StatusUnauthorized, "unauthenticated")
	status, body = env.do(ruleAdmin, http.MethodGet, "/api/v1/admin/data/datasets/hanzi/impact", nil, "", nil)
	expectError(t, status, body, http.StatusForbidden, "forbidden")

	status, body = env.do(reviewer, http.MethodGet, "/api/v1/admin/data/datasets/hanzi/impact", nil, "", nil)
	mustStatus(t, status, body, http.StatusOK)
	impact := decode[dcDatasetImpact](t, body)
	if impact.Dataset.Key != "hanzi" || impact.Dataset.SchemaVersion != "3" || len(impact.Dataset.Fields) != 18 {
		t.Fatalf("unexpected dataset detail in impact: %+v", impact.Dataset)
	}
	if len(impact.Rules) != 1 || impact.Rules[0].ID != draft.ID || impact.Rules[0].Status != rules.StatusDraft ||
		impact.Rules[0].Module != rules.ModuleSample || impact.Rules[0].Version != "9.9.9" {
		t.Fatalf("unexpected impacted rules: %+v", impact.Rules)
	}
	if impact.PublishedRules != 0 || impact.AutoRecompute ||
		len(impact.Modules) != 1 || impact.Modules[0] != rules.ModuleSample ||
		len(impact.AffectedFields) != 2 || impact.AffectedFields[0] != "formula" || impact.AffectedFields[1] != "result" {
		t.Fatalf("unexpected impact summary: %+v", impact)
	}
	if impact.History.Supported || !strings.Contains(impact.History.Note, "R1 计算引擎不消费基础资料") ||
		!strings.Contains(impact.Note, "不会自动改写历史计算结果") {
		t.Fatalf("data impact must disclose the R1 boundary: %+v", impact)
	}

	status, body = env.do(reviewer, http.MethodGet, "/api/v1/admin/data/datasets/classics/impact", nil, "", nil)
	mustStatus(t, status, body, http.StatusOK)
	empty := decode[dcDatasetImpact](t, body)
	if len(empty.Rules) != 0 || len(empty.Modules) != 0 || len(empty.AffectedFields) != 0 || empty.PublishedRules != 0 || empty.Dataset.Key != "classics" {
		t.Fatalf("classics should have no dataRefs impact: %+v", empty)
	}
	status, body = env.do(reviewer, http.MethodGet, "/api/v1/admin/data/datasets/does-not-exist/impact", nil, "", nil)
	expectError(t, status, body, http.StatusNotFound, "not_found")
}

func TestDataCenterImportTemplate(t *testing.T) {
	env := newTestEnv(t)
	admin, csrf := env.adminLogin()
	reviewer, _ := env.createReviewer(admin, csrf, "template-reviewer@example.test", "TemplateReviewerPassw0rd-2026!")
	env.createUser(admin, csrf, "template-ruleadmin@example.test", "TemplateRuleAdminPassw0rd-2026!", "规则管理员", []string{"rule_admin"})
	ruleAdmin, _ := env.userLogin("template-ruleadmin@example.test", "TemplateRuleAdminPassw0rd-2026!", "admin")
	anon := newClient(t)

	const basePath = "/api/v1/admin/data/datasets/hanzi/import-template"
	status, body := env.do(anon, http.MethodGet, basePath+"?format=csv", nil, "", nil)
	expectError(t, status, body, http.StatusUnauthorized, "unauthenticated")
	status, body = env.do(ruleAdmin, http.MethodGet, basePath+"?format=csv", nil, "", nil)
	expectError(t, status, body, http.StatusForbidden, "forbidden")

	wantHeader := []string{"key", "sourceId", "char", "unicode", "simplified", "traditional", "radical", "structure", "strokeSystems", "readings", "categories", "wuxing", "meanings", "frequency", "nameUsage", "variants", "notes", "kangxiRadical", "normLevel", "compatibilityRisk"}
	status, csvBody, headers := env.getRaw(reviewer, basePath+"?format=csv")
	mustStatus(t, status, csvBody, http.StatusOK)
	if !strings.Contains(headers.Get("Content-Type"), "text/csv") || !strings.Contains(headers.Get("Content-Disposition"), `filename="mingli-import-template-hanzi.csv"`) {
		t.Fatalf("unexpected CSV template headers: %v", headers)
	}
	csvRecords, err := csv.NewReader(bytes.NewReader(csvBody)).ReadAll()
	if err != nil {
		t.Fatalf("parse CSV template: %v", err)
	}
	if len(csvRecords) != 1 || strings.Join(csvRecords[0], ",") != strings.Join(wantHeader, ",") {
		t.Fatalf("CSV template must be a single header row: rows=%d header=%v", len(csvRecords), csvRecords)
	}

	// The query parameter is optional and defaults to CSV.
	status, defaultBody, defaultHeaders := env.getRaw(reviewer, basePath)
	mustStatus(t, status, defaultBody, http.StatusOK)
	if !strings.Contains(defaultHeaders.Get("Content-Disposition"), `filename="mingli-import-template-hanzi.csv"`) {
		t.Fatalf("default template should be CSV: %v", defaultHeaders)
	}

	status, xlsxBody, xlsxHeaders := env.getRaw(reviewer, basePath+"?format=xlsx")
	mustStatus(t, status, xlsxBody, http.StatusOK)
	if !strings.Contains(xlsxHeaders.Get("Content-Type"), "spreadsheetml") || !strings.Contains(xlsxHeaders.Get("Content-Disposition"), `filename="mingli-import-template-hanzi.xlsx"`) {
		t.Fatalf("unexpected XLSX template headers: %v", xlsxHeaders)
	}
	book, err := excelize.OpenReader(bytes.NewReader(xlsxBody))
	if err != nil {
		t.Fatalf("open XLSX template: %v", err)
	}
	defer func() { _ = book.Close() }()
	if sheets := book.GetSheetList(); len(sheets) != 2 || sheets[0] != "data" || sheets[1] != "字段说明" {
		t.Fatalf("XLSX template sheets=%v", sheets)
	}
	dataRows, err := book.GetRows("data")
	if err != nil {
		t.Fatalf("read template data sheet: %v", err)
	}
	if len(dataRows) != 1 || strings.Join(dataRows[0], ",") != strings.Join(wantHeader, ",") {
		t.Fatalf("XLSX template data sheet must be a single header row: %v", dataRows)
	}
	guideRows, err := book.GetRows("字段说明")
	if err != nil {
		t.Fatalf("read template guide sheet: %v", err)
	}
	if len(guideRows) != 21 || strings.Join(guideRows[0], ",") != "字段 key,中文名称,类型,必填,说明,可选项" {
		t.Fatalf("unexpected XLSX guide sheet: rows=%d header=%v", len(guideRows), guideRows[0])
	}
	guideText := ""
	for _, row := range guideRows[1:] {
		guideText += strings.Join(row, "|") + "\n"
	}
	for _, want := range []string{"sourceId|来源|text|", "char|汉字|text|是|", "strokeSystems|笔画体系（多来源）|json|是|", "高频常用字", "compatibility_risk"} {
		if !strings.Contains(guideText, want) {
			t.Fatalf("guide sheet missing %q:\n%s", want, guideText)
		}
	}

	// Generated templates are headers only: the dataset stays empty and a direct
	// preview of the unfilled CSV template is rejected as empty_file.
	status, body = env.do(reviewer, http.MethodGet, "/api/v1/admin/data/datasets/hanzi", nil, "", nil)
	mustStatus(t, status, body, http.StatusOK)
	if dataset := decode[datacenter.Dataset](t, body); dataset.RecordCount != 0 {
		t.Fatalf("template download must not create records: %+v", dataset)
	}
	status, body, _ = env.upload(admin, "/api/v1/admin/data/imports/preview", map[string]string{"datasetId": "hanzi", "format": "csv"}, "template.csv", csvBody, csrf)
	expectError(t, status, body, http.StatusUnprocessableEntity, "empty_file")

	status, body = env.do(reviewer, http.MethodGet, "/api/v1/admin/data/datasets/does-not-exist/import-template?format=csv", nil, "", nil)
	expectError(t, status, body, http.StatusNotFound, "not_found")
	status, body = env.do(reviewer, http.MethodGet, basePath+"?format=json", nil, "", nil)
	expectError(t, status, body, http.StatusUnprocessableEntity, "validation_failed")
}

func TestDataCenterRecordLifecycleReviewAndAudit(t *testing.T) {
	env := newTestEnv(t)
	admin, csrf := env.adminLogin()
	admin2, admin2Session := env.createDataAdmin(admin, csrf, "data-approver@example.test", "DataAdminPassw0rd-2026!")
	source := env.createSourceOK(admin, csrf, sourceInput("synthetic-lifecycle-01", "合成生命周期来源", "dictionary", "authorized"))

	// Writes require CSRF.
	status, body := env.do(admin, http.MethodPost, "/api/v1/admin/data/records", dcHanziBody("hanzi", "明", source.ID, dcHanziPayload("明")), "", nil)
	expectError(t, status, body, http.StatusForbidden, "csrf_invalid")

	created := env.createRecordOK(admin, csrf, dcHanziBody("hanzi", "明", source.ID, dcHanziPayload("明")))
	if created.ID == "" || created.DatasetID != "hanzi" || created.Key != "明" || created.Version != 1 || created.ReviewStatus != "draft" || !created.Active {
		t.Fatalf("unexpected created record: %+v", created)
	}
	if created.SourceID != source.ID || created.CreatedByEmail != "root@example.test" || created.UpdatedByEmail != "root@example.test" || created.CreatedAt.IsZero() || created.UpdatedAt.IsZero() {
		t.Fatalf("record metadata incomplete: %+v", created)
	}
	if !strings.Contains(string(created.Payload), `"char":"明"`) || !strings.Contains(string(created.Payload), `"strokeSystems"`) {
		t.Fatalf("record payload wrong: %s", created.Payload)
	}

	// Duplicate key in the same dataset conflicts.
	status, body = env.do(admin, http.MethodPost, "/api/v1/admin/data/records", dcHanziBody("hanzi", "明", source.ID, dcHanziPayload("明")), csrf, nil)
	expectError(t, status, body, http.StatusConflict, "record_exists")

	// A record requires an existing source.
	missingSourceBody := dcHanziBody("hanzi", "月", "", dcHanziPayload("月"))
	status, body = env.do(admin, http.MethodPost, "/api/v1/admin/data/records", missingSourceBody, csrf, nil)
	expectError(t, status, body, http.StatusUnprocessableEntity, "validation_failed")
	_, _, sourceDetails := errorDetails[dcFieldErrorsDetails](t, body)
	if !dcFieldsPresent(sourceDetails, "sourceId", "missing_required") {
		t.Fatalf("missing sourceId detail absent: %s", body)
	}
	status, body = env.do(admin, http.MethodPost, "/api/v1/admin/data/records", dcHanziBody("hanzi", "月", "unknown-source-id", dcHanziPayload("月")), csrf, nil)
	expectError(t, status, body, http.StatusNotFound, "not_found")
	status, body = env.do(admin, http.MethodPost, "/api/v1/admin/data/records", dcHanziBody("hanzi", "月", source.ID, dcHanziPayload("月")), csrf, nil)
	mustStatus(t, status, body, http.StatusCreated)
	// A key unique per dataset: the same key may exist in another dataset.
	other := env.createRecordOK(admin, csrf, map[string]any{
		"datasetId": "dictionary", "key": "明", "sourceId": source.ID,
		"payload": map[string]any{"headword": "合成词头", "definition": "合成释义"},
	})
	if other.DatasetID != "dictionary" || other.Key != "明" {
		t.Fatalf("cross-dataset key should be allowed: %+v", other)
	}

	// Edit appends a new immutable version and preserves the old payload.
	editedPayload := dcHanziPayload("明")
	editedPayload["notes"] = "合成编辑备注"
	editedPayload["wuxing"] = []any{
		map[string]any{"method": "meaning", "element": "火", "school": "合成流派甲", "source": "合成资料A"},
		map[string]any{"method": "shape", "element": "木", "school": "合成流派乙", "source": "合成资料B", "status": "verified"},
	}
	status, body = env.do(admin, http.MethodPatch, "/api/v1/admin/data/records/"+created.ID, map[string]any{"payload": editedPayload}, csrf, nil)
	mustStatus(t, status, body, http.StatusOK)
	edited := decode[datacenter.Record](t, body)
	if edited.Version != 2 || edited.ReviewStatus != "draft" || edited.UpdatedByEmail != "root@example.test" || !strings.Contains(string(edited.Payload), "合成编辑备注") {
		t.Fatalf("unexpected edited record: %+v", edited)
	}
	status, body = env.do(admin, http.MethodGet, "/api/v1/admin/data/records/"+created.ID+"/history", nil, "", nil)
	mustStatus(t, status, body, http.StatusOK)
	history := decode[dcPage[datacenter.RecordVersion]](t, body)
	if history.Total != 2 || len(history.Items) != 2 {
		t.Fatalf("history after edit: %s", body)
	}
	if history.Items[0].Version != 2 || history.Items[0].Action != "updated" || history.Items[0].ContentAuthorID == "" || history.Items[1].Version != 1 || history.Items[1].Action != "created" {
		t.Fatalf("unexpected history order/actions: %s", body)
	}
	originalPayload := history.Items[1].Payload
	if strings.Contains(string(originalPayload), "合成编辑备注") || strings.Contains(string(originalPayload), `"notes"`) {
		t.Fatalf("version 1 payload was overwritten: %s", originalPayload)
	}
	if !strings.Contains(string(history.Items[0].Payload), "合成编辑备注") || !strings.Contains(string(history.Items[0].Payload), "合成流派乙") {
		t.Fatalf("version 2 payload missing edits: %s", history.Items[0].Payload)
	}

	// Invalid edit payload must not bump the version.
	badPayload := dcHanziPayload("明")
	badPayload["categories"] = []any{"bogus"}
	status, body = env.do(admin, http.MethodPatch, "/api/v1/admin/data/records/"+created.ID, map[string]any{"payload": badPayload}, csrf, nil)
	expectError(t, status, body, http.StatusUnprocessableEntity, "validation_failed")
	_, _, badDetails := errorDetails[dcFieldErrorsDetails](t, body)
	if !dcFieldsPresent(badDetails, "categories[0]", "invalid_enum") {
		t.Fatalf("invalid enum detail missing: %s", body)
	}
	status, body = env.do(admin, http.MethodGet, "/api/v1/admin/data/records/"+created.ID, nil, "", nil)
	mustStatus(t, status, body, http.StatusOK)
	if current := decode[datacenter.Record](t, body); current.Version != 2 {
		t.Fatalf("failed edit must not bump version: %+v", current)
	}

	// Submit -> in_review; editing or re-submitting in review is rejected.
	status, body = env.do(admin, http.MethodPost, "/api/v1/admin/data/records/"+created.ID+"/submit", nil, csrf, nil)
	mustStatus(t, status, body, http.StatusOK)
	submitted := decode[datacenter.Record](t, body)
	if submitted.Version != 3 || submitted.ReviewStatus != "in_review" || submitted.SubmittedBy == "" || submitted.SubmittedAt == nil || !submitted.Active {
		t.Fatalf("unexpected submitted record: %+v", submitted)
	}
	status, body = env.do(admin, http.MethodPatch, "/api/v1/admin/data/records/"+created.ID, map[string]any{"payload": editedPayload}, csrf, nil)
	expectError(t, status, body, http.StatusUnprocessableEntity, "invalid_state")
	status, body = env.do(admin, http.MethodPost, "/api/v1/admin/data/records/"+created.ID+"/submit", nil, csrf, nil)
	expectError(t, status, body, http.StatusUnprocessableEntity, "invalid_state")

	// The creator cannot review their own version.
	status, body = env.do(admin, http.MethodPost, "/api/v1/admin/data/records/"+created.ID+"/review", map[string]any{"decision": "approve", "note": "自审不应通过"}, csrf, nil)
	expectError(t, status, body, http.StatusUnprocessableEntity, "self_review_forbidden")
	_, _, selfDetails := errorDetails[dcRecordIDDetails](t, body)
	if selfDetails.RecordID != created.ID || selfDetails.Version != 3 {
		t.Fatalf("self-review details incomplete: %s", body)
	}
	status, body = env.do(admin, http.MethodGet, "/api/v1/admin/data/records/"+created.ID, nil, "", nil)
	mustStatus(t, status, body, http.StatusOK)
	if current := decode[datacenter.Record](t, body); current.ReviewStatus != "in_review" || current.Version != 3 {
		t.Fatalf("failed self-review must not change state: %+v", current)
	}

	// Invalid decision is a 422 validation error; the second admin then approves.
	status, body = env.do(admin2, http.MethodPost, "/api/v1/admin/data/records/"+created.ID+"/review", map[string]any{"decision": "maybe", "note": ""}, admin2Session.CSRFToken, nil)
	expectError(t, status, body, http.StatusUnprocessableEntity, "validation_failed")
	status, body = env.do(admin2, http.MethodPost, "/api/v1/admin/data/records/"+created.ID+"/review", map[string]any{"decision": "approve", "note": "合成审核通过"}, admin2Session.CSRFToken, nil)
	mustStatus(t, status, body, http.StatusOK)
	approved := decode[datacenter.Record](t, body)
	if approved.Version != 4 || approved.ReviewStatus != "approved" || approved.ReviewedByEmail != "data-approver@example.test" || approved.ReviewedAt == nil || approved.ReviewNote != "合成审核通过" || !approved.Active {
		t.Fatalf("unexpected approved record: %+v", approved)
	}
	status, body = env.do(admin, http.MethodGet, "/api/v1/admin/data/records/"+created.ID+"/history", nil, "", nil)
	mustStatus(t, status, body, http.StatusOK)
	history = decode[dcPage[datacenter.RecordVersion]](t, body)
	if history.Total != 4 || history.Items[0].Action != "reviewed" || history.Items[0].ReviewStatus != "approved" || history.Items[0].ReviewComment != "合成审核通过" || history.Items[0].ReviewedByEmail != "data-approver@example.test" {
		t.Fatalf("unexpected reviewed version: %s", body)
	}
	if history.Items[0].CreatedByEmail != "data-approver@example.test" || history.Items[0].ContentAuthorEmail != "root@example.test" {
		t.Fatalf("review version must record reviewer as actor and retain content author: %+v", history.Items[0])
	}
	if history.Items[3].Version != 1 || !strings.Contains(string(history.Items[3].Payload), `"char":"明"`) {
		t.Fatalf("version 1 must remain intact after review: %s", body)
	}

	// Editing an approved record creates a new draft and clears old review metadata.
	editedPayload["notes"] = "合成再次编辑"
	status, body = env.do(admin, http.MethodPatch, "/api/v1/admin/data/records/"+created.ID, map[string]any{"payload": editedPayload}, csrf, nil)
	mustStatus(t, status, body, http.StatusOK)
	redraft := decode[datacenter.Record](t, body)
	if redraft.Version != 5 || redraft.ReviewStatus != "draft" || redraft.ReviewedBy != "" || redraft.ReviewedAt != nil || redraft.ReviewNote != "" || redraft.SubmittedBy != "" {
		t.Fatalf("editing approved record must reset to draft: %+v", redraft)
	}

	// Submit again and reject; rejected records can be edited/submitted again.
	status, body = env.do(admin, http.MethodPost, "/api/v1/admin/data/records/"+created.ID+"/submit", nil, csrf, nil)
	mustStatus(t, status, body, http.StatusOK)
	status, body = env.do(admin2, http.MethodPost, "/api/v1/admin/data/records/"+created.ID+"/review", map[string]any{"decision": "reject", "note": "合成驳回理由"}, admin2Session.CSRFToken, nil)
	mustStatus(t, status, body, http.StatusOK)
	rejected := decode[datacenter.Record](t, body)
	if rejected.Version != 7 || rejected.ReviewStatus != "rejected" || rejected.ReviewNote != "合成驳回理由" || rejected.ReviewedByEmail != "data-approver@example.test" {
		t.Fatalf("unexpected rejected record: %+v", rejected)
	}
	status, body = env.do(admin, http.MethodPost, "/api/v1/admin/data/records/"+created.ID+"/submit", nil, csrf, nil)
	mustStatus(t, status, body, http.StatusOK)
	// The admin UI uses the compatibility aliases action/comment; both field
	// sets are accepted and normalized.
	status, body = env.do(admin2, http.MethodPost, "/api/v1/admin/data/records/"+created.ID+"/review", map[string]any{"action": "approve", "comment": "合成重新通过"}, admin2Session.CSRFToken, nil)
	mustStatus(t, status, body, http.StatusOK)
	finalApproved := decode[datacenter.Record](t, body)
	if finalApproved.Version != 9 || finalApproved.ReviewStatus != "approved" || finalApproved.ReviewNote != "合成重新通过" {
		t.Fatalf("resubmission approval failed: %+v", finalApproved)
	}

	// Retire and reactivate each append a version; repeated actions are rejected.
	status, body = env.do(admin, http.MethodPost, "/api/v1/admin/data/records/"+created.ID+"/retire", nil, csrf, nil)
	mustStatus(t, status, body, http.StatusOK)
	retired := decode[datacenter.Record](t, body)
	if retired.Version != 10 || retired.Active || retired.RetiredBy == "" || retired.RetiredAt == nil || retired.ReviewStatus != "approved" {
		t.Fatalf("unexpected retired record: %+v", retired)
	}
	status, body = env.do(admin, http.MethodPost, "/api/v1/admin/data/records/"+created.ID+"/retire", nil, csrf, nil)
	expectError(t, status, body, http.StatusUnprocessableEntity, "invalid_state")
	status, body = env.do(admin2, http.MethodPost, "/api/v1/admin/data/records/"+created.ID+"/review", map[string]any{"decision": "approve", "note": ""}, admin2Session.CSRFToken, nil)
	expectError(t, status, body, http.StatusUnprocessableEntity, "invalid_state")
	status, body = env.do(admin, http.MethodPost, "/api/v1/admin/data/records/"+created.ID+"/reactivate", nil, csrf, nil)
	mustStatus(t, status, body, http.StatusOK)
	reactivated := decode[datacenter.Record](t, body)
	if reactivated.Version != 11 || !reactivated.Active || reactivated.RetiredBy != "" || reactivated.RetiredAt != nil || reactivated.ReviewStatus != "approved" {
		t.Fatalf("unexpected reactivated record: %+v", reactivated)
	}
	status, body = env.do(admin, http.MethodPost, "/api/v1/admin/data/records/"+created.ID+"/reactivate", nil, csrf, nil)
	expectError(t, status, body, http.StatusUnprocessableEntity, "invalid_state")

	// Complete immutable history, newest first.
	status, body = env.do(admin, http.MethodGet, "/api/v1/admin/data/records/"+created.ID+"/history", nil, "", nil)
	mustStatus(t, status, body, http.StatusOK)
	history = decode[dcPage[datacenter.RecordVersion]](t, body)
	if history.Total != 11 || len(history.Items) != 11 {
		t.Fatalf("history total=%d want 11: %s", history.Total, body)
	}
	wantActions := []string{"reactivated", "retired", "reviewed", "submitted", "reviewed", "submitted", "updated", "reviewed", "submitted", "updated", "created"}
	for i, action := range wantActions {
		if history.Items[i].Version != 11-i || history.Items[i].Action != action {
			t.Fatalf("history[%d]=v%d/%s want v%d/%s", i, history.Items[i].Version, history.Items[i].Action, 11-i, action)
		}
	}
	// The original version stays byte-identical in the database.
	var storedV1 string
	if err := env.db.Get(&storedV1, `SELECT payload_json FROM reference_record_versions WHERE record_id = ? AND version = 1`, created.ID); err != nil {
		t.Fatalf("read v1 payload: %v", err)
	}
	if storedV1 != string(history.Items[10].Payload) || !strings.Contains(storedV1, `"char":"明"`) || strings.Contains(storedV1, "合成编辑备注") {
		t.Fatalf("version 1 was mutated: %s", storedV1)
	}
	var versionCount int
	if err := env.db.Get(&versionCount, `SELECT COUNT(*) FROM reference_record_versions WHERE record_id = ?`, created.ID); err != nil || versionCount != 11 {
		t.Fatalf("version rows=%d err=%v", versionCount, err)
	}

	// Not-found resources are 404 across record endpoints.
	notFoundCases := []struct {
		method string
		path   string
		body   any
	}{
		{http.MethodGet, "/api/v1/admin/data/records/does-not-exist", nil},
		{http.MethodPatch, "/api/v1/admin/data/records/does-not-exist", map[string]any{"key": "无"}},
		{http.MethodPost, "/api/v1/admin/data/records/does-not-exist/submit", nil},
		{http.MethodPost, "/api/v1/admin/data/records/does-not-exist/review", map[string]any{"decision": "approve", "note": ""}},
		{http.MethodPost, "/api/v1/admin/data/records/does-not-exist/retire", nil},
		{http.MethodPost, "/api/v1/admin/data/records/does-not-exist/reactivate", nil},
	}
	for _, item := range notFoundCases {
		status, body = env.do(admin, item.method, item.path, item.body, csrf, nil)
		expectError(t, status, body, http.StatusNotFound, "not_found")
	}
	status, body = env.do(admin, http.MethodGet, "/api/v1/admin/data/records/does-not-exist/history", nil, "", nil)
	expectError(t, status, body, http.StatusNotFound, "not_found")

	// Audit trail covers every record action.
	status, body = env.do(admin, http.MethodGet, "/api/v1/admin/audit-logs?limit=100", nil, "", nil)
	mustStatus(t, status, body, http.StatusOK)
	for _, action := range []string{
		"source.created", "data.record.created", "data.record.updated", "data.record.submitted",
		"data.record.reviewed", "data.record.retired", "data.record.reactivated",
	} {
		if !strings.Contains(string(body), action) {
			t.Fatalf("audit action %s missing: %s", action, body)
		}
	}
}

func TestDataCenterHanziValidationAndAuthorizationGate(t *testing.T) {
	env := newTestEnv(t)
	admin, csrf := env.adminLogin()
	admin2, admin2Session := env.createDataAdmin(admin, csrf, "auth-approver@example.test", "DataAdminPassw0rd-2026!")
	authorized := env.createSourceOK(admin, csrf, sourceInput("synthetic-valid-01", "合成已授权来源", "dictionary", "authorized"))
	pending := env.createSourceOK(admin, csrf, sourceInput("synthetic-pending-01", "合成待授权来源", "dictionary", "pending"))
	restricted := env.createSourceOK(admin, csrf, sourceInput("synthetic-restricted-01", "合成受限来源", "dictionary", "restricted"))
	if pending.AuthorizationStatus != "pending" || restricted.AuthorizationStatus != "restricted" {
		t.Fatalf("source authorization statuses not persisted: %+v %+v", pending, restricted)
	}

	// Hanzi validation failures are 422 validation_failed with fieldErrors.
	hanziCases := []struct {
		name      string
		key       string
		mutate    func(map[string]any)
		wantField string
		wantCode  string
	}{
		{"key must equal char", "月", nil, "key", "key_mismatch"},
		{"key must be one hanzi", "ming", nil, "key", "invalid_value"},
		{"char must be one hanzi", "明", func(p map[string]any) { p["char"] = "A" }, "char", "invalid_value"},
		{"strokeSystems non-empty", "明", func(p map[string]any) { p["strokeSystems"] = []any{} }, "strokeSystems", "invalid_value"},
		{"stroke system enum", "明", func(p map[string]any) {
			p["strokeSystems"].([]any)[0].(map[string]any)["system"] = "song"
		}, "strokeSystems[0].system", "invalid_enum"},
		{"stroke duplicate source", "明", func(p map[string]any) {
			p["strokeSystems"] = append(p["strokeSystems"].([]any), map[string]any{"system": "modern", "strokes": 9, "source": "合成现代规范"})
		}, "strokeSystems[2]", "invalid_value"},
		{"categories seven only", "明", func(p map[string]any) { p["categories"] = []any{"bogus"} }, "categories[0]", "invalid_enum"},
		{"categories non-empty", "明", func(p map[string]any) { p["categories"] = []any{} }, "categories", "invalid_value"},
		{"wuxing method enum", "明", func(p map[string]any) {
			p["wuxing"].([]any)[0].(map[string]any)["method"] = "guess"
		}, "wuxing[0].method", "invalid_enum"},
		{"wuxing element five", "明", func(p map[string]any) {
			p["wuxing"].([]any)[0].(map[string]any)["element"] = "日"
		}, "wuxing[0].element", "invalid_enum"},
		{"wuxing school required", "明", func(p map[string]any) {
			delete(p["wuxing"].([]any)[0].(map[string]any), "school")
		}, "wuxing[0].school", "missing_required"},
		{"wuxing duplicate trio", "明", func(p map[string]any) {
			p["wuxing"] = append(p["wuxing"].([]any), map[string]any{"method": "meaning", "element": "火", "school": "合成流派甲", "source": "合成资料A"})
		}, "wuxing[1]", "invalid_value"},
		{"wuxing required", "明", func(p map[string]any) { delete(p, "wuxing") }, "wuxing", "missing_required"},
		{"unknown payload field", "明", func(p map[string]any) { p["bogus"] = "x" }, "bogus", "unknown_field"},
		{"readings must be array", "明", func(p map[string]any) { p["readings"] = map[string]any{"pinyin": "x"} }, "readings", "invalid_type"},
	}
	for _, testCase := range hanziCases {
		t.Run(testCase.name, func(t *testing.T) {
			payload := dcHanziPayload("明")
			if testCase.mutate != nil {
				testCase.mutate(payload)
			}
			status, body := env.do(admin, http.MethodPost, "/api/v1/admin/data/records", dcHanziBody("hanzi", testCase.key, authorized.ID, payload), csrf, nil)
			expectError(t, status, body, http.StatusUnprocessableEntity, "validation_failed")
			_, _, details := errorDetails[dcFieldErrorsDetails](t, body)
			if !dcFieldsPresent(details, testCase.wantField, testCase.wantCode) {
				t.Fatalf("expected %s/%s, got %s", testCase.wantField, testCase.wantCode, body)
			}
		})
	}

	// Chinese wuxing method names are accepted and normalized; multiple
	// schools and sources coexist; optional empty fields are not stored.
	payload := dcHanziPayload("明")
	payload["notes"] = "   "
	payload["readings"] = []any{map[string]any{"pinyin": "ming2"}}
	payload["wuxing"] = []any{
		map[string]any{"method": "字义", "element": "火", "school": "合成流派甲", "source": "合成资料A", "status": "verified"},
		map[string]any{"method": "meaning", "element": "火", "school": "合成流派乙", "source": "合成资料B"},
		map[string]any{"method": "笔画", "element": "木", "school": "合成流派甲", "ruleVersion": "synthetic-1"},
	}
	valid := env.createRecordOK(admin, csrf, dcHanziBody("hanzi", "明", authorized.ID, payload))
	var stored map[string]any
	if err := json.Unmarshal(valid.Payload, &stored); err != nil {
		t.Fatalf("decode stored payload: %v", err)
	}
	if _, present := stored["notes"]; present {
		t.Fatalf("empty optional notes must not be stored: %s", valid.Payload)
	}
	entries, ok := stored["wuxing"].([]any)
	if !ok || len(entries) != 3 {
		t.Fatalf("multi-school wuxing not stored: %s", valid.Payload)
	}
	first, _ := entries[0].(map[string]any)
	third, _ := entries[2].(map[string]any)
	if first["method"] != "meaning" || first["status"] != "verified" || third["method"] != "strokes" || third["ruleVersion"] != "synthetic-1" {
		t.Fatalf("wuxing normalization wrong: %s", valid.Payload)
	}

	// ---- Authorization gate: pending/restricted can be drafted and submitted
	// but never approved until the source is authorized.
	pendingRecord := env.createRecordOK(admin, csrf, dcHanziBody("hanzi", "月", pending.ID, dcHanziPayload("月")))
	status, body := env.do(admin, http.MethodPost, "/api/v1/admin/data/records/"+pendingRecord.ID+"/submit", nil, csrf, nil)
	mustStatus(t, status, body, http.StatusOK)
	status, body = env.do(admin2, http.MethodPost, "/api/v1/admin/data/records/"+pendingRecord.ID+"/review", map[string]any{"decision": "approve", "note": "待授权不应通过"}, admin2Session.CSRFToken, nil)
	expectError(t, status, body, http.StatusUnprocessableEntity, "source_not_authorized")
	_, message, authDetails := errorDetails[dcSourceAuthDetails](t, body)
	if authDetails.SourceID != pending.ID || authDetails.AuthorizationStatus != "pending" || authDetails.RequiredAuthorizationStatus != "authorized" || authDetails.Hint == "" || !strings.Contains(message, "pending") {
		t.Fatalf("source_not_authorized details incomplete: %s", body)
	}
	status, body = env.do(admin, http.MethodGet, "/api/v1/admin/data/records/"+pendingRecord.ID, nil, "", nil)
	mustStatus(t, status, body, http.StatusOK)
	if current := decode[datacenter.Record](t, body); current.ReviewStatus != "in_review" || current.Version != 2 || current.ReviewedBy != "" {
		t.Fatalf("failed authorization approve must not change record: %+v", current)
	}

	// Restricted sources also cannot be approved, but rejection is allowed.
	restrictedRecord := env.createRecordOK(admin, csrf, dcHanziBody("hanzi", "星", restricted.ID, dcHanziPayload("星")))
	status, body = env.do(admin, http.MethodPost, "/api/v1/admin/data/records/"+restrictedRecord.ID+"/submit", nil, csrf, nil)
	mustStatus(t, status, body, http.StatusOK)
	status, body = env.do(admin2, http.MethodPost, "/api/v1/admin/data/records/"+restrictedRecord.ID+"/review", map[string]any{"decision": "approve", "note": "受限不应通过"}, admin2Session.CSRFToken, nil)
	expectError(t, status, body, http.StatusUnprocessableEntity, "source_not_authorized")
	_, _, restrictedDetails := errorDetails[dcSourceAuthDetails](t, body)
	if restrictedDetails.AuthorizationStatus != "restricted" {
		t.Fatalf("restricted detail mismatch: %s", body)
	}
	status, body = env.do(admin2, http.MethodPost, "/api/v1/admin/data/records/"+restrictedRecord.ID+"/review", map[string]any{"decision": "reject", "note": "受限来源先驳回"}, admin2Session.CSRFToken, nil)
	mustStatus(t, status, body, http.StatusOK)
	if rejected := decode[datacenter.Record](t, body); rejected.ReviewStatus != "rejected" {
		t.Fatalf("rejecting a restricted source record should succeed: %+v", rejected)
	}

	// Import apply is allowed while the source is still pending (preparation
	// and review can proceed); it only creates drafts.
	importData := makeDCCSV(t, [][]string{
		{"key", "sourceId", "headword", "definition"},
		{"pending-dict-1", pending.ID, "合成待授权词头", "合成待授权释义"},
	})
	status, body, _ = env.upload(admin, "/api/v1/admin/data/imports/preview",
		importFields("dictionary", "csv", nil), "synthetic-pending.csv", importData, csrf)
	mustStatus(t, status, body, http.StatusOK)
	pendingPreview := decode[datacenter.ImportPreview](t, body)
	if pendingPreview.ErrorRows != 0 || pendingPreview.ValidRows != 1 {
		t.Fatalf("pending-source import preview should be valid: %+v", pendingPreview)
	}
	status, body, _ = env.upload(admin, "/api/v1/admin/data/imports",
		importFields("dictionary", "csv", map[string]string{"previewDigest": pendingPreview.PreviewDigest}), "synthetic-pending.csv", importData, csrf)
	mustStatus(t, status, body, http.StatusCreated)
	pendingBatch := decode[datacenter.ImportBatch](t, body)
	if pendingBatch.AppliedRows != 1 {
		t.Fatalf("pending-source import should apply: %+v", pendingBatch)
	}

	// After the source is authorized, the same in-review record can be approved.
	status, body = env.do(admin, http.MethodPatch, "/api/v1/admin/data/sources/"+pending.ID, map[string]any{"authorizationStatus": "authorized"}, csrf, nil)
	mustStatus(t, status, body, http.StatusOK)
	status, body = env.do(admin2, http.MethodPost, "/api/v1/admin/data/records/"+pendingRecord.ID+"/review", map[string]any{"decision": "approve", "note": "授权后通过"}, admin2Session.CSRFToken, nil)
	mustStatus(t, status, body, http.StatusOK)
	if approved := decode[datacenter.Record](t, body); approved.ReviewStatus != "approved" || approved.Version != 3 || approved.ReviewedByEmail != "auth-approver@example.test" {
		t.Fatalf("approval after authorization failed: %+v", approved)
	}
}

func TestDataCenterKnowledgeRelatedEntries(t *testing.T) {
	env := newTestEnv(t)
	admin, csrf := env.adminLogin()
	source := env.createSourceOK(admin, csrf, sourceInput("synthetic-knowledge-relations", "合成知识关联来源", "knowledge", "authorized"))

	payload := map[string]any{
		"title":   "合成知识关联",
		"content": "合成内容",
		"relatedEntries": []any{
			map[string]any{"dataset": "hanzi", "key": "明", "relation": "uses", "note": "合成关联"},
			// Declarative only: target existence is not required at write time.
			map[string]any{"dataset": "knowledge", "key": "later-batch-entry"},
		},
	}
	created := env.createRecordOK(admin, csrf, map[string]any{
		"datasetId": "knowledge", "key": "synthetic-knowledge-relations", "sourceId": source.ID, "payload": payload,
	})
	if created.DatasetID != "knowledge" || created.Version != 1 || created.ReviewStatus != "draft" {
		t.Fatalf("unexpected knowledge record: %+v", created)
	}
	if !strings.Contains(string(created.Payload), `"relatedEntries"`) || !strings.Contains(string(created.Payload), `"relation":"uses"`) {
		t.Fatalf("relatedEntries missing from stored payload: %s", created.Payload)
	}

	invalid := map[string]any{
		"title": "合成知识关联", "content": "合成内容",
		"relatedEntries": []any{map[string]any{"dataset": "bogus", "key": "明"}},
	}
	status, body := env.do(admin, http.MethodPost, "/api/v1/admin/data/records", map[string]any{
		"datasetId": "knowledge", "key": "synthetic-knowledge-invalid", "sourceId": source.ID, "payload": invalid,
	}, csrf, nil)
	expectError(t, status, body, http.StatusUnprocessableEntity, "validation_failed")
	_, _, details := errorDetails[dcFieldErrorsDetails](t, body)
	if !dcFieldsPresent(details, "relatedEntries[0].dataset", "invalid_enum") {
		t.Fatalf("relatedEntries validation detail missing: %s", body)
	}
}

func TestDataCenterImportPreviewApplyRollback(t *testing.T) {
	env := newTestEnv(t)
	admin, csrf := env.adminLogin()
	admin2, admin2Session := env.createDataAdmin(admin, csrf, "import-approver@example.test", "DataAdminPassw0rd-2026!")
	reviewer, reviewerSession := env.createReviewer(admin, csrf, "import-reviewer@example.test", "ReviewerPassw0rd-2026!")
	source := env.createSourceOK(admin, csrf, sourceInput("synthetic-import-hanzi", "合成汉字导入来源", "dictionary", "authorized"))
	_ = reviewerSession
	ruleService, err := rules.NewService(context.Background(), env.db)
	if err != nil {
		t.Fatalf("rules service: %v", err)
	}
	if _, err := ruleService.CreateRule(context.Background(),
		rules.Actor{UserID: "import-rule-root", Email: "import-rule-root@example.test", RequestID: "req-import-impact", IP: "127.0.0.1"},
		rules.RuleDraftInput{
			RuleKey: rules.RuleKeySample, Name: "合成导入影响规则", Module: rules.ModuleSample, Version: "9.9.8",
			AlgorithmVersion: core.AlgorithmVersion, Scope: "导入影响测试", Description: "仅用于导入预览影响分析的合成规则",
			Params: json.RawMessage(`{"coefficient":3,"offset":7}`), DataRefs: []string{"hanzi"},
			AffectedFields: []string{"result"}, ChangeNote: "导入预览影响测试",
		}); err != nil {
		t.Fatalf("create import impact rule: %v", err)
	}

	const previewPath = "/api/v1/admin/data/imports/preview"
	const applyPath = "/api/v1/admin/data/imports"
	mapping := map[string]string{
		"记录键": "key", "来源": "sourceId", "汉字": "char", "笔画体系": "strokeSystems", "用字分类": "categories", "五行": "wuxing",
	}
	rows := [][]string{
		{"记录键", "来源", "汉字", "笔画体系", "用字分类", "五行"},
		{"明", source.ID, "明", dcStrokesJSON(), `["high_frequency"]`, dcWuxingJSON()},
		{"月", source.ID, "月", dcStrokesJSON(), `["bogus"]`, dcWuxingJSON()},
		{"星", source.ID, "星", `not-json`, `["general"]`, dcWuxingJSON()},
		{"明", source.ID, "明", dcStrokesJSON(), `["rare"]`, dcWuxingJSON()},
		{"日", source.ID, "日", dcStrokesJSON(), `["general"]`, ``},
		{"天", "missing-source-id", "天", dcStrokesJSON(), `["general"]`, dcWuxingJSON()},
		{"地", source.ID, "地", dcStrokesJSON(), `["general"]`, dcWuxingJSON()},
		{"人", source.ID, "月", dcStrokesJSON(), `["general"]`, dcWuxingJSON()},
		{"水", "", "水", dcStrokesJSON(), `["general"]`, dcWuxingJSON()},
	}
	csvData := makeDCCSV(t, rows)
	const fileName = "synthetic-hanzi-import.csv"
	fieldsWith := func(extra map[string]string) map[string]string {
		inner := map[string]string{"mapping": dcMappingJSON(t, mapping)}
		for key, value := range extra {
			inner[key] = value
		}
		return importFields("hanzi", "csv", inner)
	}

	// CSRF and permission guards apply to multipart previews.
	status, body, _ := env.upload(admin, previewPath, fieldsWith(nil), fileName, csvData, "")
	expectError(t, status, body, http.StatusForbidden, "csrf_invalid")
	status, body, _ = env.upload(reviewer, previewPath, fieldsWith(nil), fileName, csvData, reviewerSession.CSRFToken)
	expectError(t, status, body, http.StatusForbidden, "forbidden")

	// Preview reports columns, mapping, all row errors and a stable digest,
	// without writing records, versions or batches.
	status, body, _ = env.upload(admin, previewPath, fieldsWith(nil), fileName, csvData, csrf)
	mustStatus(t, status, body, http.StatusOK)
	preview := decode[datacenter.ImportPreview](t, body)
	var previewWithImpact struct {
		DataImpact *dcDatasetImpact `json:"dataImpact"`
	}
	if err := json.Unmarshal(body, &previewWithImpact); err != nil {
		t.Fatalf("decode import preview impact: %v", err)
	}
	if previewWithImpact.DataImpact == nil || previewWithImpact.DataImpact.Dataset.Key != "hanzi" ||
		len(previewWithImpact.DataImpact.Rules) != 1 || previewWithImpact.DataImpact.Rules[0].RuleKey != rules.RuleKeySample ||
		previewWithImpact.DataImpact.PublishedRules != 0 || previewWithImpact.DataImpact.AutoRecompute ||
		len(previewWithImpact.DataImpact.Modules) != 1 || previewWithImpact.DataImpact.Modules[0] != rules.ModuleSample ||
		previewWithImpact.DataImpact.History.Supported {
		t.Fatalf("import preview missing data impact: %+v", previewWithImpact.DataImpact)
	}
	if preview.TotalRows != 9 || preview.ValidRows != 2 || preview.ErrorRows != 7 || len(preview.Errors) != 7 {
		t.Fatalf("unexpected preview counts: total=%d valid=%d errors=%d list=%d", preview.TotalRows, preview.ValidRows, preview.ErrorRows, len(preview.Errors))
	}
	if len(preview.Columns) != 6 || preview.Columns[0] != "记录键" || preview.Columns[5] != "五行" {
		t.Fatalf("unexpected preview columns: %#v", preview.Columns)
	}
	if preview.Mapping["记录键"] != "key" || preview.Mapping["来源"] != "sourceId" || preview.Mapping["汉字"] != "char" || preview.Mapping["笔画体系"] != "strokeSystems" || preview.Mapping["用字分类"] != "categories" || preview.Mapping["五行"] != "wuxing" {
		t.Fatalf("unexpected effective mapping: %#v", preview.Mapping)
	}
	wantErrors := map[int]struct {
		field  string
		column string
		code   string
	}{
		2: {"categories[0]", "用字分类", "invalid_enum"},
		3: {"strokeSystems", "笔画体系", "invalid_json"},
		4: {"key", "记录键", "duplicate_key"},
		5: {"wuxing", "五行", "missing_required"},
		6: {"sourceId", "来源", "source_not_found"},
		8: {"key", "记录键", "key_mismatch"},
		9: {"sourceId", "来源", "missing_required"},
	}
	for _, item := range preview.Errors {
		want, ok := wantErrors[item.Row]
		if !ok {
			t.Fatalf("unexpected error row: %+v", item)
		}
		if item.Field != want.field || item.Column != want.column || item.Code != want.code || item.Key == "" || item.Message == "" {
			t.Fatalf("unexpected row error: %+v want=%+v", item, want)
		}
		delete(wantErrors, item.Row)
	}
	if len(wantErrors) != 0 {
		t.Fatalf("missing expected row errors: %v", wantErrors)
	}
	if preview.Impact.Create != 2 || preview.Impact.Update != 0 || preview.Impact.ValidRows != 2 || preview.Impact.ErrorRows != 7 || preview.Impact.SkippedRows != 7 {
		t.Fatalf("unexpected preview impact: %+v", preview.Impact)
	}
	if preview.CanApply || preview.RowsTruncated || len(preview.PreviewDigest) != 64 || preview.SkipInvalidRows || preview.SourceID != "" {
		t.Fatalf("unexpected preview metadata: %+v", preview)
	}
	if len(preview.Rows) != 2 || preview.Rows[0].Row != 1 || preview.Rows[0].Key != "明" || preview.Rows[0].Action != "create" || preview.Rows[0].SourceID != source.ID || preview.Rows[0].CurrentVersion != 0 || preview.Rows[1].Row != 7 || preview.Rows[1].Key != "地" {
		t.Fatalf("unexpected preview rows: %+v", preview.Rows)
	}
	if !strings.Contains(string(preview.Rows[0].Payload), `"char":"明"`) || !strings.Contains(string(preview.Rows[0].Payload), `"strokeSystems"`) {
		t.Fatalf("preview payload not normalized: %s", preview.Rows[0].Payload)
	}
	for table, want := range map[string]int{
		"reference_records": 0, "reference_record_versions": 0, "reference_import_batches": 0, "reference_import_rows": 0,
	} {
		var count int
		if err := env.db.Get(&count, "SELECT COUNT(*) FROM "+table); err != nil || count != want {
			t.Fatalf("preview must not write %s: count=%d want=%d err=%v", table, count, want, err)
		}
	}

	// skipInvalidRows is part of the preview: it changes canApply and digest.
	status, body, _ = env.upload(admin, previewPath, fieldsWith(map[string]string{"skipInvalidRows": "true"}), fileName, csvData, csrf)
	mustStatus(t, status, body, http.StatusOK)
	skipPreview := decode[datacenter.ImportPreview](t, body)
	if !skipPreview.CanApply || skipPreview.PreviewDigest == preview.PreviewDigest || !skipPreview.SkipInvalidRows || skipPreview.ErrorRows != 7 || skipPreview.ValidRows != 2 {
		t.Fatalf("unexpected skip preview: %+v", skipPreview)
	}

	// Default behavior: any error row blocks the whole import with 422 import_has_errors.
	status, body, _ = env.upload(admin, applyPath, fieldsWith(map[string]string{"previewDigest": preview.PreviewDigest}), fileName, csvData, csrf)
	code, _, importDetails := errorDetails[dcImportErrorDetails](t, body)
	if status != http.StatusUnprocessableEntity || code != "import_has_errors" || importDetails.ErrorRows != 7 || importDetails.ValidRows != 2 || importDetails.TotalRows != 9 || len(importDetails.Errors) != 7 {
		t.Fatalf("unexpected import_has_errors response: %d %s", status, body)
	}
	// Missing and mismatched digests are rejected before any write.
	status, body, _ = env.upload(admin, applyPath, fieldsWith(map[string]string{"skipInvalidRows": "true"}), fileName, csvData, csrf)
	expectError(t, status, body, http.StatusUnprocessableEntity, "validation_failed")
	_, _, digestErrors := errorDetails[dcFieldErrorsDetails](t, body)
	if !dcFieldsPresent(digestErrors, "previewDigest", "missing_required") {
		t.Fatalf("missing previewDigest detail absent: %s", body)
	}
	status, body, _ = env.upload(admin, applyPath, fieldsWith(map[string]string{"skipInvalidRows": "true", "previewDigest": strings.Repeat("0", 64)}), fileName, csvData, csrf)
	expectError(t, status, body, http.StatusConflict, "preview_digest_mismatch")
	for table, want := range map[string]int{"reference_records": 0, "reference_import_batches": 0} {
		var count int
		if err := env.db.Get(&count, "SELECT COUNT(*) FROM "+table); err != nil || count != want {
			t.Fatalf("failed apply must not write %s: count=%d err=%v", table, count, err)
		}
	}

	// skipInvalidRows=true applies only valid rows and records skipped rows.
	status, body, _ = env.upload(admin, applyPath, fieldsWith(map[string]string{"skipInvalidRows": "true", "previewDigest": skipPreview.PreviewDigest}), fileName, csvData, csrf)
	mustStatus(t, status, body, http.StatusCreated)
	batch := decode[datacenter.ImportBatch](t, body)
	if batch.ID == "" || batch.DatasetID != "hanzi" || batch.Format != "csv" || batch.FileName != fileName || batch.FileSize != len(csvData) || batch.FileSHA256 == "" || batch.PreviewDigest != skipPreview.PreviewDigest {
		t.Fatalf("unexpected batch metadata: %+v", batch)
	}
	if batch.Status != "applied" || !batch.SkipInvalidRows || batch.TotalRows != 9 || batch.ValidRows != 2 || batch.ErrorRows != 7 || batch.AppliedRows != 2 || batch.SkippedRows != 7 || batch.RolledBackAt != nil || batch.Rollback != nil {
		t.Fatalf("unexpected batch counts/status: %+v", batch)
	}
	if batch.CreatedByEmail != "root@example.test" || batch.Mapping["来源"] != "sourceId" || len(batch.Rows) != 9 {
		t.Fatalf("unexpected batch details: %+v", batch)
	}
	appliedRows := map[string]datacenter.ImportBatchRow{}
	skippedCount := 0
	for _, row := range batch.Rows {
		switch row.Status {
		case "skipped":
			skippedCount++
			if len(row.Errors) == 0 || row.RecordID != "" || row.Action != "" || row.AfterVersion != 0 || row.RollbackStatus != "" {
				t.Fatalf("skipped batch row malformed: %+v", row)
			}
		case "applied":
			appliedRows[row.Key] = row
			if len(row.Errors) != 0 || row.Action != "created" || row.RecordID == "" || row.BeforeVersion != 0 || row.AfterVersion != 1 || row.RollbackStatus != "" {
				t.Fatalf("applied batch row malformed: %+v", row)
			}
		default:
			t.Fatalf("unexpected batch row status: %+v", row)
		}
	}
	if skippedCount != 7 || len(appliedRows) != 2 || appliedRows["明"].RecordID == "" || appliedRows["地"].RecordID == "" {
		t.Fatalf("batch rows not split correctly: skipped=%d applied=%v", skippedCount, appliedRows)
	}

	// Applied records are active drafts at version 1 with an imported version.
	for _, key := range []string{"明", "地"} {
		status, body = env.do(admin, http.MethodGet, "/api/v1/admin/data/records/"+appliedRows[key].RecordID, nil, "", nil)
		mustStatus(t, status, body, http.StatusOK)
		record := decode[datacenter.Record](t, body)
		if record.Version != 1 || record.ReviewStatus != "draft" || !record.Active || record.SourceID != source.ID || record.CreatedByEmail != "root@example.test" {
			t.Fatalf("unexpected imported record %s: %+v", key, record)
		}
		status, body = env.do(admin, http.MethodGet, "/api/v1/admin/data/records/"+record.ID+"/history", nil, "", nil)
		mustStatus(t, status, body, http.StatusOK)
		recordHistory := decode[dcPage[datacenter.RecordVersion]](t, body)
		if recordHistory.Total != 1 || recordHistory.Items[0].Action != "imported" || recordHistory.Items[0].BatchID != batch.ID || recordHistory.Items[0].ContentAuthorEmail != "root@example.test" {
			t.Fatalf("unexpected imported history for %s: %+v", key, recordHistory)
		}
	}
	var recordCount int
	if err := env.db.Get(&recordCount, `SELECT COUNT(*) FROM reference_records WHERE dataset_id = 'hanzi'`); err != nil || recordCount != 2 {
		t.Fatalf("applied records=%d err=%v", recordCount, err)
	}
	status, body = env.do(admin, http.MethodGet, "/api/v1/admin/audit-logs?limit=100", nil, "", nil)
	mustStatus(t, status, body, http.StatusOK)
	for _, action := range []string{"data.import.applied", "data.record.created"} {
		if !strings.Contains(string(body), action) {
			t.Fatalf("audit action %s missing: %s", action, body)
		}
	}

	// Batch list/detail (read permission) and rollback guards.
	status, body = env.do(reviewer, http.MethodGet, "/api/v1/admin/data/imports", nil, "", nil)
	mustStatus(t, status, body, http.StatusOK)
	batchList := decode[dcPage[datacenter.ImportBatch]](t, body)
	if batchList.Total != 1 || len(batchList.Items) != 1 || batchList.Items[0].ID != batch.ID || len(batchList.Items[0].Rows) != 0 || batchList.Items[0].Rollback != nil {
		t.Fatalf("unexpected batch list: %s", body)
	}
	status, body = env.do(reviewer, http.MethodGet, "/api/v1/admin/data/imports/"+batch.ID, nil, "", nil)
	mustStatus(t, status, body, http.StatusOK)
	detail := decode[datacenter.ImportBatch](t, body)
	if len(detail.Rows) != 9 || detail.Rollback != nil || detail.Status != "applied" {
		t.Fatalf("unexpected batch detail: %+v", detail)
	}
	status, body = env.do(reviewer, http.MethodGet, "/api/v1/admin/data/imports/does-not-exist", nil, "", nil)
	expectError(t, status, body, http.StatusNotFound, "not_found")
	status, body = env.do(reviewer, http.MethodPost, "/api/v1/admin/data/imports/"+batch.ID+"/rollback", nil, reviewerSession.CSRFToken, nil)
	expectError(t, status, body, http.StatusForbidden, "forbidden")
	status, body = env.do(admin, http.MethodPost, "/api/v1/admin/data/imports/"+batch.ID+"/rollback", nil, "", nil)
	expectError(t, status, body, http.StatusForbidden, "csrf_invalid")

	// Second admin rolls back: batch-created records are retired, history kept.
	status, body = env.do(admin2, http.MethodPost, "/api/v1/admin/data/imports/"+batch.ID+"/rollback", nil, admin2Session.CSRFToken, nil)
	mustStatus(t, status, body, http.StatusOK)
	rolledBack := decode[datacenter.ImportBatch](t, body)
	if rolledBack.Status != "rolled_back" || rolledBack.RolledBackByEmail != "import-approver@example.test" || rolledBack.RolledBackAt == nil || rolledBack.Rollback == nil {
		t.Fatalf("unexpected rollback batch: %+v", rolledBack)
	}
	if len(rolledBack.Rollback.Retired) != 2 || len(rolledBack.Rollback.Restored) != 0 || len(rolledBack.Rollback.Skipped) != 0 {
		t.Fatalf("unexpected rollback summary: %+v", rolledBack.Rollback)
	}
	retiredKeys := map[string]bool{}
	for _, entry := range rolledBack.Rollback.Retired {
		retiredKeys[entry.Key] = true
		if entry.RecordID == "" || entry.Version != 2 {
			t.Fatalf("unexpected retired entry: %+v", entry)
		}
	}
	if !retiredKeys["明"] || !retiredKeys["地"] {
		t.Fatalf("rollback retired keys wrong: %+v", retiredKeys)
	}
	for _, row := range rolledBack.Rows {
		if row.Status == "applied" {
			if row.RollbackStatus != "retired" || row.RollbackVersion != 2 || row.RollbackObservedVersion != 1 {
				t.Fatalf("unexpected applied-row rollback state: %+v", row)
			}
		} else if row.RollbackStatus != "" {
			t.Fatalf("skipped rows must stay untouched by rollback: %+v", row)
		}
	}
	recordID := appliedRows["明"].RecordID
	status, body = env.do(admin, http.MethodGet, "/api/v1/admin/data/records/"+recordID, nil, "", nil)
	mustStatus(t, status, body, http.StatusOK)
	afterRollback := decode[datacenter.Record](t, body)
	if afterRollback.Version != 2 || afterRollback.Active || afterRollback.ReviewStatus != "draft" || afterRollback.RetiredBy == "" || afterRollback.RetiredAt == nil {
		t.Fatalf("rolled-back created record must be retired at v2: %+v", afterRollback)
	}
	status, body = env.do(admin, http.MethodGet, "/api/v1/admin/data/records/"+recordID+"/history", nil, "", nil)
	mustStatus(t, status, body, http.StatusOK)
	rollbackHistory := decode[dcPage[datacenter.RecordVersion]](t, body)
	if rollbackHistory.Total != 2 || rollbackHistory.Items[0].Action != "rolled_back" || rollbackHistory.Items[0].Active || rollbackHistory.Items[0].BatchID != batch.ID || rollbackHistory.Items[0].CreatedByEmail != "import-approver@example.test" || rollbackHistory.Items[1].Action != "imported" || !rollbackHistory.Items[1].Active {
		t.Fatalf("rollback history wrong: %+v", rollbackHistory)
	}
	// The record is retained (not deleted): it still exists and history remains.
	var exists int
	if err := env.db.Get(&exists, `SELECT COUNT(*) FROM reference_records WHERE id = ?`, recordID); err != nil || exists != 1 {
		t.Fatalf("rollback must not delete records: exists=%d err=%v", exists, err)
	}
	status, body = env.do(admin, http.MethodGet, "/api/v1/admin/audit-logs?limit=100", nil, "", nil)
	mustStatus(t, status, body, http.StatusOK)
	for _, action := range []string{"data.import.rolled_back", "data.record.retired"} {
		if !strings.Contains(string(body), action) {
			t.Fatalf("rollback audit action %s missing: %s", action, body)
		}
	}

	// Repeated rollback conflicts and must not append versions.
	status, body = env.do(admin, http.MethodPost, "/api/v1/admin/data/imports/"+batch.ID+"/rollback", nil, csrf, nil)
	expectError(t, status, body, http.StatusConflict, "import_already_rolled_back")
	_, _, repeatDetails := errorDetails[struct {
		ImportID string `json:"importId"`
	}](t, body)
	if repeatDetails.ImportID != batch.ID {
		t.Fatalf("import_already_rolled_back details wrong: %s", body)
	}
	status, body = env.do(admin, http.MethodGet, "/api/v1/admin/data/records/"+recordID, nil, "", nil)
	mustStatus(t, status, body, http.StatusOK)
	if current := decode[datacenter.Record](t, body); current.Version != 2 || current.Active {
		t.Fatalf("repeated rollback changed the record: %+v", current)
	}
	status, body = env.do(admin, http.MethodGet, "/api/v1/admin/data/imports/"+batch.ID, nil, "", nil)
	mustStatus(t, status, body, http.StatusOK)
	afterDetail := decode[datacenter.ImportBatch](t, body)
	if afterDetail.Status != "rolled_back" || afterDetail.Rollback == nil || len(afterDetail.Rollback.Retired) != 2 {
		t.Fatalf("batch detail after rollback wrong: %+v", afterDetail)
	}
}

func TestDataCenterRollbackDoesNotOverwriteLaterBatchChanges(t *testing.T) {
	env := newTestEnv(t)
	admin, csrf := env.adminLogin()
	admin2, admin2Session := env.createDataAdmin(admin, csrf, "conflict-approver@example.test", "DataAdminPassw0rd-2026!")
	_ = admin2
	source := env.createSourceOK(admin, csrf, sourceInput("synthetic-rollback-dict", "合成回滚来源", "dictionary", "authorized"))
	shared := env.createRecordOK(admin, csrf, map[string]any{
		"datasetId": "dictionary", "key": "shared", "sourceId": source.ID,
		"payload": map[string]any{"headword": "合成原始", "definition": "合成原始释义"},
	})
	if shared.Version != 1 {
		t.Fatalf("shared initial version=%d", shared.Version)
	}

	applyDictionary := func(fileName string, rows [][]string) datacenter.ImportBatch {
		t.Helper()
		data := makeDCCSV(t, append([][]string{{"key", "sourceId", "headword", "definition"}}, rows...))
		status, body, _ := env.upload(admin, "/api/v1/admin/data/imports/preview", importFields("dictionary", "csv", nil), fileName, data, csrf)
		mustStatus(t, status, body, http.StatusOK)
		preview := decode[datacenter.ImportPreview](t, body)
		if preview.ErrorRows != 0 {
			t.Fatalf("unexpected errors in %s: %+v", fileName, preview.Errors)
		}
		status, body, _ = env.upload(admin, "/api/v1/admin/data/imports", importFields("dictionary", "csv", map[string]string{"previewDigest": preview.PreviewDigest}), fileName, data, csrf)
		mustStatus(t, status, body, http.StatusCreated)
		return decode[datacenter.ImportBatch](t, body)
	}
	getRecord := func(key string) datacenter.Record {
		t.Helper()
		id := dcRecordID(t, env, "dictionary", key)
		status, body := env.do(admin, http.MethodGet, "/api/v1/admin/data/records/"+id, nil, "", nil)
		mustStatus(t, status, body, http.StatusOK)
		return decode[datacenter.Record](t, body)
	}

	batch1 := applyDictionary("synthetic-batch1.csv", [][]string{
		{"shared", source.ID, "合成批次一", "合成批次一释义"},
		{"batch1-new", source.ID, "合成批次一新建", "合成批次一新建释义"},
		{"batch1-only", source.ID, "合成仅批次一", "合成仅批次一释义"},
	})
	if batch1.AppliedRows != 3 || batch1.SkippedRows != 0 {
		t.Fatalf("batch1 counts: %+v", batch1)
	}
	batch1Rows := map[string]datacenter.ImportBatchRow{}
	for _, row := range batch1.Rows {
		batch1Rows[row.Key] = row
	}
	if row := batch1Rows["shared"]; row.Action != "updated" || row.BeforeVersion != 1 || row.AfterVersion != 2 {
		t.Fatalf("batch1 shared row wrong: %+v", row)
	}
	if row := batch1Rows["batch1-new"]; row.Action != "created" || row.BeforeVersion != 0 || row.AfterVersion != 1 {
		t.Fatalf("batch1 new row wrong: %+v", row)
	}
	batch2 := applyDictionary("synthetic-batch2.csv", [][]string{
		{"shared", source.ID, "合成批次二", "合成批次二释义"},
		{"batch1-new", source.ID, "合成批次二更新", "合成批次二更新释义"},
	})
	if batch2.AppliedRows != 2 {
		t.Fatalf("batch2 counts: %+v", batch2)
	}
	batch2Rows := map[string]datacenter.ImportBatchRow{}
	for _, row := range batch2.Rows {
		batch2Rows[row.Key] = row
	}
	if row := batch2Rows["shared"]; row.BeforeVersion != 2 || row.AfterVersion != 3 {
		t.Fatalf("batch2 shared row wrong: %+v", row)
	}
	if row := batch2Rows["batch1-new"]; row.BeforeVersion != 1 || row.AfterVersion != 2 {
		t.Fatalf("batch2 new row wrong: %+v", row)
	}

	// Rolling back batch 1 must skip records changed by batch 2.
	status, body := env.do(admin2, http.MethodPost, "/api/v1/admin/data/imports/"+batch1.ID+"/rollback", nil, admin2Session.CSRFToken, nil)
	mustStatus(t, status, body, http.StatusOK)
	rollback1 := decode[datacenter.ImportBatch](t, body)
	if rollback1.Status != "rolled_back" || rollback1.Rollback == nil {
		t.Fatalf("unexpected rollback1 batch: %+v", rollback1)
	}
	if len(rollback1.Rollback.Skipped) != 2 || len(rollback1.Rollback.Retired) != 1 || len(rollback1.Rollback.Restored) != 0 {
		t.Fatalf("unexpected rollback1 summary: %+v", rollback1.Rollback)
	}
	skipByKey := map[string]datacenter.RollbackSkip{}
	for _, skip := range rollback1.Rollback.Skipped {
		skipByKey[skip.Key] = skip
		if skip.Reason != "version_conflict" || skip.RecordID == "" || skip.ExpectedVersion+1 != skip.CurrentVersion {
			t.Fatalf("unexpected conflict skip: %+v", skip)
		}
	}
	if skip := skipByKey["shared"]; skip.ExpectedVersion != 2 || skip.CurrentVersion != 3 {
		t.Fatalf("shared conflict versions wrong: %+v", skip)
	}
	if skip := skipByKey["batch1-new"]; skip.ExpectedVersion != 1 || skip.CurrentVersion != 2 {
		t.Fatalf("batch1-new conflict versions wrong: %+v", skip)
	}
	if len(rollback1.Rollback.Retired) != 1 || rollback1.Rollback.Retired[0].Key != "batch1-only" || rollback1.Rollback.Retired[0].Version != 2 {
		t.Fatalf("unexpected retired entry: %+v", rollback1.Rollback.Retired)
	}

	// Conflicting records keep batch 2's content untouched.
	currentShared := getRecord("shared")
	if currentShared.Version != 3 || !currentShared.Active || !strings.Contains(string(currentShared.Payload), "合成批次二") || strings.Contains(string(currentShared.Payload), "合成批次一释义") {
		t.Fatalf("conflicting shared record was overwritten: %+v payload=%s", currentShared, currentShared.Payload)
	}
	currentNew := getRecord("batch1-new")
	if currentNew.Version != 2 || !currentNew.Active || !strings.Contains(string(currentNew.Payload), "合成批次二更新") {
		t.Fatalf("conflicting batch1-new was overwritten: %+v payload=%s", currentNew, currentNew.Payload)
	}
	currentOnly := getRecord("batch1-only")
	if currentOnly.Version != 2 || currentOnly.Active || !strings.Contains(string(currentOnly.Payload), "合成仅批次一") {
		t.Fatalf("batch1-only should be retired with content kept: %+v payload=%s", currentOnly, currentOnly.Payload)
	}

	// Rolling back batch 2 restores its before snapshot (batch 1's state) and
	// appends versions; other batches and history are preserved.
	status, body = env.do(admin2, http.MethodPost, "/api/v1/admin/data/imports/"+batch2.ID+"/rollback", nil, admin2Session.CSRFToken, nil)
	mustStatus(t, status, body, http.StatusOK)
	rollback2 := decode[datacenter.ImportBatch](t, body)
	if rollback2.Status != "rolled_back" || rollback2.Rollback == nil || len(rollback2.Rollback.Restored) != 2 || len(rollback2.Rollback.Skipped) != 0 || len(rollback2.Rollback.Retired) != 0 {
		t.Fatalf("unexpected rollback2 summary: %+v", rollback2.Rollback)
	}
	restoredShared := getRecord("shared")
	if restoredShared.Version != 4 || !restoredShared.Active || !strings.Contains(string(restoredShared.Payload), "合成批次一") || strings.Contains(string(restoredShared.Payload), "合成批次二") {
		t.Fatalf("shared not restored to batch1 state at v4: %+v payload=%s", restoredShared, restoredShared.Payload)
	}
	restoredNew := getRecord("batch1-new")
	if restoredNew.Version != 3 || !restoredNew.Active || !strings.Contains(string(restoredNew.Payload), "合成批次一新建") || strings.Contains(string(restoredNew.Payload), "合成批次二更新") {
		t.Fatalf("batch1-new not restored to creation content at v3: %+v payload=%s", restoredNew, restoredNew.Payload)
	}
	// batch1-only was retired by batch 1's rollback and is not touched by batch 2.
	if stillOnly := getRecord("batch1-only"); stillOnly.Version != 2 || stillOnly.Active {
		t.Fatalf("batch1-only must remain retired: %+v", stillOnly)
	}

	status, body = env.do(admin, http.MethodGet, "/api/v1/admin/data/records/"+shared.ID+"/history", nil, "", nil)
	mustStatus(t, status, body, http.StatusOK)
	sharedHistory := decode[dcPage[datacenter.RecordVersion]](t, body)
	wantActions := []string{"rolled_back", "imported", "imported", "created"}
	if sharedHistory.Total != 4 || len(sharedHistory.Items) != 4 {
		t.Fatalf("shared history total=%d want=4: %s", sharedHistory.Total, body)
	}
	for index, action := range wantActions {
		if sharedHistory.Items[index].Action != action {
			t.Fatalf("shared history[%d].action=%s want=%s", index, sharedHistory.Items[index].Action, action)
		}
	}
	if sharedHistory.Items[1].BatchID != batch2.ID || sharedHistory.Items[2].BatchID != batch1.ID {
		t.Fatalf("history batch references wrong: %+v", sharedHistory.Items)
	}
	if sharedHistory.Items[0].Payload == nil || !strings.Contains(string(sharedHistory.Items[0].Payload), "合成批次一") {
		t.Fatalf("rollback version payload wrong: %s", sharedHistory.Items[0].Payload)
	}

	// Repeating either rollback is a conflict.
	for _, batchID := range []string{batch1.ID, batch2.ID} {
		status, body = env.do(admin, http.MethodPost, "/api/v1/admin/data/imports/"+batchID+"/rollback", nil, csrf, nil)
		expectError(t, status, body, http.StatusConflict, "import_already_rolled_back")
	}
	status, body = env.do(admin, http.MethodGet, "/api/v1/admin/audit-logs?limit=100", nil, "", nil)
	mustStatus(t, status, body, http.StatusOK)
	if strings.Count(string(body), "data.import.rolled_back") < 2 {
		t.Fatalf("expected two rollback audit entries: %s", body)
	}
}

func TestDataCenterExportAndReimportCSVJSONXLSX(t *testing.T) {
	env := newTestEnv(t)
	admin, csrf := env.adminLogin()
	admin2, admin2Session := env.createDataAdmin(admin, csrf, "export-approver@example.test", "DataAdminPassw0rd-2026!")
	reviewer, _ := env.createReviewer(admin, csrf, "export-reviewer@example.test", "ReviewerPassw0rd-2026!")
	source := env.createSourceOK(admin, csrf, sourceInput("synthetic-export-hanzi", "合成导出汉字来源", "dictionary", "authorized"))

	createHanzi := func(char string, extra map[string]any) datacenter.Record {
		t.Helper()
		payload := dcHanziPayload(char)
		for key, value := range extra {
			payload[key] = value
		}
		return env.createRecordOK(admin, csrf, dcHanziBody("hanzi", char, source.ID, payload))
	}
	ming := createHanzi("明", map[string]any{"notes": "合成导出备注"})
	di := createHanzi("地", nil)
	tian := createHanzi("天", nil)
	status, body := env.do(admin, http.MethodPost, "/api/v1/admin/data/records/"+ming.ID+"/submit", nil, csrf, nil)
	mustStatus(t, status, body, http.StatusOK)
	status, body = env.do(admin2, http.MethodPost, "/api/v1/admin/data/records/"+ming.ID+"/review", map[string]any{"decision": "approve", "note": "合成导出前通过"}, admin2Session.CSRFToken, nil)
	mustStatus(t, status, body, http.StatusOK)
	if approved := decode[datacenter.Record](t, body); approved.ReviewStatus != "approved" || approved.Version != 3 {
		t.Fatalf("unexpected approved seed record: %+v", approved)
	}
	status, body = env.do(admin, http.MethodPost, "/api/v1/admin/data/records/"+tian.ID+"/retire", nil, csrf, nil)
	mustStatus(t, status, body, http.StatusOK)

	// Hand-built XLSX proves real Excel import (not just export round-trip).
	xlsxData := makeDCXLSX(t, [][]string{
		{"key", "sourceId", "char", "strokeSystems", "categories", "wuxing"},
		{"甲", source.ID, "甲", dcStrokesJSON(), `["general"]`, dcWuxingJSON()},
	})
	status, body, _ = env.upload(admin, "/api/v1/admin/data/imports/preview", importFields("hanzi", "xlsx", nil), "synthetic-new-char.xlsx", xlsxData, csrf)
	mustStatus(t, status, body, http.StatusOK)
	xlsxPreview := decode[datacenter.ImportPreview](t, body)
	if xlsxPreview.TotalRows != 1 || xlsxPreview.ValidRows != 1 || xlsxPreview.ErrorRows != 0 || xlsxPreview.Impact.Create != 1 || xlsxPreview.Impact.Update != 0 {
		t.Fatalf("unexpected hand-built xlsx preview: %+v", xlsxPreview)
	}
	if xlsxPreview.Rows[0].Key != "甲" || xlsxPreview.Rows[0].Action != "create" {
		t.Fatalf("unexpected xlsx preview row: %+v", xlsxPreview.Rows[0])
	}
	status, body, _ = env.upload(admin, "/api/v1/admin/data/imports", importFields("hanzi", "xlsx", map[string]string{"previewDigest": xlsxPreview.PreviewDigest}), "synthetic-new-char.xlsx", xlsxData, csrf)
	mustStatus(t, status, body, http.StatusCreated)
	xlsxBatch := decode[datacenter.ImportBatch](t, body)
	if xlsxBatch.AppliedRows != 1 || len(xlsxBatch.Rows) != 1 || xlsxBatch.Rows[0].Action != "created" || xlsxBatch.Rows[0].Key != "甲" {
		t.Fatalf("unexpected hand-built xlsx batch: %+v", xlsxBatch)
	}

	// ---- export CSV (read permission, active records only)
	status, csvBody, headers := env.getRaw(reviewer, "/api/v1/admin/data/export?dataset=hanzi&format=csv")
	mustStatus(t, status, csvBody, http.StatusOK)
	if !strings.Contains(headers.Get("Content-Type"), "text/csv") || !strings.Contains(headers.Get("Content-Disposition"), "attachment") || !strings.HasSuffix(strings.Trim(headers.Get("Content-Disposition"), `"`), ".csv") {
		t.Fatalf("unexpected CSV export headers: %v", headers)
	}
	csvReader := csv.NewReader(bytes.NewReader(csvBody))
	csvRecords, err := csvReader.ReadAll()
	if err != nil {
		t.Fatalf("parse exported CSV: %v", err)
	}
	wantHeader := []string{"key", "sourceId", "char", "unicode", "simplified", "traditional", "radical", "structure", "strokeSystems", "readings", "categories", "wuxing", "meanings", "frequency", "nameUsage", "variants", "notes", "kangxiRadical", "normLevel", "compatibilityRisk"}
	if len(csvRecords) != 4 || strings.Join(csvRecords[0], ",") != strings.Join(wantHeader, ",") {
		t.Fatalf("unexpected CSV export shape: rows=%d header=%v", len(csvRecords), csvRecords[0])
	}
	csvRows := map[string][]string{}
	for _, row := range csvRecords[1:] {
		csvRows[row[0]] = row
	}
	if len(csvRows) != 3 || csvRows["天"] != nil || csvRows["明"] == nil || csvRows["地"] == nil || csvRows["甲"] == nil {
		t.Fatalf("CSV export must include exactly active records: %v", csvRows)
	}
	if csvRows["明"][1] != source.ID || csvRows["明"][16] != "合成导出备注" {
		t.Fatalf("CSV export source/notes wrong: %v", csvRows["明"])
	}
	var csvStrokes []any
	if err := json.Unmarshal([]byte(csvRows["明"][8]), &csvStrokes); err != nil || len(csvStrokes) != 2 {
		t.Fatalf("CSV export must JSON-encode list fields: %q err=%v", csvRows["明"][8], err)
	}
	var csvCategories []any
	if err := json.Unmarshal([]byte(csvRows["明"][10]), &csvCategories); err != nil || len(csvCategories) != 2 {
		t.Fatalf("CSV export categories wrong: %q err=%v", csvRows["明"][10], err)
	}

	// ---- export JSON
	status, jsonBody, headers := env.getRaw(reviewer, "/api/v1/admin/data/export?dataset=hanzi&format=json")
	mustStatus(t, status, jsonBody, http.StatusOK)
	if !strings.Contains(headers.Get("Content-Type"), "application/json") || !strings.Contains(headers.Get("Content-Disposition"), "attachment") {
		t.Fatalf("unexpected JSON export headers: %v", headers)
	}
	var jsonRows []map[string]any
	if err := json.Unmarshal(jsonBody, &jsonRows); err != nil {
		t.Fatalf("decode JSON export: %v (%s)", err, jsonBody)
	}
	if len(jsonRows) != 3 {
		t.Fatalf("JSON export rows=%d want=3 (active only)", len(jsonRows))
	}
	jsonByKey := map[string]map[string]any{}
	for _, row := range jsonRows {
		key, _ := row["key"].(string)
		jsonByKey[key] = row
	}
	if jsonByKey["天"] != nil || jsonByKey["明"] == nil || jsonByKey["地"] == nil || jsonByKey["甲"] == nil {
		t.Fatalf("JSON export must include exactly active records: %v", jsonByKey)
	}
	mingJSON := jsonByKey["明"]
	if mingJSON["sourceId"] != source.ID || mingJSON["char"] != "明" {
		t.Fatalf("JSON export row wrong: %#v", mingJSON)
	}
	if strokes, ok := mingJSON["strokeSystems"].([]any); !ok || len(strokes) != 2 {
		t.Fatalf("JSON export should keep list fields native: %#v", mingJSON["strokeSystems"])
	}
	meta, ok := mingJSON["_meta"].(map[string]any)
	if !ok || meta["recordId"] != ming.ID || meta["reviewStatus"] != "approved" || meta["version"].(float64) != 3 || meta["sourceCode"] != "synthetic-export-hanzi" || meta["sourceName"] != "合成导出汉字来源" || meta["active"] != true {
		t.Fatalf("JSON export metadata wrong: %#v", mingJSON["_meta"])
	}

	// ---- export XLSX
	status, xlsxBody, headers := env.getRaw(reviewer, "/api/v1/admin/data/export?dataset=hanzi&format=xlsx")
	mustStatus(t, status, xlsxBody, http.StatusOK)
	if !strings.Contains(headers.Get("Content-Type"), "spreadsheetml") || !strings.Contains(headers.Get("Content-Disposition"), ".xlsx") {
		t.Fatalf("unexpected XLSX export headers: %v", headers)
	}
	exportedFile, err := excelize.OpenReader(bytes.NewReader(xlsxBody))
	if err != nil {
		t.Fatalf("exported XLSX is not a valid workbook: %v", err)
	}
	defer func() { _ = exportedFile.Close() }()
	sheetRows, err := exportedFile.GetRows(exportedFile.GetSheetList()[0])
	if err != nil {
		t.Fatalf("read exported XLSX rows: %v", err)
	}
	if len(sheetRows) != 4 || strings.Join(sheetRows[0], ",") != strings.Join(wantHeader, ",") {
		t.Fatalf("unexpected XLSX export shape: rows=%d header=%v", len(sheetRows), sheetRows[0])
	}
	xlsxRows := map[string][]string{}
	for _, row := range sheetRows[1:] {
		xlsxRows[row[0]] = row
	}
	if len(xlsxRows) != 3 || xlsxRows["天"] != nil || xlsxRows["明"] == nil || xlsxRows["甲"] == nil {
		t.Fatalf("XLSX export must include exactly active records: %v", xlsxRows)
	}
	if err := json.Unmarshal([]byte(xlsxRows["明"][8]), &csvStrokes); err != nil || len(csvStrokes) != 2 {
		t.Fatalf("XLSX export must JSON-encode list fields: %q err=%v", xlsxRows["明"][8], err)
	}

	// ---- re-import the CSV export: updates only, new draft versions
	reimport := func(format string, data []byte, fileName string) datacenter.ImportBatch {
		t.Helper()
		status, body, _ := env.upload(admin, "/api/v1/admin/data/imports/preview", importFields("hanzi", format, nil), fileName, data, csrf)
		mustStatus(t, status, body, http.StatusOK)
		preview := decode[datacenter.ImportPreview](t, body)
		if preview.ErrorRows != 0 || preview.Impact.Create != 0 || preview.Impact.Update != 3 || len(preview.Errors) != 0 {
			t.Fatalf("re-import %s preview unexpected: %+v", format, preview)
		}
		status, body, _ = env.upload(admin, "/api/v1/admin/data/imports", importFields("hanzi", format, map[string]string{"previewDigest": preview.PreviewDigest}), fileName, data, csrf)
		mustStatus(t, status, body, http.StatusCreated)
		batch := decode[datacenter.ImportBatch](t, body)
		if batch.AppliedRows != 3 || len(batch.Rows) != 3 {
			t.Fatalf("re-import %s batch unexpected: %+v", format, batch)
		}
		for _, row := range batch.Rows {
			if row.Action != "updated" || row.Status != "applied" {
				t.Fatalf("re-import %s row must update: %+v", format, row)
			}
		}
		return batch
	}
	csvBatch := reimport("csv", csvBody, "synthetic-export.csv")
	status, body = env.do(admin, http.MethodGet, "/api/v1/admin/data/records/"+ming.ID, nil, "", nil)
	mustStatus(t, status, body, http.StatusOK)
	afterCSV := decode[datacenter.Record](t, body)
	if afterCSV.Version != 4 || afterCSV.ReviewStatus != "draft" || !afterCSV.Active || afterCSV.ReviewedBy != "" {
		t.Fatalf("CSV re-import should create a new draft version: %+v", afterCSV)
	}
	status, body = env.do(admin, http.MethodGet, "/api/v1/admin/data/records/"+ming.ID+"/history", nil, "", nil)
	mustStatus(t, status, body, http.StatusOK)
	afterCSVHistory := decode[dcPage[datacenter.RecordVersion]](t, body)
	if afterCSVHistory.Total != 4 || afterCSVHistory.Items[0].Action != "imported" || afterCSVHistory.Items[0].BatchID != csvBatch.ID || afterCSVHistory.Items[1].Action != "reviewed" || afterCSVHistory.Items[1].ReviewStatus != "approved" {
		t.Fatalf("CSV re-import history wrong: %+v", afterCSVHistory)
	}

	// ---- re-import the JSON export (native arrays, _meta ignored)
	jsonBatch := reimport("json", jsonBody, "synthetic-export.json")
	// ---- re-import the XLSX export (JSON-encoded list cells)
	xlsxImportBatch := reimport("xlsx", xlsxBody, "synthetic-export.xlsx")

	status, body = env.do(admin, http.MethodGet, "/api/v1/admin/data/records/"+ming.ID, nil, "", nil)
	mustStatus(t, status, body, http.StatusOK)
	finalMing := decode[datacenter.Record](t, body)
	if finalMing.Version != 6 || finalMing.ReviewStatus != "draft" || !finalMing.Active {
		t.Fatalf("final re-imported record wrong: %+v", finalMing)
	}
	var finalPayload map[string]any
	if err := json.Unmarshal(finalMing.Payload, &finalPayload); err != nil {
		t.Fatalf("decode final payload: %v", err)
	}
	if finalPayload["char"] != "明" || finalPayload["notes"] != "合成导出备注" {
		t.Fatalf("final payload lost fields across round-trips: %#v", finalPayload)
	}
	if entries, ok := finalPayload["strokeSystems"].([]any); !ok || len(entries) != 2 {
		t.Fatalf("final payload lost strokeSystems: %#v", finalPayload["strokeSystems"])
	}
	if entries, ok := finalPayload["wuxing"].([]any); !ok || len(entries) != 1 || entries[0].(map[string]any)["method"] != "meaning" {
		t.Fatalf("final payload lost wuxing: %#v", finalPayload["wuxing"])
	}
	status, body = env.do(admin, http.MethodGet, "/api/v1/admin/data/records/"+ming.ID+"/history", nil, "", nil)
	mustStatus(t, status, body, http.StatusOK)
	finalHistory := decode[dcPage[datacenter.RecordVersion]](t, body)
	wantActions := []string{"imported", "imported", "imported", "reviewed", "submitted", "created"}
	if finalHistory.Total != 6 || len(finalHistory.Items) != 6 {
		t.Fatalf("final history total=%d want=6", finalHistory.Total)
	}
	for index, action := range wantActions {
		if finalHistory.Items[index].Action != action {
			t.Fatalf("final history[%d].action=%s want=%s", index, finalHistory.Items[index].Action, action)
		}
	}
	if finalHistory.Items[0].BatchID != xlsxImportBatch.ID || finalHistory.Items[1].BatchID != jsonBatch.ID {
		t.Fatalf("final history batch references wrong: %+v", finalHistory.Items)
	}
	for _, key := range []string{"地", "甲"} {
		id := dcRecordID(t, env, "hanzi", key)
		status, body = env.do(admin, http.MethodGet, "/api/v1/admin/data/records/"+id, nil, "", nil)
		mustStatus(t, status, body, http.StatusOK)
		if record := decode[datacenter.Record](t, body); record.Version != 4 {
			t.Fatalf("expected %s at v4 after CSV+JSON+XLSX re-imports, got %+v", key, record)
		}
	}
	if tian.ID == "" || di.ID == "" {
		t.Fatalf("fixture ids missing")
	}
	// Retired records remain excluded and untouched by re-imports.
	status, body = env.do(admin, http.MethodGet, "/api/v1/admin/data/records/"+tian.ID, nil, "", nil)
	mustStatus(t, status, body, http.StatusOK)
	if retired := decode[datacenter.Record](t, body); retired.Version != 2 || retired.Active {
		t.Fatalf("retired record should stay retired: %+v", retired)
	}

	// Export validation and permission errors.
	status, body = env.do(reviewer, http.MethodGet, "/api/v1/admin/data/export?dataset=does-not-exist&format=csv", nil, "", nil)
	expectError(t, status, body, http.StatusNotFound, "not_found")
	status, body = env.do(reviewer, http.MethodGet, "/api/v1/admin/data/export?dataset=hanzi&format=yaml", nil, "", nil)
	expectError(t, status, body, http.StatusUnprocessableEntity, "validation_failed")
	status, body = env.do(reviewer, http.MethodGet, "/api/v1/admin/data/export?format=csv", nil, "", nil)
	expectError(t, status, body, http.StatusUnprocessableEntity, "validation_failed")
}

func TestDataCenterImportLimitsAndInvalidRequests(t *testing.T) {
	env := newTestEnv(t)
	admin, csrf := env.adminLogin()
	source := env.createSourceOK(admin, csrf, sourceInput("synthetic-limits-01", "合成限制测试来源", "dictionary", "authorized"))
	const previewPath = "/api/v1/admin/data/imports/preview"
	const applyPath = "/api/v1/admin/data/imports"
	smallCSV := makeDCCSV(t, [][]string{
		{"key", "sourceId", "headword", "definition"},
		{"limit-1", source.ID, "合成词头", "合成释义"},
	})
	validFields := importFields("dictionary", "csv", nil)

	// Missing file / datasetId / format and unsupported format.
	status, body, _ := env.upload(admin, previewPath, validFields, "", nil, csrf)
	expectError(t, status, body, http.StatusUnprocessableEntity, "validation_failed")
	status, body, _ = env.upload(admin, previewPath, map[string]string{"format": "csv"}, "x.csv", smallCSV, csrf)
	expectError(t, status, body, http.StatusUnprocessableEntity, "validation_failed")
	status, body, _ = env.upload(admin, previewPath, map[string]string{"datasetId": "dictionary"}, "x.csv", smallCSV, csrf)
	expectError(t, status, body, http.StatusUnprocessableEntity, "validation_failed")
	status, body, _ = env.upload(admin, previewPath, map[string]string{"datasetId": "dictionary", "format": "yaml"}, "x.yaml", smallCSV, csrf)
	expectError(t, status, body, http.StatusUnprocessableEntity, "validation_failed")
	status, body, _ = env.upload(admin, previewPath, importFields("does-not-exist", "csv", nil), "x.csv", smallCSV, csrf)
	expectError(t, status, body, http.StatusNotFound, "not_found")
	status, body, _ = env.upload(admin, previewPath, importFields("dictionary", "csv", map[string]string{"sourceId": "unknown-source"}), "x.csv", smallCSV, csrf)
	expectError(t, status, body, http.StatusNotFound, "not_found")

	// Mapping structural errors.
	status, body, _ = env.upload(admin, previewPath, importFields("dictionary", "csv", map[string]string{"mapping": "{bad"}), "x.csv", smallCSV, csrf)
	expectError(t, status, body, http.StatusUnprocessableEntity, "invalid_mapping")
	status, body, _ = env.upload(admin, previewPath, importFields("dictionary", "csv", map[string]string{"mapping": `{"key":"bogus"}`}), "x.csv", smallCSV, csrf)
	expectError(t, status, body, http.StatusUnprocessableEntity, "invalid_mapping")
	status, body, _ = env.upload(admin, previewPath, importFields("dictionary", "csv", map[string]string{"mapping": `{"no-such-column":"key"}`}), "x.csv", smallCSV, csrf)
	expectError(t, status, body, http.StatusUnprocessableEntity, "invalid_mapping")
	noKeyCSV := makeDCCSV(t, [][]string{{"headword", "definition"}, {"合成词头", "合成释义"}})
	status, body, _ = env.upload(admin, previewPath, importFields("dictionary", "csv", map[string]string{"mapping": `{"headword":"headword","definition":"definition"}`}), "x.csv", noKeyCSV, csrf)
	expectError(t, status, body, http.StatusUnprocessableEntity, "invalid_mapping")
	status, body, _ = env.upload(admin, previewPath, importFields("dictionary", "csv", map[string]string{"mapping": `{"key":"key","sourceId":"key"}`}), "x.csv", smallCSV, csrf)
	expectError(t, status, body, http.StatusUnprocessableEntity, "invalid_mapping")

	// Row limit (500) and file size limit (5 MiB).
	tooMany := make([][]string, 0, datacenter.MaxImportRows+2)
	tooMany = append(tooMany, []string{"key"})
	for i := 0; i < datacenter.MaxImportRows+1; i++ {
		tooMany = append(tooMany, []string{"k"})
	}
	status, body, _ = env.upload(admin, previewPath, importFields("dictionary", "csv", nil), "too-many.csv", makeDCCSV(t, tooMany), csrf)
	expectError(t, status, body, http.StatusUnprocessableEntity, "too_many_rows")
	huge := bytes.Repeat([]byte("a"), datacenter.MaxImportFileBytes+1)
	status, body, _ = env.upload(admin, previewPath, validFields, "too-big.csv", huge, csrf)
	expectError(t, status, body, http.StatusRequestEntityTooLarge, "file_too_large")

	// Non-multipart body is a 400, not a 500.
	status, body = env.do(admin, http.MethodPost, previewPath, map[string]any{"datasetId": "dictionary"}, csrf, nil)
	expectError(t, status, body, http.StatusBadRequest, "invalid_request")

	// Apply requires previewDigest; unknown batches are 404.
	status, body, _ = env.upload(admin, applyPath, validFields, "x.csv", smallCSV, csrf)
	expectError(t, status, body, http.StatusUnprocessableEntity, "validation_failed")
	_, _, digestErrors := errorDetails[dcFieldErrorsDetails](t, body)
	if !dcFieldsPresent(digestErrors, "previewDigest", "missing_required") {
		t.Fatalf("missing previewDigest detail absent: %s", body)
	}
	status, body = env.do(admin, http.MethodGet, "/api/v1/admin/data/imports/does-not-exist", nil, "", nil)
	expectError(t, status, body, http.StatusNotFound, "not_found")
	status, body = env.do(admin, http.MethodPost, "/api/v1/admin/data/imports/does-not-exist/rollback", nil, csrf, nil)
	expectError(t, status, body, http.StatusNotFound, "not_found")
	var batches int
	if err := env.db.Get(&batches, `SELECT COUNT(*) FROM reference_import_batches`); err != nil || batches != 0 {
		t.Fatalf("invalid requests must not create batches: count=%d err=%v", batches, err)
	}
}

func TestDataCenterRecordFiltersAndQueryEscaping(t *testing.T) {
	env := newTestEnv(t)
	admin, csrf := env.adminLogin()
	admin2, admin2Session := env.createDataAdmin(admin, csrf, "filter-approver@example.test", "DataAdminPassw0rd-2026!")
	source := env.createSourceOK(admin, csrf, sourceInput("synthetic-filters-01", "合成过滤来源", "dictionary", "authorized"))

	mingPayload := dcHanziPayload("明")
	mingPayload["notes"] = "合成检索词"
	ming := env.createRecordOK(admin, csrf, dcHanziBody("hanzi", "明", source.ID, mingPayload))
	di := env.createRecordOK(admin, csrf, dcHanziBody("hanzi", "地", source.ID, dcHanziPayload("地")))
	tian := env.createRecordOK(admin, csrf, dcHanziBody("hanzi", "天", source.ID, dcHanziPayload("天")))
	status, body := env.do(admin, http.MethodPost, "/api/v1/admin/data/records/"+ming.ID+"/submit", nil, csrf, nil)
	mustStatus(t, status, body, http.StatusOK)
	status, body = env.do(admin2, http.MethodPost, "/api/v1/admin/data/records/"+ming.ID+"/review", map[string]any{"decision": "approve", "note": "合成过滤测试通过"}, admin2Session.CSRFToken, nil)
	mustStatus(t, status, body, http.StatusOK)
	status, body = env.do(admin, http.MethodPost, "/api/v1/admin/data/records/"+di.ID+"/retire", nil, csrf, nil)
	mustStatus(t, status, body, http.StatusOK)

	list := func(query string) dcPage[datacenter.Record] {
		t.Helper()
		status, body := env.do(admin, http.MethodGet, "/api/v1/admin/data/records?"+query, nil, "", nil)
		mustStatus(t, status, body, http.StatusOK)
		return decode[dcPage[datacenter.Record]](t, body)
	}
	if page := list("dataset=hanzi"); page.Total != 3 || len(page.Items) != 3 {
		t.Fatalf("dataset filter total=%d want=3", page.Total)
	}
	if page := list(""); page.Total != 3 {
		t.Fatalf("no dataset filter should return all records: total=%d", page.Total)
	}
	if page := list("dataset=dictionary"); page.Total != 0 || len(page.Items) != 0 {
		t.Fatalf("dictionary must have no records: %+v", page)
	}
	if page := list("dataset=hanzi&query=" + url.QueryEscape("明")); page.Total != 1 || len(page.Items) != 1 || page.Items[0].Key != "明" {
		t.Fatalf("query by key failed: %+v", page)
	}
	if page := list("dataset=hanzi&query=" + url.QueryEscape("合成检索词")); page.Total != 1 || len(page.Items) != 1 || page.Items[0].ID != ming.ID {
		t.Fatalf("query by payload failed: %+v", page)
	}
	if page := list("dataset=hanzi&query=" + url.QueryEscape("%")); page.Total != 0 {
		t.Fatalf("LIKE wildcard %% must be escaped: total=%d", page.Total)
	}
	// `_` is escaped as a literal: high_frequency matches, highXfrequency does not.
	if page := list("dataset=hanzi&query=" + url.QueryEscape("high_frequency")); page.Total != 3 {
		t.Fatalf("literal underscore query should match all payloads: total=%d", page.Total)
	}
	if page := list("dataset=hanzi&query=" + url.QueryEscape("highXfrequency")); page.Total != 0 {
		t.Fatalf("LIKE wildcard _ must be escaped: total=%d", page.Total)
	}
	if page := list("dataset=hanzi&active=true"); page.Total != 2 {
		t.Fatalf("active=true total=%d want=2", page.Total)
	}
	if page := list("dataset=hanzi&active=false"); page.Total != 1 || page.Items[0].ID != di.ID {
		t.Fatalf("active=false total=%d want=1", page.Total)
	}
	if page := list("dataset=hanzi&reviewStatus=approved"); page.Total != 1 || page.Items[0].ID != ming.ID {
		t.Fatalf("approved filter wrong: %+v", page)
	}
	if page := list("dataset=hanzi&reviewStatus=draft"); page.Total != 2 {
		t.Fatalf("draft filter total=%d want=2 (retired draft + active draft)", page.Total)
	}
	if page := list("dataset=hanzi&reviewStatus=in_review"); page.Total != 0 {
		t.Fatalf("in_review filter total=%d want=0", page.Total)
	}
	if page := list("dataset=hanzi&reviewStatus=rejected"); page.Total != 0 {
		t.Fatalf("rejected filter total=%d want=0", page.Total)
	}
	if page := list("dataset=hanzi&active=true&reviewStatus=draft"); page.Total != 1 || page.Items[0].ID != tian.ID {
		t.Fatalf("combined active+review filter wrong: %+v", page)
	}
	if page := list("dataset=hanzi&limit=1&offset=0"); page.Total != 3 || len(page.Items) != 1 {
		t.Fatalf("pagination page 0 wrong: %+v", page)
	}
	if page := list("dataset=hanzi&limit=1&offset=2"); page.Total != 3 || len(page.Items) != 1 {
		t.Fatalf("pagination page 2 wrong: %+v", page)
	}
	if page := list("dataset=hanzi&limit=10&offset=3"); page.Total != 3 || len(page.Items) != 0 {
		t.Fatalf("pagination past end wrong: %+v", page)
	}

	// Invalid query parameters: 400 for syntax/pagination, 422 for enums, 404 for unknown dataset.
	status, body = env.do(admin, http.MethodGet, "/api/v1/admin/data/records?dataset=hanzi&active=maybe", nil, "", nil)
	expectError(t, status, body, http.StatusBadRequest, "invalid_request")
	status, body = env.do(admin, http.MethodGet, "/api/v1/admin/data/records?dataset=hanzi&limit=0", nil, "", nil)
	expectError(t, status, body, http.StatusBadRequest, "invalid_request")
	status, body = env.do(admin, http.MethodGet, "/api/v1/admin/data/records?dataset=hanzi&limit=101", nil, "", nil)
	expectError(t, status, body, http.StatusBadRequest, "invalid_request")
	status, body = env.do(admin, http.MethodGet, "/api/v1/admin/data/records?dataset=hanzi&offset=-1", nil, "", nil)
	expectError(t, status, body, http.StatusBadRequest, "invalid_request")
	status, body = env.do(admin, http.MethodGet, "/api/v1/admin/data/records?dataset=hanzi&reviewStatus=bogus", nil, "", nil)
	expectError(t, status, body, http.StatusUnprocessableEntity, "validation_failed")
	status, body = env.do(admin, http.MethodGet, "/api/v1/admin/data/records?dataset=does-not-exist", nil, "", nil)
	expectError(t, status, body, http.StatusNotFound, "not_found")
	status, body = env.do(admin, http.MethodGet, "/api/v1/admin/data/records?dataset=hanzi&query="+url.QueryEscape(strings.Repeat("长", 201)), nil, "", nil)
	expectError(t, status, body, http.StatusUnprocessableEntity, "validation_failed")
}
