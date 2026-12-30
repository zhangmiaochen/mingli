package datacenter

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/xuri/excelize/v2"

	"mingli.local/platform/internal/infrastructure/database"
)

// All fixtures in this file are synthetic. No real character, classic or
// frequency data is used; the hanzi samples below exist only to exercise
// validation and never enter a production dataset.

func newTestService(t *testing.T) (*Service, *sqlx.DB) {
	t.Helper()
	ctx := context.Background()
	db, err := database.Open(ctx, "sqlite", filepath.Join(t.TempDir(), "datacenter-test.db"))
	if err != nil {
		t.Fatalf("open test db: %v", err)
	}
	if err := database.Migrate(ctx, db, "sqlite"); err != nil {
		_ = db.Close()
		t.Fatalf("migrate test db: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return NewService(db, "sqlite"), db
}

func seedTestUser(t *testing.T, db *sqlx.DB, id, email string) {
	t.Helper()
	now := time.Now().UTC()
	if _, err := db.Exec(`INSERT INTO users (id, email, password_hash, display_name, status, created_at, updated_at) VALUES (?, ?, 'x', ?, 'active', ?, ?)`,
		id, email, "合成管理员", now, now); err != nil {
		t.Fatalf("seed test user: %v", err)
	}
}

func testActor(id, email string) Actor {
	return Actor{UserID: id, Email: email, RequestID: "test-request", IP: "127.0.0.1"}
}

func hasError(errs []FieldError, field, code string) bool {
	for _, item := range errs {
		if item.Field == field && item.Code == code {
			return true
		}
	}
	return false
}

func errorSummary(errs []FieldError) string {
	parts := make([]string, 0, len(errs))
	for _, item := range errs {
		parts = append(parts, item.Field+"/"+item.Code)
	}
	return strings.Join(parts, ",")
}

func expectErrorCode(t *testing.T, err error, wantStatus int, wantCode string) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected error %s, got nil", wantCode)
	}
	var dataErr *Error
	if !errors.As(err, &dataErr) {
		t.Fatalf("expected *Error, got %T: %v", err, err)
	}
	if dataErr.Status != wantStatus || dataErr.Code != wantCode {
		t.Fatalf("error status/code = %d/%s, want %d/%s (%s)", dataErr.Status, dataErr.Code, wantStatus, wantCode, dataErr.Message)
	}
}

func datasetFields(t *testing.T, service *Service, key string) []FieldSchema {
	t.Helper()
	dataset, err := service.GetDataset(context.Background(), key)
	if err != nil {
		t.Fatalf("get dataset %s: %v", key, err)
	}
	return dataset.Fields
}

func mustJSON(t *testing.T, value any) json.RawMessage {
	t.Helper()
	encoded, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("marshal fixture: %v", err)
	}
	return encoded
}

func makeCSV(t *testing.T, rows [][]string) []byte {
	t.Helper()
	var buffer bytes.Buffer
	writer := csv.NewWriter(&buffer)
	if err := writer.WriteAll(rows); err != nil {
		t.Fatalf("write CSV fixture: %v", err)
	}
	return buffer.Bytes()
}

func makeXLSX(t *testing.T, rows [][]string) []byte {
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

func auditActions(t *testing.T, db *sqlx.DB) map[string]int {
	t.Helper()
	var actions []string
	if err := db.Select(&actions, `SELECT action FROM audit_logs`); err != nil {
		t.Fatalf("read audit logs: %v", err)
	}
	out := map[string]int{}
	for _, action := range actions {
		out[action]++
	}
	return out
}

func TestSeededDatasetsAreEmptyAndVersioned(t *testing.T) {
	ctx := context.Background()
	service, _ := newTestService(t)
	datasets, err := service.ListDatasets(ctx)
	if err != nil {
		t.Fatalf("list datasets: %v", err)
	}
	wantOrder := []string{DatasetHanzi, DatasetDictionary, DatasetClassics, DatasetAstronomy, DatasetAstrology, DatasetCalendar, DatasetKnowledge}
	if len(datasets) != len(wantOrder) {
		t.Fatalf("datasets=%d want=%d", len(datasets), len(wantOrder))
	}
	for i, key := range wantOrder {
		if datasets[i].Key != key {
			t.Fatalf("dataset[%d]=%s want=%s", i, datasets[i].Key, key)
		}
		if datasets[i].RecordCount != 0 || datasets[i].ActiveRecordCount != 0 {
			t.Fatalf("dataset %s must be seeded empty: %+v", key, datasets[i])
		}
		if len(datasets[i].Fields) == 0 || datasets[i].SchemaVersion == "" {
			t.Fatalf("dataset %s missing schema: %+v", key, datasets[i])
		}
		for _, field := range datasets[i].Fields {
			if field.Key == "" || field.Label == "" || !validFieldTypes[field.Type] {
				t.Fatalf("dataset %s has invalid field %+v", key, field)
			}
			if field.Options == nil {
				t.Fatalf("dataset %s field %s options must be an array", key, field.Key)
			}
		}
	}

	hanzi, err := service.GetDataset(ctx, DatasetHanzi)
	if err != nil {
		t.Fatalf("get hanzi: %v", err)
	}
	fieldByKey := map[string]FieldSchema{}
	for _, field := range hanzi.Fields {
		fieldByKey[field.Key] = field
	}
	if !fieldByKey["char"].Required || !fieldByKey["strokeSystems"].Required || !fieldByKey["categories"].Required || !fieldByKey["wuxing"].Required {
		t.Fatalf("hanzi core fields must be required: %+v", hanzi.Fields)
	}
	categoryOptions := fieldByKey["categories"].Options
	if len(categoryOptions) != 7 {
		t.Fatalf("categories options=%d want=7", len(categoryOptions))
	}
	optionSet := map[string]bool{}
	for _, option := range categoryOptions {
		optionSet[option.Value] = true
	}
	for _, value := range []string{"high_frequency", "name_common", "general", "low_frequency", "rare", "variant", "compatibility_risk"} {
		if !optionSet[value] {
			t.Fatalf("categories option %s missing", value)
		}
	}
	if !strings.Contains(fieldByKey["wuxing"].Help, "字义") || !strings.Contains(fieldByKey["strokeSystems"].Help, "康熙") {
		t.Fatalf("hanzi help should document Chinese method names and stroke systems: %s", fieldByKey["wuxing"].Help)
	}
	if hanzi.SchemaVersion != "3" {
		t.Fatalf("hanzi schemaVersion=%q want 3", hanzi.SchemaVersion)
	}
	for _, token := range []string{"sourceVersion", "status", "updatedAt"} {
		if !strings.Contains(fieldByKey["strokeSystems"].Help, token) {
			t.Fatalf("strokeSystems help must document DATA-02 field %s: %s", token, fieldByKey["strokeSystems"].Help)
		}
	}
	if _, err := service.GetDataset(ctx, "does-not-exist"); err == nil {
		t.Fatalf("unknown dataset must fail")
	} else {
		expectErrorCode(t, err, 404, "not_found")
	}

	// No records or sources may be seeded.
	records, total, err := service.ListRecords(ctx, RecordFilter{Limit: 50})
	if err != nil || total != 0 || len(records) != 0 {
		t.Fatalf("seeded records must be empty: total=%d err=%v", total, err)
	}
	sources, err := service.ListSources(ctx)
	if err != nil || len(sources) != 0 {
		t.Fatalf("seeded sources must be empty: %v err=%v", sources, err)
	}
}

func syntheticHanziPayload() map[string]any {
	return map[string]any{
		"char": "明",
		"strokeSystems": []any{
			map[string]any{
				"system": "modern", "strokes": 8, "source": "合成现代规范", "radical": "日", "extraStrokes": 4,
				"sourceVersion": "合成现代规范 2024 版", "status": "verified", "updatedAt": "2026-12-30T08:00:00+08:00",
			},
			map[string]any{"system": "kangxi", "strokes": 8, "source": "合成康熙字典", "extraStrokes": 4},
			map[string]any{"system": "modern", "strokes": 8, "source": "合成第二现代来源"},
		},
		"kangxiRadical": "日",
		"normLevel":     "level1",
		"compatibilityRisk": []any{
			map[string]any{"channel": "mobile_input", "level": "low", "note": "合成测试", "source": "合成来源"},
		},
		"categories": []any{"high_frequency", "name_common"},
		"wuxing": []any{
			map[string]any{"method": "字义", "element": "火", "school": "合成流派甲", "source": "合成资料A", "status": "verified"},
			map[string]any{"method": "shape", "element": "木", "school": "合成流派乙", "note": "仅用于校验"},
		},
		"readings": []any{map[string]any{"pinyin": "ming2"}},
	}
}

func runHanzi(t *testing.T, fields []FieldSchema, key string, payload map[string]any) (map[string]any, []FieldError) {
	t.Helper()
	_, out, errs := normalizeRecordInput(DatasetHanzi, fields, key, mustJSON(t, payload))
	if out == nil {
		return nil, errs
	}
	var parsed map[string]any
	if err := json.Unmarshal(out, &parsed); err != nil {
		t.Fatalf("decode normalized payload: %v", err)
	}
	return parsed, errs
}

func TestHanziStrictValidationAndNormalization(t *testing.T) {
	service, _ := newTestService(t)
	fields := datasetFields(t, service, DatasetHanzi)

	parsed, errs := runHanzi(t, fields, "明", syntheticHanziPayload())
	if len(errs) != 0 {
		t.Fatalf("valid hanzi payload rejected: %s", errorSummary(errs))
	}
	wuxing, ok := parsed["wuxing"].([]any)
	if !ok || len(wuxing) != 2 {
		t.Fatalf("wuxing not normalized: %#v", parsed["wuxing"])
	}
	first, _ := wuxing[0].(map[string]any)
	if first["method"] != "meaning" || first["element"] != "火" || first["school"] != "合成流派甲" {
		t.Fatalf("Chinese method alias was not normalized to meaning: %#v", first)
	}
	strokes, ok := parsed["strokeSystems"].([]any)
	if !ok || len(strokes) != 3 {
		t.Fatalf("multi-source strokes must be preserved: %#v", parsed["strokeSystems"])
	}
	modern := strokes[0].(map[string]any)
	if modern["source"] != "合成现代规范" || modern["strokes"].(float64) != 8 ||
		modern["radical"] != "日" || modern["extraStrokes"].(float64) != 4 {
		t.Fatalf("stroke entry not normalized: %#v", modern)
	}
	if modern["sourceVersion"] != "合成现代规范 2024 版" || modern["status"] != "verified" || modern["updatedAt"] != "2026-12-30T00:00:00Z" {
		t.Fatalf("DATA-02 stroke source metadata not normalized: %#v", modern)
	}
	if parsed["kangxiRadical"] != "日" || parsed["normLevel"] != "level1" {
		t.Fatalf("DATA-01/02 coverage fields not normalized: %#v", parsed)
	}
	if risks, ok := parsed["compatibilityRisk"].([]any); !ok || len(risks) != 1 {
		t.Fatalf("compatibilityRisk not normalized: %#v", parsed["compatibilityRisk"])
	}
	if _, present := parsed["notes"]; present {
		t.Fatalf("absent optional fields must not be stored")
	}

	t.Run("multi-school same method is allowed", func(t *testing.T) {
		payload := syntheticHanziPayload()
		entries := payload["wuxing"].([]any)
		payload["wuxing"] = append(entries, map[string]any{"method": "meaning", "element": "火", "school": "合成流派丙", "source": "合成资料B"})
		if _, errs := runHanzi(t, fields, "明", payload); len(errs) != 0 {
			t.Fatalf("multiple schools for one method must coexist: %s", errorSummary(errs))
		}
	})

	t.Run("optional empty values are dropped", func(t *testing.T) {
		payload := syntheticHanziPayload()
		payload["notes"] = "   "
		parsed, errs := runHanzi(t, fields, "明", payload)
		if len(errs) != 0 {
			t.Fatalf("unexpected errors: %s", errorSummary(errs))
		}
		if _, present := parsed["notes"]; present {
			t.Fatalf("empty optional notes must be omitted")
		}
	})

	strokeEntry := func(payload map[string]any, index int) map[string]any {
		return payload["strokeSystems"].([]any)[index].(map[string]any)
	}
	wuxingEntry := func(payload map[string]any, index int) map[string]any {
		return payload["wuxing"].([]any)[index].(map[string]any)
	}
	cases := []struct {
		name      string
		key       string
		mutate    func(map[string]any)
		wantField string
		wantCode  string
	}{
		{"key must equal char", "月", nil, "key", "key_mismatch"},
		{"key must be one hanzi", "ming", nil, "key", "invalid_value"},
		{"char must be one hanzi", "明", func(p map[string]any) { p["char"] = "A" }, "char", "invalid_value"},
		{"char must not be two hanzi", "明明", func(p map[string]any) { p["char"] = "明明" }, "char", "invalid_value"},
		{"strokeSystems non-empty", "明", func(p map[string]any) { p["strokeSystems"] = []any{} }, "strokeSystems", "invalid_value"},
		{"strokeSystems required", "明", func(p map[string]any) { delete(p, "strokeSystems") }, "strokeSystems", "missing_required"},
		{"stroke system enum", "明", func(p map[string]any) { strokeEntry(p, 0)["system"] = "song" }, "strokeSystems[0].system", "invalid_enum"},
		{"stroke source required", "明", func(p map[string]any) { delete(strokeEntry(p, 0), "source") }, "strokeSystems[0].source", "missing_required"},
		{"stroke strokes positive", "明", func(p map[string]any) { strokeEntry(p, 0)["strokes"] = 0 }, "strokeSystems[0].strokes", "invalid_value"},
		{"stroke strokes integer", "明", func(p map[string]any) { strokeEntry(p, 0)["strokes"] = 1.5 }, "strokeSystems[0].strokes", "invalid_value"},
		{"stroke duplicate system and source", "明", func(p map[string]any) {
			p["strokeSystems"] = append(p["strokeSystems"].([]any), map[string]any{"system": "modern", "strokes": 9, "source": "合成现代规范"})
		}, "strokeSystems[3]", "invalid_value"},
		{"stroke radical type", "明", func(p map[string]any) { strokeEntry(p, 0)["radical"] = 1 }, "strokeSystems[0].radical", "invalid_type"},
		{"stroke extraStrokes range", "明", func(p map[string]any) { strokeEntry(p, 0)["extraStrokes"] = 101 }, "strokeSystems[0].extraStrokes", "invalid_value"},
		{"stroke extraStrokes integer", "明", func(p map[string]any) { strokeEntry(p, 0)["extraStrokes"] = 1.5 }, "strokeSystems[0].extraStrokes", "invalid_value"},
		{"stroke sourceVersion type", "明", func(p map[string]any) { strokeEntry(p, 0)["sourceVersion"] = 2024 }, "strokeSystems[0].sourceVersion", "invalid_type"},
		{"stroke sourceVersion length", "明", func(p map[string]any) { strokeEntry(p, 0)["sourceVersion"] = strings.Repeat("v", 81) }, "strokeSystems[0].sourceVersion", "invalid_value"},
		{"stroke status enum", "明", func(p map[string]any) { strokeEntry(p, 0)["status"] = "unchecked" }, "strokeSystems[0].status", "invalid_enum"},
		{"stroke status type", "明", func(p map[string]any) { strokeEntry(p, 0)["status"] = 1 }, "strokeSystems[0].status", "invalid_type"},
		{"stroke updatedAt invalid", "明", func(p map[string]any) { strokeEntry(p, 0)["updatedAt"] = "yesterday" }, "strokeSystems[0].updatedAt", "invalid_value"},
		{"stroke updatedAt type", "明", func(p map[string]any) { strokeEntry(p, 0)["updatedAt"] = 20261230 }, "strokeSystems[0].updatedAt", "invalid_type"},
		{"stroke unknown key", "明", func(p map[string]any) { strokeEntry(p, 0)["bogus"] = true }, "strokeSystems[0].bogus", "unknown_field"},
		{"normLevel options", "明", func(p map[string]any) { p["normLevel"] = "level9" }, "normLevel", "invalid_enum"},
		{"compatibilityRisk array", "明", func(p map[string]any) { p["compatibilityRisk"] = map[string]any{"channel": "mobile_input"} }, "compatibilityRisk", "invalid_type"},
		{"categories non-empty", "明", func(p map[string]any) { p["categories"] = []any{} }, "categories", "invalid_value"},
		{"categories seven only", "明", func(p map[string]any) { p["categories"] = []any{"high_frequency", "bogus"} }, "categories[1]", "invalid_enum"},
		{"categories no duplicates", "明", func(p map[string]any) { p["categories"] = []any{"general", "general"} }, "categories[1]", "invalid_value"},
		{"categories required", "明", func(p map[string]any) { delete(p, "categories") }, "categories", "missing_required"},
		{"wuxing required", "明", func(p map[string]any) { delete(p, "wuxing") }, "wuxing", "missing_required"},
		{"wuxing method enum", "明", func(p map[string]any) { wuxingEntry(p, 0)["method"] = "guess" }, "wuxing[0].method", "invalid_enum"},
		{"wuxing element five", "明", func(p map[string]any) { wuxingEntry(p, 0)["element"] = "日" }, "wuxing[0].element", "invalid_enum"},
		{"wuxing school required", "明", func(p map[string]any) { delete(wuxingEntry(p, 0), "school") }, "wuxing[0].school", "missing_required"},
		{"wuxing unique method school source", "明", func(p map[string]any) {
			p["wuxing"] = append(p["wuxing"].([]any), map[string]any{"method": "字义", "element": "火", "school": "合成流派甲", "source": "合成资料A"})
		}, "wuxing[2]", "invalid_value"},
		{"wuxing unknown key", "明", func(p map[string]any) { wuxingEntry(p, 0)["bogus"] = 1 }, "wuxing[0].bogus", "unknown_field"},
		{"unknown top-level field", "明", func(p map[string]any) { p["bogus"] = "x" }, "bogus", "unknown_field"},
		{"readings must be array", "明", func(p map[string]any) { p["readings"] = map[string]any{"pinyin": "x"} }, "readings", "invalid_type"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			payload := syntheticHanziPayload()
			if testCase.mutate != nil {
				testCase.mutate(payload)
			}
			_, errs := runHanzi(t, fields, testCase.key, payload)
			if !hasError(errs, testCase.wantField, testCase.wantCode) {
				t.Fatalf("expected %s/%s, got %s", testCase.wantField, testCase.wantCode, errorSummary(errs))
			}
		})
	}

	t.Run("payload must be an object", func(t *testing.T) {
		_, _, errs := normalizeRecordInput(DatasetHanzi, fields, "明", json.RawMessage(`["x"]`))
		if !hasError(errs, "payload", "invalid_type") {
			t.Fatalf("expected payload/invalid_type, got %s", errorSummary(errs))
		}
	})
}

func TestOtherDatasetsFollowSchemaRequiredAndTypes(t *testing.T) {
	service, _ := newTestService(t)
	ctx := context.Background()

	check := func(t *testing.T, datasetKey, key string, payload map[string]any, wantField, wantCode string) {
		t.Helper()
		fields := datasetFields(t, service, datasetKey)
		_, _, errs := normalizeRecordInput(datasetKey, fields, key, mustJSON(t, payload))
		if wantCode == "" {
			if len(errs) != 0 {
				t.Fatalf("valid %s payload rejected: %s", datasetKey, errorSummary(errs))
			}
			return
		}
		if !hasError(errs, wantField, wantCode) {
			t.Fatalf("expected %s/%s for %s, got %s", wantField, wantCode, datasetKey, errorSummary(errs))
		}
	}

	check(t, DatasetClassics, "synthetic-classic-1", map[string]any{"title": "合成篇目", "content": "合成原文", "collection": "shijing", "tags": []any{"合成"}}, "", "")
	check(t, DatasetClassics, "synthetic-classic-2", map[string]any{"title": "合成篇目"}, "content", "missing_required")
	check(t, DatasetClassics, "synthetic-classic-3", map[string]any{"title": "合成篇目", "content": "合成原文", "collection": "bogus"}, "collection", "invalid_enum")
	check(t, DatasetClassics, "synthetic-classic-4", map[string]any{"title": "合成篇目", "content": "合成原文", "tags": map[string]any{"a": 1}}, "tags", "invalid_type")
	check(t, DatasetClassics, "synthetic-classic-5", map[string]any{"title": "合成篇目", "content": "合成原文", "bogus": "x"}, "bogus", "unknown_field")

	check(t, DatasetDictionary, "synthetic-dict-1", map[string]any{"headword": "合成词头", "definition": "合成释义"}, "", "")
	check(t, DatasetDictionary, "synthetic-dict-2", map[string]any{"headword": "合成词头"}, "definition", "missing_required")
	check(t, DatasetDictionary, "synthetic-dict-3", map[string]any{"headword": "合成词头", "definition": "合成释义", "edition": 12}, "edition", "invalid_type")

	check(t, DatasetCalendar, "synthetic-calendar-1", map[string]any{"name": "合成历法", "definition": "合成定义", "parameters": map[string]any{"offset": 1}}, "", "")
	check(t, DatasetCalendar, "synthetic-calendar-2", map[string]any{"name": "合成历法", "definition": "合成定义", "parameters": []any{1}}, "parameters", "invalid_type")
	check(t, DatasetCalendar, "synthetic-calendar-3", map[string]any{"definition": "合成定义"}, "name", "missing_required")
	check(t, DatasetCalendar, "synthetic-calendar-4", map[string]any{"name": "合成历法", "definition": "合成定义", "category": "bogus"}, "category", "invalid_enum")

	check(t, DatasetAstronomy, "synthetic-astronomy-1", map[string]any{"name": "合成天体", "definition": "合成定义", "source": "合成来源文本"}, "", "")
	check(t, DatasetAstronomy, "synthetic-astronomy-2", map[string]any{"name": "合成天体"}, "definition", "missing_required")

	check(t, DatasetKnowledge, "synthetic-knowledge-1", map[string]any{"title": "合成知识", "content": "合成内容", "tags": []any{"合成"}}, "", "")
	check(t, DatasetKnowledge, "synthetic-knowledge-2", map[string]any{"title": "合成知识"}, "content", "missing_required")

	check(t, DatasetAstrology, "synthetic-astrology-1", map[string]any{"name": "合成占星条目", "definition": "合成定义"}, "", "")

	// Generic record key rules.
	fields := datasetFields(t, service, DatasetDictionary)
	_, _, errs := normalizeRecordInput(DatasetDictionary, fields, "  ", mustJSON(t, map[string]any{"headword": "合成", "definition": "合成"}))
	if !hasError(errs, "key", "missing_required") {
		t.Fatalf("empty key must be rejected: %s", errorSummary(errs))
	}
	_, _, errs = normalizeRecordInput(DatasetDictionary, fields, strings.Repeat("a", 129), mustJSON(t, map[string]any{"headword": "合成", "definition": "合成"}))
	if !hasError(errs, "key", "invalid_value") {
		t.Fatalf("overlong key must be rejected: %s", errorSummary(errs))
	}
	_, _, errs = normalizeRecordInput(DatasetDictionary, fields, "a\nb", mustJSON(t, map[string]any{"headword": "合成", "definition": "合成"}))
	if !hasError(errs, "key", "invalid_value") {
		t.Fatalf("control character key must be rejected: %s", errorSummary(errs))
	}
	_ = ctx
}

func TestKnowledgeRelatedEntriesValidation(t *testing.T) {
	service, _ := newTestService(t)
	fields := datasetFields(t, service, DatasetKnowledge)

	_, payload, errs := normalizeRecordInput(DatasetKnowledge, fields, "synthetic-knowledge-relations", mustJSON(t, map[string]any{
		"title":   "合成知识",
		"content": "合成内容",
		"relatedEntries": []any{
			map[string]any{"dataset": "hanzi", "key": " 明 ", "relation": " uses ", "note": " 合成关联 "},
			map[string]any{"dataset": "classics", "key": "synthetic-classic-1"},
		},
	}))
	if len(errs) != 0 {
		t.Fatalf("valid relatedEntries rejected: %s", errorSummary(errs))
	}
	var normalized map[string]any
	if err := json.Unmarshal(payload, &normalized); err != nil {
		t.Fatalf("decode normalized payload: %v", err)
	}
	entries, ok := normalized["relatedEntries"].([]any)
	if !ok || len(entries) != 2 {
		t.Fatalf("relatedEntries not normalized: %#v", normalized["relatedEntries"])
	}
	first, ok := entries[0].(map[string]any)
	if !ok || first["dataset"] != "hanzi" || first["key"] != "明" || first["relation"] != "uses" || first["note"] != "合成关联" {
		t.Fatalf("first relation not trimmed/canonical: %#v", entries[0])
	}
	second, ok := entries[1].(map[string]any)
	if !ok || second["dataset"] != "classics" || second["key"] != "synthetic-classic-1" {
		t.Fatalf("second relation not canonical: %#v", entries[1])
	}
	if _, present := second["relation"]; present {
		t.Fatalf("empty relation must be omitted: %#v", second)
	}
	if _, present := second["note"]; present {
		t.Fatalf("empty note must be omitted: %#v", second)
	}

	base := func(related any) map[string]any {
		return map[string]any{"title": "合成知识", "content": "合成内容", "relatedEntries": related}
	}
	cases := []struct {
		name  string
		value any
		field string
		code  string
	}{
		{"container must be an array", map[string]any{"dataset": "hanzi"}, "relatedEntries", "invalid_type"},
		{"item must be an object", []any{"hanzi"}, "relatedEntries[0]", "invalid_type"},
		{"missing dataset", []any{map[string]any{"key": "明"}}, "relatedEntries[0].dataset", "missing_required"},
		{"non-string dataset", []any{map[string]any{"dataset": 7, "key": "明"}}, "relatedEntries[0].dataset", "invalid_type"},
		{"unknown dataset", []any{map[string]any{"dataset": "bogus", "key": "明"}}, "relatedEntries[0].dataset", "invalid_enum"},
		{"missing key", []any{map[string]any{"dataset": "hanzi"}}, "relatedEntries[0].key", "missing_required"},
		{"non-string key", []any{map[string]any{"dataset": "hanzi", "key": 7}}, "relatedEntries[0].key", "invalid_type"},
		{"empty key", []any{map[string]any{"dataset": "hanzi", "key": "  "}}, "relatedEntries[0].key", "missing_required"},
		{"invalid hanzi target", []any{map[string]any{"dataset": "hanzi", "key": "ab"}}, "relatedEntries[0].key", "invalid_value"},
		{"unknown item field", []any{map[string]any{"dataset": "hanzi", "key": "明", "bogus": true}}, "relatedEntries[0].bogus", "unknown_field"},
		{"relation type", []any{map[string]any{"dataset": "hanzi", "key": "明", "relation": 7}}, "relatedEntries[0].relation", "invalid_type"},
		{"relation length", []any{map[string]any{"dataset": "hanzi", "key": "明", "relation": strings.Repeat("a", 65)}}, "relatedEntries[0].relation", "invalid_value"},
		{"note length", []any{map[string]any{"dataset": "hanzi", "key": "明", "note": strings.Repeat("a", 501)}}, "relatedEntries[0].note", "invalid_value"},
		{"duplicate relation", []any{
			map[string]any{"dataset": "hanzi", "key": "明", "relation": "uses"},
			map[string]any{"dataset": "hanzi", "key": "明", "relation": "uses"},
		}, "relatedEntries[1]", "invalid_value"},
		{"self reference", []any{map[string]any{"dataset": "knowledge", "key": "synthetic-knowledge-relations"}}, "relatedEntries[0].key", "invalid_value"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, _, errs := normalizeRecordInput(DatasetKnowledge, fields, "synthetic-knowledge-relations", mustJSON(t, base(tc.value)))
			if !hasError(errs, tc.field, tc.code) {
				t.Fatalf("expected %s/%s, got %s", tc.field, tc.code, errorSummary(errs))
			}
		})
	}
}

func TestResolveMappingAutoExplicitAndErrors(t *testing.T) {
	service, _ := newTestService(t)
	hanziFields := datasetFields(t, service, DatasetHanzi)

	auto, err := resolveMapping([]string{"key", "sourceId", "汉字", "笔画体系（多来源）", "不存在的列"}, hanziFields, nil, true)
	if err != nil {
		t.Fatalf("auto mapping with labels: %v", err)
	}
	if auto["key"] != "key" || auto["sourceId"] != "sourceId" || auto["汉字"] != "char" || auto["笔画体系（多来源）"] != "strokeSystems" {
		t.Fatalf("unexpected auto mapping: %#v", auto)
	}
	if _, mapped := auto["不存在的列"]; mapped {
		t.Fatalf("unknown columns must stay unmapped: %#v", auto)
	}

	// A `来源` column is the payload field `source`, never the record sourceId.
	astronomyFields := datasetFields(t, service, DatasetAstronomy)
	mapped, err := resolveMapping([]string{"key", "名称", "来源", "定义"}, astronomyFields, nil, true)
	if err != nil {
		t.Fatalf("auto mapping astronomy: %v", err)
	}
	if mapped["来源"] != "source" || mapped["名称"] != "name" || mapped["定义"] != "definition" {
		t.Fatalf("label mapping mismatch: %#v", mapped)
	}

	// Duplicate automatic targets are an ambiguity the caller must resolve.
	_, err = resolveMapping([]string{"key", "汉字", "char"}, hanziFields, nil, true)
	expectErrorCode(t, err, 422, "invalid_mapping")

	// An explicit mapping is authoritative; unlisted source columns are ignored.
	explicit, err := resolveMapping([]string{"key", "来源列", "汉字"}, hanziFields, map[string]string{
		"key": "key", "来源列": "sourceId", "汉字": "char",
	}, true)
	if err != nil {
		t.Fatalf("explicit mapping: %v", err)
	}
	if len(explicit) != 3 || explicit["来源列"] != "sourceId" || explicit["汉字"] != "char" {
		t.Fatalf("unexpected explicit mapping: %#v", explicit)
	}

	_, err = resolveMapping([]string{"key"}, hanziFields, map[string]string{"missing": "key"}, true)
	expectErrorCode(t, err, 422, "invalid_mapping")
	_, err = resolveMapping([]string{"key"}, hanziFields, map[string]string{"key": "bogus"}, true)
	expectErrorCode(t, err, 422, "invalid_mapping")
	_, err = resolveMapping([]string{"key", "char"}, hanziFields, map[string]string{"key": "key", "char": "key"}, true)
	expectErrorCode(t, err, 422, "invalid_mapping")
	_, err = resolveMapping([]string{"char"}, hanziFields, map[string]string{"char": "char"}, true)
	expectErrorCode(t, err, 422, "invalid_mapping")
	if _, err := resolveMapping([]string{"char"}, hanziFields, map[string]string{"char": "char"}, false); err != nil {
		t.Fatalf("key mapping is only required when rows exist: %v", err)
	}
}

func TestParseImportTables(t *testing.T) {
	t.Run("CSV BOM, blank lines and rows", func(t *testing.T) {
		data := []byte("\ufeffkey,sourceId,headword,definition\r\nsyn-1,,合成词头,合成释义\r\n\r\nsyn-2,src-2,合成词头二,合成释义二\r\n")
		table, err := parseImportTable(FormatCSV, data)
		if err != nil {
			t.Fatalf("parse csv: %v", err)
		}
		if len(table.Columns) != 4 || table.Columns[0] != "key" {
			t.Fatalf("unexpected columns: %#v", table.Columns)
		}
		if len(table.Rows) != 2 || table.Rows[0]["key"] != "syn-1" || table.Rows[1]["sourceId"] != "src-2" {
			t.Fatalf("unexpected rows: %#v", table.Rows)
		}
	})

	t.Run("CSV structural errors", func(t *testing.T) {
		if _, err := parseImportTable(FormatCSV, []byte("")); err == nil {
			t.Fatalf("empty CSV must fail")
		} else {
			expectErrorCode(t, err, 422, "invalid_file")
		}
		if _, err := parseImportTable(FormatCSV, []byte("key,key\n1,2\n")); err == nil {
			t.Fatalf("duplicate header must fail")
		} else {
			expectErrorCode(t, err, 422, "invalid_file")
		}
		if _, err := parseImportTable(FormatCSV, []byte("key,,\n1,2,3\n")); err == nil {
			t.Fatalf("empty header column must fail")
		} else {
			expectErrorCode(t, err, 422, "invalid_file")
		}
		if _, err := parseImportTable(FormatCSV, []byte("key\n1,extra\n")); err == nil {
			t.Fatalf("extra cells must fail")
		} else {
			expectErrorCode(t, err, 422, "invalid_file")
		}
	})

	t.Run("CSV row limit", func(t *testing.T) {
		var builder strings.Builder
		builder.WriteString("key\n")
		for i := 0; i < MaxImportRows+1; i++ {
			builder.WriteString("k\n")
		}
		_, err := parseImportTable(FormatCSV, []byte(builder.String()))
		expectErrorCode(t, err, 422, "too_many_rows")
	})

	t.Run("JSON table and _meta", func(t *testing.T) {
		data := []byte(`[{"key":"syn-1","headword":"合成","definition":"合成释义","_meta":{"version":3}},{"key":"syn-2","headword":"合成二","definition":"合成释义二","_meta":{"version":1}}]`)
		table, err := parseImportTable(FormatJSON, data)
		if err != nil {
			t.Fatalf("parse json: %v", err)
		}
		if len(table.Columns) != 3 || table.Columns[0] != "definition" || table.Columns[1] != "headword" || table.Columns[2] != "key" {
			t.Fatalf("_meta must be excluded and columns sorted deterministically: %#v", table.Columns)
		}
		if len(table.Rows) != 2 || table.Rows[1]["headword"] != "合成二" {
			t.Fatalf("unexpected json rows: %#v", table.Rows)
		}
		if _, err := parseImportTable(FormatJSON, []byte(`{"key":"x"}`)); err == nil {
			t.Fatalf("object top-level must fail")
		} else {
			expectErrorCode(t, err, 422, "invalid_file")
		}
		if _, err := parseImportTable(FormatJSON, []byte(`[{"key":"x"}, "bad"]`)); err == nil {
			t.Fatalf("non-object row must fail")
		} else {
			expectErrorCode(t, err, 422, "invalid_file")
		}
		if _, err := parseImportTable(FormatJSON, []byte(`not json`)); err == nil {
			t.Fatalf("invalid JSON must fail")
		} else {
			expectErrorCode(t, err, 422, "invalid_file")
		}
		empty, err := parseImportTable(FormatJSON, []byte(`[]`))
		if err != nil || len(empty.Rows) != 0 || len(empty.Columns) != 0 {
			t.Fatalf("empty JSON array should be a valid empty table: %#v err=%v", empty, err)
		}
	})

	t.Run("XLSX table", func(t *testing.T) {
		data := makeXLSX(t, [][]string{
			{"key", "sourceId", "headword", "definition"},
			{"syn-1", "src-1", "合成词头", "合成释义"},
			{},
			{"syn-2", "", "合成词头二", "合成释义二"},
		})
		table, err := parseImportTable(FormatXLSX, data)
		if err != nil {
			t.Fatalf("parse xlsx: %v", err)
		}
		if len(table.Columns) != 4 || len(table.Rows) != 2 {
			t.Fatalf("unexpected xlsx table: columns=%#v rows=%d", table.Columns, len(table.Rows))
		}
		if table.Rows[0]["headword"] != "合成词头" || table.Rows[1]["key"] != "syn-2" {
			t.Fatalf("unexpected xlsx rows: %#v", table.Rows)
		}
		if _, err := parseImportTable(FormatXLSX, []byte("not an xlsx")); err == nil {
			t.Fatalf("corrupt xlsx must fail")
		} else {
			expectErrorCode(t, err, 422, "invalid_file")
		}
	})

	t.Run("unsupported format", func(t *testing.T) {
		_, err := parseImportTable("yaml", []byte("a: b"))
		expectErrorCode(t, err, 422, "validation_failed")
	})
}

const dictionaryCSVHeader = "key,sourceId,headword,definition,notes\n"

func TestAuthorizedSourceRequiresLicenceEvidence(t *testing.T) {
	base := sourceValidation{Code: "synthetic-evidence", Name: "合成授权证据来源", Kind: SourceKindDictionary}
	cases := []struct {
		name       string
		mutate     func(*sourceValidation)
		wantFields []string
		wantOK     bool
	}{
		{
			name:   "pending source needs no licence yet",
			mutate: func(s *sourceValidation) { s.AuthorizationStatus = AuthorizationPending },
			wantOK: true,
		},
		{
			name: "authorized source requires licence name and basis",
			mutate: func(s *sourceValidation) {
				s.AuthorizationStatus = AuthorizationAuthorized
			},
			wantFields: []string{"licenseName", "licenseUrl"},
		},
		{
			name: "authorized source with licence name still needs basis",
			mutate: func(s *sourceValidation) {
				s.AuthorizationStatus = AuthorizationAuthorized
				s.LicenseName = "CC BY 4.0"
			},
			wantFields: []string{"licenseUrl"},
		},
		{
			name: "authorized source with licence name and URL is accepted",
			mutate: func(s *sourceValidation) {
				s.AuthorizationStatus = AuthorizationAuthorized
				s.LicenseName = "CC BY 4.0"
				s.LicenseURL = "https://example.test/license"
			},
			wantOK: true,
		},
		{
			name: "written authorization basis in notes is accepted when no URL exists",
			mutate: func(s *sourceValidation) {
				s.AuthorizationStatus = AuthorizationAuthorized
				s.LicenseName = "公有领域（合成）"
				s.Notes = "授权依据：合成书面许可编号 SYN-001，留存于合同档案"
			},
			wantOK: true,
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			input := base
			testCase.mutate(&input)
			validated, errs := validateSource(input)
			if testCase.wantOK {
				if len(errs) != 0 {
					t.Fatalf("unexpected validation errors: %s", errorSummary(errs))
				}
				if validated.AuthorizationStatus != input.AuthorizationStatus {
					t.Fatalf("authorization status changed unexpectedly: %+v", validated)
				}
				return
			}
			for _, field := range testCase.wantFields {
				if !hasError(errs, field, "missing_required") {
					t.Fatalf("expected %s/missing_required, got %s", field, errorSummary(errs))
				}
			}
		})
	}
}

func TestUpdateSourceToAuthorizedRequiresEvidence(t *testing.T) {
	ctx := context.Background()
	service, db := newTestService(t)
	seedTestUser(t, db, "admin-1", "admin1@example.test")
	actor := testActor("admin-1", "admin1@example.test")
	source, err := service.CreateSource(ctx, actor, SourceInput{
		Code: "synthetic-pending-proof", Name: "待补授权依据来源", Kind: SourceKindDictionary,
		AuthorizationStatus: AuthorizationPending,
	})
	if err != nil {
		t.Fatalf("create pending source: %v", err)
	}
	authorized := AuthorizationAuthorized
	if _, err := service.UpdateSource(ctx, actor, source.ID, SourcePatch{AuthorizationStatus: &authorized}); err == nil {
		t.Fatalf("authorizing without licence evidence must fail")
	} else {
		expectErrorCode(t, err, 422, "validation_failed")
	}
	licenceName := "合成书面许可"
	basis := "授权依据：合成合同 SYN-002，另见许可扫描件档案"
	updated, err := service.UpdateSource(ctx, actor, source.ID, SourcePatch{
		AuthorizationStatus: &authorized, LicenseName: &licenceName, Notes: &basis,
	})
	if err != nil {
		t.Fatalf("authorize with evidence: %v", err)
	}
	if updated.AuthorizationStatus != AuthorizationAuthorized || updated.LicenseName != licenceName || updated.Notes != basis {
		t.Fatalf("authorized source evidence not persisted: %+v", updated)
	}
}

func TestImportPreviewApplyAndRollbackServiceFlow(t *testing.T) {
	ctx := context.Background()
	service, db := newTestService(t)
	seedTestUser(t, db, "admin-1", "admin1@example.test")
	actor := testActor("admin-1", "admin1@example.test")
	source, err := service.CreateSource(ctx, actor, SourceInput{
		Code: "synthetic-dict-01", Name: "合成字典来源", Kind: SourceKindDictionary,
		Publisher: "合成出版社", LicenseName: "合成许可", LicenseURL: "https://example.test/license",
		AuthorizationStatus: AuthorizationAuthorized, SourceVersion: "2026.1", Notes: "仅用于测试的合成来源",
	})
	if err != nil {
		t.Fatalf("create source: %v", err)
	}
	if source.ID == "" || source.AuthorizationStatus != AuthorizationAuthorized || source.RecordCount != 0 {
		t.Fatalf("unexpected created source: %+v", source)
	}

	data := []byte(dictionaryCSVHeader +
		"syn-d1," + source.ID + ",合成词头甲,合成释义甲,合成备注\n" +
		"syn-d2,,合成词头乙,合成释义乙,\n")
	input := ImportInput{FileName: "synthetic-dictionary.csv", Data: data, DatasetID: DatasetDictionary, Format: FormatCSV, SourceID: source.ID}

	preview, err := service.PreviewImport(ctx, input)
	if err != nil {
		t.Fatalf("preview import: %v", err)
	}
	if preview.TotalRows != 2 || preview.ValidRows != 2 || preview.ErrorRows != 0 || len(preview.Errors) != 0 {
		t.Fatalf("unexpected preview counts: %+v", preview)
	}
	if preview.Impact.Create != 2 || preview.Impact.Update != 0 || preview.Impact.SkippedRows != 0 {
		t.Fatalf("unexpected preview impact: %+v", preview.Impact)
	}
	if len(preview.PreviewDigest) != 64 || !preview.CanApply || len(preview.Rows) != 2 {
		t.Fatalf("unexpected preview metadata: %+v", preview)
	}
	if preview.Rows[0].Action != "create" || preview.Rows[0].SourceID != source.ID || preview.Rows[0].Key != "syn-d1" {
		t.Fatalf("unexpected preview row: %+v", preview.Rows[0])
	}
	if preview.Mapping["sourceId"] != "sourceId" || preview.Mapping["headword"] != "headword" {
		t.Fatalf("unexpected mapping: %#v", preview.Mapping)
	}
	var count int
	if err := db.Get(&count, `SELECT COUNT(*) FROM reference_records`); err != nil || count != 0 {
		t.Fatalf("preview must not write records: count=%d err=%v", count, err)
	}
	if err := db.Get(&count, `SELECT COUNT(*) FROM reference_import_batches`); err != nil || count != 0 {
		t.Fatalf("preview must not write batches: count=%d err=%v", count, err)
	}

	again, err := service.PreviewImport(ctx, input)
	if err != nil || again.PreviewDigest != preview.PreviewDigest {
		t.Fatalf("preview digest must be stable: err=%v", err)
	}
	changedSkip := input
	changedSkip.SkipInvalidRows = true
	skipPreview, err := service.PreviewImport(ctx, changedSkip)
	if err != nil || skipPreview.PreviewDigest == preview.PreviewDigest {
		t.Fatalf("digest must bind skipInvalidRows: err=%v", err)
	}

	// Missing digest and stale digest must not write anything.
	if _, err := service.ApplyImport(ctx, actor, input); err == nil {
		t.Fatalf("apply without previewDigest must fail")
	} else {
		expectErrorCode(t, err, 422, "validation_failed")
	}
	stale := input
	stale.PreviewDigest = strings.Repeat("0", 64)
	if _, err := service.ApplyImport(ctx, actor, stale); err == nil {
		t.Fatalf("apply with wrong digest must fail")
	} else {
		expectErrorCode(t, err, 409, "preview_digest_mismatch")
	}
	if err := db.Get(&count, `SELECT COUNT(*) FROM reference_import_batches`); err != nil || count != 0 {
		t.Fatalf("failed apply must not write batches: count=%d err=%v", count, err)
	}

	applyInput := input
	applyInput.PreviewDigest = preview.PreviewDigest
	batch, err := service.ApplyImport(ctx, actor, applyInput)
	if err != nil {
		t.Fatalf("apply import: %v", err)
	}
	if batch.Status != BatchStatusApplied || batch.AppliedRows != 2 || batch.SkippedRows != 0 || batch.ErrorRows != 0 {
		t.Fatalf("unexpected batch summary: %+v", batch)
	}
	if len(batch.Rows) != 2 || batch.Rows[0].Status != RowStatusApplied || batch.Rows[0].Action != "created" || batch.Rows[0].AfterVersion != 1 {
		t.Fatalf("unexpected batch rows: %+v", batch.Rows)
	}
	if batch.Rollback != nil {
		t.Fatalf("applied batch must not report rollback summary before rollback")
	}
	if batch.DatasetID != DatasetDictionary || batch.FileSHA256 == "" || batch.PreviewDigest != preview.PreviewDigest || batch.SourceID != source.ID {
		t.Fatalf("unexpected batch metadata: %+v", batch)
	}

	records, total, err := service.ListRecords(ctx, RecordFilter{Dataset: DatasetDictionary, Limit: 50})
	if err != nil || total != 2 {
		t.Fatalf("records after apply: total=%d err=%v", total, err)
	}
	byKey := map[string]Record{}
	for _, record := range records {
		byKey[record.Key] = record
	}
	record := byKey["syn-d1"]
	if record.Version != 1 || record.ReviewStatus != ReviewDraft || !record.Active || record.SourceID != source.ID {
		t.Fatalf("unexpected imported record: %+v", record)
	}
	if !strings.Contains(string(record.Payload), "合成词头甲") || !strings.Contains(string(record.Payload), "合成备注") {
		t.Fatalf("imported payload missing fields: %s", record.Payload)
	}
	history, err := service.ListVersions(ctx, record.ID)
	if err != nil || len(history) != 1 || history[0].Action != ActionImported || history[0].BatchID != batch.ID {
		t.Fatalf("unexpected imported history: %+v err=%v", history, err)
	}

	actions := auditActions(t, db)
	for _, action := range []string{"source.created", "data.record.created", "data.import.applied"} {
		if actions[action] == 0 {
			t.Fatalf("audit action %s missing: %v", action, actions)
		}
	}

	rolledBack, err := service.RollbackImport(ctx, actor, batch.ID)
	if err != nil {
		t.Fatalf("rollback: %v", err)
	}
	if rolledBack.Status != BatchStatusRolledBack || rolledBack.Rollback == nil {
		t.Fatalf("unexpected rollback batch: %+v", rolledBack)
	}
	if len(rolledBack.Rollback.Retired) != 2 || len(rolledBack.Rollback.Restored) != 0 || len(rolledBack.Rollback.Skipped) != 0 {
		t.Fatalf("unexpected rollback summary: %+v", rolledBack.Rollback)
	}
	for _, row := range rolledBack.Rows {
		if row.RollbackStatus != RollbackStatusRetired || row.RollbackVersion != 2 {
			t.Fatalf("unexpected rollback row: %+v", row)
		}
	}
	afterRollback, err := service.GetRecord(ctx, record.ID)
	if err != nil {
		t.Fatalf("get rolled-back record: %v", err)
	}
	if afterRollback.Active || afterRollback.Version != 2 || afterRollback.ReviewStatus != ReviewDraft || afterRollback.RetiredBy != actor.UserID {
		t.Fatalf("rollback of a created record must retire it with a new version: %+v", afterRollback)
	}
	history, err = service.ListVersions(ctx, record.ID)
	if err != nil || len(history) != 2 || history[0].Action != ActionRolledBack || history[1].Action != ActionImported {
		t.Fatalf("rollback must append and keep history: %+v err=%v", history, err)
	}
	if history[0].Active || !history[1].Active {
		t.Fatalf("version snapshots must reflect active flags: %+v", history)
	}
	actions = auditActions(t, db)
	if actions["data.import.rolled_back"] == 0 || actions["data.record.retired"] == 0 {
		t.Fatalf("rollback audit missing: %v", actions)
	}

	if _, err := service.RollbackImport(ctx, actor, batch.ID); err == nil {
		t.Fatalf("repeated rollback must fail")
	} else {
		expectErrorCode(t, err, 409, "import_already_rolled_back")
	}
	afterRepeat, err := service.GetRecord(ctx, record.ID)
	if err != nil || afterRepeat.Version != 2 || afterRepeat.Active {
		t.Fatalf("repeated rollback must not change the record: %+v err=%v", afterRepeat, err)
	}

	batches, batchTotal, err := service.ListImportBatches(ctx, 20, 0)
	if err != nil || batchTotal != 1 || len(batches) != 1 || batches[0].Status != BatchStatusRolledBack || len(batches[0].Rows) != 0 {
		t.Fatalf("unexpected batch list: %+v total=%d err=%v", batches, batchTotal, err)
	}
}

func TestImportErrorsAndSkipInvalidRowsServiceFlow(t *testing.T) {
	ctx := context.Background()
	service, db := newTestService(t)
	seedTestUser(t, db, "admin-1", "admin1@example.test")
	actor := testActor("admin-1", "admin1@example.test")
	source, err := service.CreateSource(ctx, actor, SourceInput{
		Code: "synthetic-hanzi-01", Name: "合成汉字来源", Kind: SourceKindDictionary, AuthorizationStatus: AuthorizationAuthorized,
		LicenseName: "合成许可", LicenseURL: "https://example.test/license",
	})
	if err != nil {
		t.Fatalf("create source: %v", err)
	}

	strokesModern := `[{"system":"modern","strokes":8,"source":"合成现代规范"},{"system":"kangxi","strokes":8,"source":"合成康熙字典"}]`
	wuxingOK := `[{"method":"meaning","element":"火","school":"合成流派甲"}]`
	rows := [][]string{
		{"key", "sourceId", "char", "strokeSystems", "categories", "wuxing"},
		{"明", source.ID, "明", strokesModern, `["high_frequency"]`, wuxingOK},
		{"月", source.ID, "月", strokesModern, `["bogus"]`, wuxingOK},
		{"星", source.ID, "星", `not-json`, `["general"]`, wuxingOK},
		{"明", source.ID, "明", strokesModern, `["rare"]`, wuxingOK},
		{"日", source.ID, "日", strokesModern, `["general"]`, ``},
		{"天", "missing-source-id", "天", strokesModern, `["general"]`, wuxingOK},
		{"地", source.ID, "地", strokesModern, `["general"]`, wuxingOK},
		{"人", source.ID, "月", strokesModern, `["general"]`, wuxingOK},
	}
	input := ImportInput{
		FileName: "synthetic-hanzi.csv", Data: makeCSV(t, rows),
		DatasetID: DatasetHanzi, Format: FormatCSV, SourceID: source.ID,
	}
	preview, err := service.PreviewImport(ctx, input)
	if err != nil {
		t.Fatalf("preview: %v", err)
	}
	if preview.TotalRows != 8 || preview.ValidRows != 2 || preview.ErrorRows != 6 || len(preview.Errors) != 6 {
		t.Fatalf("unexpected error preview: total=%d valid=%d errorRows=%d errors=%d", preview.TotalRows, preview.ValidRows, preview.ErrorRows, len(preview.Errors))
	}
	if preview.CanApply || preview.Impact.Create != 2 || preview.Impact.SkippedRows != 6 {
		t.Fatalf("unexpected preview impact/canApply: %+v canApply=%v", preview.Impact, preview.CanApply)
	}
	wantCodes := map[int]string{2: "invalid_enum", 3: "invalid_json", 4: "duplicate_key", 5: "missing_required", 6: "source_not_found", 8: "key_mismatch"}
	for _, item := range preview.Errors {
		if want, ok := wantCodes[item.Row]; !ok || item.Code != want {
			t.Fatalf("unexpected row error: %+v", item)
		}
		if item.Message == "" {
			t.Fatalf("row error message must not be empty: %+v", item)
		}
		delete(wantCodes, item.Row)
	}
	if len(wantCodes) != 0 {
		t.Fatalf("missing expected row errors: %v", wantCodes)
	}
	if len(preview.Rows) != 2 || preview.Rows[0].Key != "明" || preview.Rows[1].Key != "地" {
		t.Fatalf("unexpected valid preview rows: %+v", preview.Rows)
	}

	// Default: errors block the whole import with 422 import_has_errors.
	blocked := input
	blocked.PreviewDigest = preview.PreviewDigest
	if _, err := service.ApplyImport(ctx, actor, blocked); err == nil {
		t.Fatalf("apply with errors and skipInvalidRows=false must fail")
	} else {
		expectErrorCode(t, err, 422, "import_has_errors")
		var dataErr *Error
		if !errors.As(err, &dataErr) {
			t.Fatalf("expected *Error, got %T", err)
		}
		details, ok := dataErr.Details.(map[string]any)
		if !ok || details["errorRows"] != 6 || details["validRows"] != 2 {
			t.Fatalf("import_has_errors details must carry counts and errors: %#v", dataErr.Details)
		}
		if errs, ok := details["errors"].([]FieldError); !ok || len(errs) != 6 {
			t.Fatalf("import_has_errors details must carry all row errors: %#v", dataErr.Details)
		}
	}
	var count int
	if err := db.Get(&count, `SELECT COUNT(*) FROM reference_records`); err != nil || count != 0 {
		t.Fatalf("blocked apply must not write records: count=%d err=%v", count, err)
	}
	if err := db.Get(&count, `SELECT COUNT(*) FROM reference_import_batches`); err != nil || count != 0 {
		t.Fatalf("blocked apply must not write batches: count=%d err=%v", count, err)
	}

	// skipInvalidRows=true needs its own preview/digest and imports valid rows only.
	skipInput := input
	skipInput.SkipInvalidRows = true
	skipPreview, err := service.PreviewImport(ctx, skipInput)
	if err != nil {
		t.Fatalf("skip preview: %v", err)
	}
	if !skipPreview.CanApply || skipPreview.PreviewDigest == preview.PreviewDigest {
		t.Fatalf("skip preview must be applicable with its own digest")
	}
	skipInput.PreviewDigest = skipPreview.PreviewDigest
	batch, err := service.ApplyImport(ctx, actor, skipInput)
	if err != nil {
		t.Fatalf("skip apply: %v", err)
	}
	if batch.TotalRows != 8 || batch.ValidRows != 2 || batch.ErrorRows != 6 || batch.AppliedRows != 2 || batch.SkippedRows != 6 {
		t.Fatalf("unexpected batch counts: %+v", batch)
	}
	if len(batch.Rows) != 8 {
		t.Fatalf("batch detail must record every source row, got %d", len(batch.Rows))
	}
	skipped := 0
	for _, row := range batch.Rows {
		switch row.Status {
		case RowStatusSkipped:
			skipped++
			if len(row.Errors) == 0 || row.Action != "" || row.AfterVersion != 0 || row.RecordID != "" {
				t.Fatalf("skipped row must carry errors and no record: %+v", row)
			}
		case RowStatusApplied:
			if len(row.Errors) != 0 || row.Action != "created" || row.AfterVersion != 1 || row.RecordID == "" {
				t.Fatalf("applied row malformed: %+v", row)
			}
		default:
			t.Fatalf("unexpected row status: %+v", row)
		}
	}
	if skipped != 6 {
		t.Fatalf("skipped rows=%d want=6", skipped)
	}
	records, total, err := service.ListRecords(ctx, RecordFilter{Dataset: DatasetHanzi, Limit: 50})
	if err != nil || total != 2 || len(records) != 2 {
		t.Fatalf("only valid rows may be imported: total=%d err=%v", total, err)
	}
	for _, record := range records {
		if record.ReviewStatus != ReviewDraft || !record.Active || record.Version != 1 {
			t.Fatalf("imported record should be an active draft v1: %+v", record)
		}
	}

	// Rollback retires batch-created records but leaves skipped rows alone.
	rolledBack, err := service.RollbackImport(ctx, actor, batch.ID)
	if err != nil {
		t.Fatalf("rollback: %v", err)
	}
	if rolledBack.Rollback == nil || len(rolledBack.Rollback.Retired) != 2 || len(rolledBack.Rollback.Skipped) != 0 {
		t.Fatalf("unexpected rollback summary: %+v", rolledBack.Rollback)
	}
	for _, row := range rolledBack.Rows {
		if row.Status == RowStatusSkipped && row.RollbackStatus != "" {
			t.Fatalf("skipped rows must not be touched by rollback: %+v", row)
		}
	}
}

func TestRollbackConflictDoesNotOverwriteLaterChanges(t *testing.T) {
	ctx := context.Background()
	service, db := newTestService(t)
	seedTestUser(t, db, "admin-1", "admin1@example.test")
	actor := testActor("admin-1", "admin1@example.test")
	source, err := service.CreateSource(ctx, actor, SourceInput{
		Code: "synthetic-dict-02", Name: "合成字典来源二", Kind: SourceKindDictionary, AuthorizationStatus: AuthorizationAuthorized,
		LicenseName: "合成许可", LicenseURL: "https://example.test/license",
	})
	if err != nil {
		t.Fatalf("create source: %v", err)
	}
	original, err := service.CreateRecord(ctx, actor, RecordInput{
		DatasetID: DatasetDictionary, Key: "shared", SourceID: source.ID,
		Payload: mustJSON(t, map[string]any{"headword": "合成原始", "definition": "合成原始释义"}),
	})
	if err != nil {
		t.Fatalf("create original: %v", err)
	}

	makeDictionaryImport := func(rows [][]string) ImportInput {
		all := append([][]string{{"key", "sourceId", "headword", "definition"}}, rows...)
		return ImportInput{FileName: "synthetic.csv", Data: makeCSV(t, all), DatasetID: DatasetDictionary, Format: FormatCSV, SourceID: source.ID}
	}
	apply := func(input ImportInput) ImportBatch {
		preview, err := service.PreviewImport(ctx, input)
		if err != nil {
			t.Fatalf("preview: %v", err)
		}
		input.PreviewDigest = preview.PreviewDigest
		batch, err := service.ApplyImport(ctx, actor, input)
		if err != nil {
			t.Fatalf("apply: %v", err)
		}
		return batch
	}

	batch1 := apply(makeDictionaryImport([][]string{
		{"shared", source.ID, "合成批次一", "合成批次一释义"},
		{"batch1-new", source.ID, "合成批次一新建", "合成批次一新建释义"},
		{"batch1-only", source.ID, "合成仅批次一", "合成仅批次一释义"},
	}))
	if batch1.AppliedRows != 3 {
		t.Fatalf("batch1 applied=%d want=3", batch1.AppliedRows)
	}
	batch2 := apply(makeDictionaryImport([][]string{
		{"shared", source.ID, "合成批次二", "合成批次二释义"},
		{"batch1-new", source.ID, "合成批次二更新", "合成批次二更新释义"},
	}))
	if batch2.AppliedRows != 2 {
		t.Fatalf("batch2 applied=%d want=2", batch2.AppliedRows)
	}
	findRecord := func(key string) Record {
		t.Helper()
		var id string
		if err := db.Get(&id, `SELECT id FROM reference_records WHERE dataset_id = ? AND key = ?`, DatasetDictionary, key); err != nil {
			t.Fatalf("find record %s: %v", key, err)
		}
		record, err := service.GetRecord(ctx, id)
		if err != nil {
			t.Fatalf("get record %s: %v", key, err)
		}
		return record
	}

	// Batch 1 rollback: shared and batch1-new were changed by batch 2, so they
	// must be reported as conflicts and left at batch 2's content. batch1-only
	// is still at batch 1's after-version and is retired.
	result1, err := service.RollbackImport(ctx, actor, batch1.ID)
	if err != nil {
		t.Fatalf("rollback batch1: %v", err)
	}
	if result1.Rollback == nil {
		t.Fatalf("rollback summary missing")
	}
	if len(result1.Rollback.Skipped) != 2 || len(result1.Rollback.Retired) != 1 || len(result1.Rollback.Restored) != 0 {
		t.Fatalf("unexpected batch1 rollback summary: %+v", result1.Rollback)
	}
	for _, skip := range result1.Rollback.Skipped {
		if skip.Reason != RollbackReasonVersionConflict || skip.ExpectedVersion != skip.CurrentVersion-1 || skip.CurrentVersion == 0 {
			t.Fatalf("unexpected conflict entry: %+v", skip)
		}
	}
	shared := findRecord("shared")
	if shared.Version != 3 || !strings.Contains(string(shared.Payload), "合成批次二") || shared.Active != true {
		t.Fatalf("conflicting record was overwritten: %+v payload=%s", shared, shared.Payload)
	}
	batch1New := findRecord("batch1-new")
	if batch1New.Version != 2 || !strings.Contains(string(batch1New.Payload), "合成批次二更新") || batch1New.Active != true {
		t.Fatalf("second conflicting record was overwritten: %+v payload=%s", batch1New, batch1New.Payload)
	}
	batch1Only := findRecord("batch1-only")
	if batch1Only.Version != 2 || batch1Only.Active || !strings.Contains(string(batch1Only.Payload), "合成仅批次一") {
		t.Fatalf("batch1-only should be retired with content preserved: %+v", batch1Only)
	}

	// Batch 2 rollback restores batch 2's before snapshot (the batch 1 state),
	// appending new versions and keeping all history.
	result2, err := service.RollbackImport(ctx, actor, batch2.ID)
	if err != nil {
		t.Fatalf("rollback batch2: %v", err)
	}
	if len(result2.Rollback.Restored) != 2 || len(result2.Rollback.Skipped) != 0 {
		t.Fatalf("unexpected batch2 rollback summary: %+v", result2.Rollback)
	}
	shared = findRecord("shared")
	if shared.Version != 4 || !shared.Active || !strings.Contains(string(shared.Payload), "合成批次一") || strings.Contains(string(shared.Payload), "合成批次二") {
		t.Fatalf("shared should be restored to batch1 content at v4: %+v payload=%s", shared, shared.Payload)
	}
	batch1New = findRecord("batch1-new")
	if batch1New.Version != 3 || !batch1New.Active || !strings.Contains(string(batch1New.Payload), "合成批次一新建") {
		t.Fatalf("batch1-new should be restored to its creation content: %+v payload=%s", batch1New, batch1New.Payload)
	}
	history, err := service.ListVersions(ctx, shared.ID)
	if err != nil {
		t.Fatalf("shared history: %v", err)
	}
	wantActions := []string{ActionRolledBack, ActionImported, ActionImported, ActionCreated}
	if len(history) != len(wantActions) {
		t.Fatalf("shared history versions=%d want=%d", len(history), len(wantActions))
	}
	for i, action := range wantActions {
		if history[i].Action != action {
			t.Fatalf("history[%d].action=%s want=%s", i, history[i].Action, action)
		}
	}
	if history[1].BatchID != batch2.ID || history[2].BatchID != batch1.ID {
		t.Fatalf("history must retain batch references: %+v", history)
	}
	if original.ID == "" || original.Version != 1 {
		t.Fatalf("unexpected original record: %+v", original)
	}
}

func TestExportServiceFormats(t *testing.T) {
	ctx := context.Background()
	service, db := newTestService(t)
	seedTestUser(t, db, "admin-1", "admin1@example.test")
	actor := testActor("admin-1", "admin1@example.test")
	source, err := service.CreateSource(ctx, actor, SourceInput{
		Code: "synthetic-export-01", Name: "合成导出源", Kind: SourceKindDictionary, AuthorizationStatus: AuthorizationAuthorized,
		LicenseName: "合成许可", LicenseURL: "https://example.test/license",
	})
	if err != nil {
		t.Fatalf("create source: %v", err)
	}
	create := func(key, headword, definition, notes string) Record {
		payload := map[string]any{"headword": headword, "definition": definition}
		if notes != "" {
			payload["notes"] = notes
		}
		record, err := service.CreateRecord(ctx, actor, RecordInput{DatasetID: DatasetDictionary, Key: key, SourceID: source.ID, Payload: mustJSON(t, payload)})
		if err != nil {
			t.Fatalf("create %s: %v", key, err)
		}
		return record
	}
	create("exp-1", "合成词头一", "合成释义一", "含逗号,与\"引号\"的备注")
	create("exp-2", "合成词头二", "合成释义二", "")
	retired := create("exp-3", "合成词头三", "合成释义三", "")
	if _, err := service.RetireRecord(ctx, actor, retired.ID); err != nil {
		t.Fatalf("retire third record: %v", err)
	}

	for _, format := range []string{FormatCSV, FormatJSON, FormatXLSX} {
		file, err := service.Export(ctx, DatasetDictionary, format)
		if err != nil {
			t.Fatalf("export %s: %v", format, err)
		}
		if len(file.Data) == 0 || file.FileName == "" || file.ContentType == "" {
			t.Fatalf("export %s returned empty file", format)
		}
		if !strings.HasSuffix(file.FileName, "."+format) {
			t.Fatalf("export %s filename=%s", format, file.FileName)
		}
		table, err := parseImportTable(format, file.Data)
		if err != nil {
			t.Fatalf("parse exported %s: %v", format, err)
		}
		if len(table.Rows) != 2 {
			t.Fatalf("export %s rows=%d want=2 active records", format, len(table.Rows))
		}
		for _, row := range table.Rows {
			if row["key"] == "exp-3" {
				t.Fatalf("export %s must exclude inactive records", format)
			}
		}
		if format != FormatJSON && table.Columns[0] != "key" {
			t.Fatalf("export %s header must start with key: %#v", format, table.Columns)
		}
		if format == FormatJSON {
			columnSet := map[string]bool{}
			for _, column := range table.Columns {
				columnSet[column] = true
			}
			if !columnSet["key"] || !columnSet["sourceId"] {
				t.Fatalf("JSON export columns must include key and sourceId: %#v", table.Columns)
			}
			if _, present := table.Rows[0]["_meta"]; present {
				t.Fatalf("_meta must be excluded from parsed columns")
			}
		}
	}

	// JSON export keeps source/version metadata and can be imported again.
	jsonFile, err := service.Export(ctx, DatasetDictionary, FormatJSON)
	if err != nil {
		t.Fatalf("export json again: %v", err)
	}
	if !strings.Contains(string(jsonFile.Data), `"_meta"`) || !strings.Contains(string(jsonFile.Data), `"reviewStatus"`) || !strings.Contains(string(jsonFile.Data), `"version"`) {
		t.Fatalf("JSON export must include source/review/version metadata: %s", jsonFile.Data)
	}
	reimport := ImportInput{FileName: "export.json", Data: jsonFile.Data, DatasetID: DatasetDictionary, Format: FormatJSON}
	preview, err := service.PreviewImport(ctx, reimport)
	if err != nil {
		t.Fatalf("preview exported JSON: %v", err)
	}
	if preview.ErrorRows != 0 || preview.ValidRows != 2 || preview.Impact.Update != 2 || preview.Impact.Create != 0 {
		t.Fatalf("re-import preview should update the two active records: %+v", preview)
	}
	reimport.PreviewDigest = preview.PreviewDigest
	batch, err := service.ApplyImport(ctx, actor, reimport)
	if err != nil {
		t.Fatalf("apply exported JSON: %v", err)
	}
	if batch.AppliedRows != 2 || len(batch.Rows) != 2 {
		t.Fatalf("re-import apply: %+v", batch)
	}
	var id string
	if err := db.Get(&id, `SELECT id FROM reference_records WHERE dataset_id = ? AND key = ?`, DatasetDictionary, "exp-1"); err != nil {
		t.Fatalf("find exp-1: %v", err)
	}
	record, err := service.GetRecord(ctx, id)
	if err != nil || record.Version != 2 || record.ReviewStatus != ReviewDraft || !record.Active {
		t.Fatalf("re-imported record should be a new draft version: %+v err=%v", record, err)
	}
	var payload map[string]any
	if err := json.Unmarshal(record.Payload, &payload); err != nil {
		t.Fatalf("decode re-imported payload: %v", err)
	}
	if payload["headword"] != "合成词头一" || payload["notes"] != "含逗号,与\"引号\"的备注" {
		t.Fatalf("re-imported payload mismatch: %#v", payload)
	}
}

func TestImportTemplateHeaderOnlyCSVAndXLSX(t *testing.T) {
	ctx := context.Background()
	service, _ := newTestService(t)
	headerFor := func(fields []FieldSchema) []string {
		out := []string{"key", "sourceId"}
		for _, field := range fields {
			out = append(out, field.Key)
		}
		return out
	}
	hanziFields := datasetFields(t, service, DatasetHanzi)

	csvFile, err := service.ImportTemplate(ctx, DatasetHanzi, FormatCSV)
	if err != nil {
		t.Fatalf("csv template: %v", err)
	}
	if csvFile.FileName != "mingli-import-template-hanzi.csv" || !strings.HasPrefix(csvFile.ContentType, "text/csv") {
		t.Fatalf("unexpected csv template metadata: %+v", csvFile)
	}
	csvTable, err := parseImportTable(FormatCSV, csvFile.Data)
	if err != nil {
		t.Fatalf("parse csv template: %v", err)
	}
	if strings.Join(csvTable.Columns, ",") != strings.Join(headerFor(hanziFields), ",") {
		t.Fatalf("csv template columns=%v want=%v", csvTable.Columns, headerFor(hanziFields))
	}
	if len(csvTable.Rows) != 0 {
		t.Fatalf("template must not prefill business rows: %d", len(csvTable.Rows))
	}
	// An unfilled template must be rejected rather than creating an empty batch.
	_, err = service.PreviewImport(ctx, ImportInput{FileName: "template.csv", Data: csvFile.Data, DatasetID: DatasetHanzi, Format: FormatCSV})
	expectErrorCode(t, err, http.StatusUnprocessableEntity, "empty_file")

	xlsxFile, err := service.ImportTemplate(ctx, DatasetHanzi, FormatXLSX)
	if err != nil {
		t.Fatalf("xlsx template: %v", err)
	}
	if xlsxFile.FileName != "mingli-import-template-hanzi.xlsx" || !strings.Contains(xlsxFile.ContentType, "spreadsheetml") {
		t.Fatalf("unexpected xlsx template metadata: %+v", xlsxFile)
	}
	xlsxTable, err := parseImportTable(FormatXLSX, xlsxFile.Data)
	if err != nil {
		t.Fatalf("parse xlsx template: %v", err)
	}
	if strings.Join(xlsxTable.Columns, ",") != strings.Join(headerFor(hanziFields), ",") || len(xlsxTable.Rows) != 0 {
		t.Fatalf("xlsx template data sheet columns=%v rows=%d", xlsxTable.Columns, len(xlsxTable.Rows))
	}
	book, err := excelize.OpenReader(bytes.NewReader(xlsxFile.Data))
	if err != nil {
		t.Fatalf("open xlsx template: %v", err)
	}
	defer func() { _ = book.Close() }()
	sheets := book.GetSheetList()
	if len(sheets) != 2 || sheets[0] != "data" || sheets[1] != "字段说明" {
		t.Fatalf("xlsx template sheets=%v", sheets)
	}
	guide, err := book.GetRows("字段说明")
	if err != nil {
		t.Fatalf("read template guide: %v", err)
	}
	if len(guide) != len(hanziFields)+3 {
		t.Fatalf("guide rows=%d want=%d", len(guide), len(hanziFields)+3)
	}
	if strings.Join(guide[0], ",") != "字段 key,中文名称,类型,必填,说明,可选项" {
		t.Fatalf("unexpected guide header: %v", guide[0])
	}
	guideByKey := map[string][]string{}
	for _, row := range guide[1:] {
		if len(row) > 0 {
			guideByKey[row[0]] = row
		}
	}
	if row := guideByKey["key"]; row == nil || row[3] != "是" || !strings.Contains(row[4], "键规则") {
		t.Fatalf("guide must document key: %v", row)
	}
	if row := guideByKey["sourceId"]; row == nil || !strings.Contains(row[3], "未设置默认来源") {
		t.Fatalf("guide must document sourceId: %v", row)
	}
	if row := guideByKey["char"]; row == nil || row[1] != "汉字" || row[3] != "是" {
		t.Fatalf("guide must describe char: %v", row)
	}
	if row := guideByKey["strokeSystems"]; row == nil || row[3] != "是" || !strings.Contains(row[4], "现代规范") {
		t.Fatalf("guide must describe strokeSystems: %v", row)
	}
	if row := guideByKey["categories"]; row == nil || !strings.Contains(row[5], "高频常用字") || !strings.Contains(row[5], "compatibility_risk") {
		t.Fatalf("guide must list category options: %v", row)
	}
	_, err = service.PreviewImport(ctx, ImportInput{FileName: "template.xlsx", Data: xlsxFile.Data, DatasetID: DatasetHanzi, Format: FormatXLSX})
	expectErrorCode(t, err, http.StatusUnprocessableEntity, "empty_file")

	// Default format is CSV; another dataset gets its own schema header.
	dictFile, err := service.ImportTemplate(ctx, DatasetDictionary, "")
	if err != nil {
		t.Fatalf("dictionary template: %v", err)
	}
	if !strings.HasSuffix(dictFile.FileName, ".csv") {
		t.Fatalf("default template format filename=%s", dictFile.FileName)
	}
	dictTable, err := parseImportTable(FormatCSV, dictFile.Data)
	if err != nil {
		t.Fatalf("parse dictionary template: %v", err)
	}
	if strings.Join(dictTable.Columns, ",") != "key,sourceId,headword,reading,definition,edition,source,notes" {
		t.Fatalf("dictionary template columns=%v", dictTable.Columns)
	}
	if len(dictTable.Rows) != 0 {
		t.Fatalf("dictionary template must not prefill business rows: %d", len(dictTable.Rows))
	}

	_, err = service.ImportTemplate(ctx, "does-not-exist", FormatCSV)
	expectErrorCode(t, err, http.StatusNotFound, "not_found")
	_, err = service.ImportTemplate(ctx, DatasetHanzi, FormatJSON)
	expectErrorCode(t, err, http.StatusUnprocessableEntity, "validation_failed")
}
