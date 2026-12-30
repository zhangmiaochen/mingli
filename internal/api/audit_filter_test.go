package api_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"mingli.local/platform/internal/modules/audit"
)

func csvDigestHex(body []byte) string {
	sum := sha256.Sum256(body)
	return hex.EncodeToString(sum[:])
}

type auditListItem struct {
	ActorEmail   string `json:"actorEmail"`
	Action       string `json:"action"`
	ResourceType string `json:"resourceType"`
	ResourceID   string `json:"resourceId"`
	Result       string `json:"result"`
	RequestID    string `json:"requestId"`
}

type auditListPage struct {
	Items []auditListItem `json:"items"`
	Total int             `json:"total"`
}

func auditLogsURL(action, resourceType, result, actor string, limit, offset int) string {
	return auditLogsURLWithRange(action, resourceType, result, actor, "", "", limit, offset)
}

func auditLogsURLWithRange(action, resourceType, result, actor, from, to string, limit, offset int) string {
	query := url.Values{}
	query.Set("limit", strconv.Itoa(limit))
	query.Set("offset", strconv.Itoa(offset))
	if action != "" {
		query.Set("action", action)
	}
	if resourceType != "" {
		query.Set("resourceType", resourceType)
	}
	if result != "" {
		query.Set("result", result)
	}
	if actor != "" {
		query.Set("actor", actor)
	}
	if from != "" {
		query.Set("from", from)
	}
	if to != "" {
		query.Set("to", to)
	}
	return "/api/v1/admin/audit-logs?" + query.Encode()
}

func fetchAuditPage(t *testing.T, env *testEnv, admin *http.Client, path string) auditListPage {
	t.Helper()
	status, body := env.do(admin, http.MethodGet, path, nil, "", nil)
	if status != http.StatusOK {
		t.Fatalf("audit filter request %s: %d %s", path, status, body)
	}
	return decode[auditListPage](t, body)
}

func TestAuditLogFiltersAreAppliedToItemsAndTotal(t *testing.T) {
	env := newTestEnv(t)
	admin, csrf := env.adminLogin()
	env.createUser(admin, csrf, "audit-owner@example.test", "AuditOwnerPassw0rd-2026!", "审计筛选所有者", []string{"user"})
	env.createUser(admin, csrf, "audit-other@example.test", "AuditOtherPassw0rd-2026!", "审计筛选其他成员", []string{"user"})
	owner, ownerSession := env.userLogin("audit-owner@example.test", "AuditOwnerPassw0rd-2026!", "user")

	status, body := env.do(owner, http.MethodPost, "/api/v1/profiles", exactProfileBody("审计筛选档案", "exact"), ownerSession.CSRFToken, nil)
	if status != http.StatusCreated {
		t.Fatalf("create profile: %d %s", status, body)
	}
	status, body = env.do(owner, http.MethodPost, "/api/v1/sample-calculations",
		map[string]any{"value": 9, "note": "audit filter synthetic"}, ownerSession.CSRFToken, nil)
	if status != http.StatusCreated {
		t.Fatalf("create sample: %d %s", status, body)
	}
	status, body = env.do(owner, http.MethodGet, "/api/v1/me/export", nil, "", nil)
	if status != http.StatusOK {
		t.Fatalf("export data: %d %s", status, body)
	}

	// A failed admin login stores result=failure without a valid session.
	wrongPassword := newClient(t)
	status, body = env.do(wrongPassword, http.MethodPost, "/api/v1/admin/auth/login",
		map[string]string{"email": "root@example.test", "password": "definitely-wrong"}, "", nil)
	expectError(t, status, body, http.StatusUnauthorized, "invalid_credentials")

	// Unfiltered pagination still reports the full count and respects the page size.
	all := fetchAuditPage(t, env, admin, auditLogsURL("", "", "", "", 2, 0))
	if all.Total <= 2 || len(all.Items) != 2 {
		t.Fatalf("unfiltered pagination wrong: total=%d items=%d", all.Total, len(all.Items))
	}

	// Action substring matching: "created" spans identity, profile and sample actions,
	// while "user." only matches the owned-data export.
	created := fetchAuditPage(t, env, admin, auditLogsURL("created", "", "", "", 100, 0))
	if created.Total == 0 || created.Total != len(created.Items) || created.Total >= all.Total {
		t.Fatalf("created filter total wrong: total=%d items=%d all=%d", created.Total, len(created.Items), all.Total)
	}
	hasProfileCreated := false
	for _, item := range created.Items {
		if !strings.Contains(item.Action, "created") {
			t.Fatalf("created filter returned %q", item.Action)
		}
		if item.Action == "profile.created" && item.ResourceType == "profile" {
			hasProfileCreated = true
		}
	}
	if !hasProfileCreated {
		t.Fatalf("created filter missing profile.created: %+v", created.Items)
	}
	exported := fetchAuditPage(t, env, admin, auditLogsURL("user.", "", "", "", 100, 0))
	if exported.Total != 1 || len(exported.Items) != 1 || exported.Items[0].Action != "user.data_exported" ||
		exported.Items[0].ActorEmail != "audit-owner@example.test" {
		t.Fatalf("user. filter wrong: %+v", exported)
	}

	// Resource type and result are exact filters and affect both items and total.
	profileOnly := fetchAuditPage(t, env, admin, auditLogsURL("", "profile", "", "", 100, 0))
	if profileOnly.Total != 1 || len(profileOnly.Items) != 1 || profileOnly.Items[0].Action != "profile.created" {
		t.Fatalf("resourceType filter wrong: %+v", profileOnly)
	}
	failures := fetchAuditPage(t, env, admin, auditLogsURL("", "", "failure", "", 100, 0))
	if failures.Total != 1 || len(failures.Items) != 1 || failures.Items[0].Action != "identity.login_failed" ||
		failures.Items[0].Result != "failure" {
		t.Fatalf("result filter wrong: %+v", failures)
	}
	noFailures := fetchAuditPage(t, env, admin, auditLogsURL("user.", "", "failure", "", 100, 0))
	if noFailures.Total != 0 || len(noFailures.Items) != 0 {
		t.Fatalf("combined filter should be empty: %+v", noFailures)
	}

	// Actor matching is case-insensitive and combines with action/resource/result.
	ownerActions := fetchAuditPage(t, env, admin, auditLogsURL("", "", "", "AUDIT-OWNER@EXAMPLE.TEST", 100, 0))
	if ownerActions.Total < 3 || len(ownerActions.Items) != ownerActions.Total {
		t.Fatalf("actor filter total wrong: %+v", ownerActions)
	}
	for _, item := range ownerActions.Items {
		if item.ActorEmail != "audit-owner@example.test" {
			t.Fatalf("actor filter returned %q", item.ActorEmail)
		}
	}
	combined := fetchAuditPage(t, env, admin, auditLogsURL("user.", "user", "success", "audit-owner", 100, 0))
	if combined.Total != 1 || len(combined.Items) != 1 || combined.Items[0].Action != "user.data_exported" {
		t.Fatalf("combined filter wrong: %+v", combined)
	}

	// LIKE wildcards in user input are literal, not operators.
	for _, literal := range []string{"%", "_"} {
		none := fetchAuditPage(t, env, admin, auditLogsURL("", "", "", literal, 100, 0))
		if none.Total != 0 || len(none.Items) != 0 {
			t.Fatalf("actor wildcard %q must be literal: %+v", literal, none)
		}
	}
}

func TestAuditLogFiltersRejectInvalidInput(t *testing.T) {
	env := newTestEnv(t)
	admin, _ := env.adminLogin()
	cases := []struct {
		name string
		path string
	}{
		{"action wildcard", auditLogsURL("%", "", "", "", 50, 0)},
		{"action whitespace", auditLogsURL("profile created", "", "", "", 50, 0)},
		{"action too long", auditLogsURL(strings.Repeat("a", 65), "", "", "", 50, 0)},
		{"resource type injection", auditLogsURL("", "profile' OR 1=1", "", "", 50, 0)},
		{"result invalid", auditLogsURL("", "", "success!", "", 50, 0)},
		{"actor control character", auditLogsURL("", "", "", "root\x00@example.test", 50, 0)},
		{"actor too long", auditLogsURL("", "", "", strings.Repeat("a", 255), 50, 0)},
		{"requestId whitespace", "/api/v1/admin/audit-logs?requestId=req%20alpha"},
		{"requestId too long", "/api/v1/admin/audit-logs?requestId=" + strings.Repeat("a", 65)},
		{"from invalid", auditLogsURLWithRange("", "", "", "", "2026-01-01", "", 50, 0)},
		{"to invalid", auditLogsURLWithRange("", "", "", "", "", "not-a-time", 50, 0)},
		{"from equals to", auditLogsURLWithRange("", "", "", "", "2026-01-01T00:00:00Z", "2026-01-01T00:00:00Z", 50, 0)},
		{"from after to", auditLogsURLWithRange("", "", "", "", "2026-01-02T00:00:00Z", "2026-01-01T00:00:00Z", 50, 0)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			status, body := env.do(admin, http.MethodGet, tc.path, nil, "", nil)
			expectError(t, status, body, http.StatusUnprocessableEntity, "validation_failed")
		})
	}
}

func TestAuditLogDateRangeFilters(t *testing.T) {
	env := newTestEnv(t)
	admin, _ := env.adminLogin()
	ctx := context.Background()
	entries := []struct {
		id string
		at time.Time
	}{
		{"before", time.Date(2025, 12, 31, 23, 59, 59, 0, time.UTC)},
		{"at-start", time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)},
		{"noon", time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)},
		{"at-end", time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)},
		{"after", time.Date(2026, 1, 2, 0, 0, 1, 0, time.UTC)},
	}
	for _, entry := range entries {
		if err := audit.Record(ctx, env.db, audit.Entry{
			Action: "test.audit.time", ResourceType: "test_range", ResourceID: entry.id,
			CreatedAt: entry.at, Details: map[string]any{"marker": entry.id},
		}); err != nil {
			t.Fatalf("record audit %s: %v", entry.id, err)
		}
	}
	rangeURL := func(from, to string) string {
		return auditLogsURLWithRange("test.audit.time", "test_range", "", "", from, to, 100, 0)
	}

	// From is inclusive and To is exclusive; rows are newest first.
	day := fetchAuditPage(t, env, admin, rangeURL("2026-01-01T00:00:00Z", "2026-01-02T00:00:00Z"))
	if day.Total != 2 || len(day.Items) != 2 || day.Items[0].ResourceID != "noon" || day.Items[1].ResourceID != "at-start" {
		t.Fatalf("date range filter wrong: %+v", day)
	}
	// Offsets are normalized to the same UTC instants.
	offsetDay := fetchAuditPage(t, env, admin, rangeURL("2026-01-01T08:00:00+08:00", "2026-01-02T08:00:00+08:00"))
	if offsetDay.Total != 2 || len(offsetDay.Items) != 2 ||
		offsetDay.Items[0].ResourceID != "noon" || offsetDay.Items[1].ResourceID != "at-start" {
		t.Fatalf("offset date range filter wrong: %+v", offsetDay)
	}
	// An open-ended From includes the exclusive boundary and later entries.
	fromOnly := fetchAuditPage(t, env, admin, rangeURL("2026-01-01T12:00:00Z", ""))
	if fromOnly.Total != 3 || len(fromOnly.Items) != 3 ||
		fromOnly.Items[0].ResourceID != "after" || fromOnly.Items[2].ResourceID != "noon" {
		t.Fatalf("from-only filter wrong: %+v", fromOnly)
	}
	// An open-ended To excludes the boundary itself and everything after it.
	toOnly := fetchAuditPage(t, env, admin, rangeURL("", "2026-01-02T00:00:00Z"))
	if toOnly.Total != 3 || len(toOnly.Items) != 3 ||
		toOnly.Items[0].ResourceID != "noon" || toOnly.Items[2].ResourceID != "before" {
		t.Fatalf("to-only filter wrong: %+v", toOnly)
	}
	empty := fetchAuditPage(t, env, admin, rangeURL("2026-02-01T00:00:00Z", "2026-02-02T00:00:00Z"))
	if empty.Total != 0 || len(empty.Items) != 0 {
		t.Fatalf("empty date range should return no rows: %+v", empty)
	}
}

func TestAuditLogRequestIDFilterAndExport(t *testing.T) {
	env := newTestEnv(t)
	admin, _ := env.adminLogin()
	ctx := context.Background()
	rows := []struct {
		resourceID   string
		action       string
		resourceType string
		requestID    string
	}{
		{"req-first", "test.audit.req", "test_request", "req-alpha-1"},
		{"req-second", "test.audit.req", "test_request", "req-beta-2"},
		{"req-third", "test.audit.other", "test_request_other", "req-alpha-1"},
	}
	for _, row := range rows {
		if err := audit.Record(ctx, env.db, audit.Entry{
			Action: row.action, ResourceType: row.resourceType, ResourceID: row.resourceID,
			RequestID: row.requestID, CreatedAt: time.Date(2020, 1, 3, 10, 0, 0, 0, time.UTC),
		}); err != nil {
			t.Fatalf("record audit row %s: %v", row.resourceID, err)
		}
	}

	// The request ID filter is exact (one request may write several audit rows
	// across resource types) and case-insensitive, so an ID copied from an error
	// message or X-Request-ID header finds the same rows.
	match := fetchAuditPage(t, env, admin, "/api/v1/admin/audit-logs?requestId=REQ-ALPHA-1&limit=100")
	if match.Total != 2 || len(match.Items) != 2 {
		t.Fatalf("requestId filter wrong: %+v", match)
	}
	seen := map[string]bool{}
	for _, item := range match.Items {
		if item.RequestID != "req-alpha-1" {
			t.Fatalf("requestId filter returned requestId %q", item.RequestID)
		}
		seen[item.Action] = true
	}
	if !seen["test.audit.req"] || !seen["test.audit.other"] {
		t.Fatalf("requestId filter must return every action written by the request: %+v", match.Items)
	}

	// A prefix is not an exact match, and the request ID combines with other filters.
	prefix := fetchAuditPage(t, env, admin, "/api/v1/admin/audit-logs?requestId=req-alpha&limit=100")
	if prefix.Total != 0 || len(prefix.Items) != 0 {
		t.Fatalf("requestId prefix must not match: %+v", prefix)
	}
	combined := fetchAuditPage(t, env, admin, "/api/v1/admin/audit-logs?requestId=req-alpha-1&action=test.audit.other&limit=100")
	if combined.Total != 1 || len(combined.Items) != 1 || combined.Items[0].ResourceID != "req-third" {
		t.Fatalf("combined requestId filter wrong: %+v", combined)
	}

	// The export applies the same filter and records it in the audit.exported entry.
	status, csvBody, headers := env.getRaw(admin, "/api/v1/admin/audit-logs/export?requestId=REQ-BETA-2")
	mustStatus(t, status, csvBody, http.StatusOK)
	requestDigest := csvDigestHex(csvBody)
	if headers.Get("X-Content-SHA256") != requestDigest {
		t.Fatalf("request-filtered export digest = %q, want %q", headers.Get("X-Content-SHA256"), requestDigest)
	}
	records, err := csv.NewReader(bytes.NewReader(csvBody)).ReadAll()
	if err != nil {
		t.Fatalf("parse request-filtered export: %v", err)
	}
	if len(records) != 2 || records[1][2] != "test.audit.req" || records[1][6] != "req-second" || records[1][8] != "req-beta-2" {
		t.Fatalf("request-filtered export wrong: %v", records)
	}
	var detailsJSON string
	if err := env.db.Get(&detailsJSON, `SELECT details_json FROM audit_logs WHERE action = ?`, "audit.exported"); err != nil {
		t.Fatalf("load audit.exported details: %v", err)
	}
	for _, want := range []string{
		`"rows":1`, `"requestId":"req-beta-2"`, `"sha256":"` + requestDigest + `"`,
		`"bytes":` + strconv.Itoa(len(csvBody)),
	} {
		if !strings.Contains(detailsJSON, want) {
			t.Fatalf("audit.exported details missing %s: %s", want, detailsJSON)
		}
	}

	// Empty results and malformed request IDs are refused and never audited as exports.
	status, body := env.do(admin, http.MethodGet, "/api/v1/admin/audit-logs/export?requestId=no-such-request", nil, "", nil)
	expectError(t, status, body, http.StatusUnprocessableEntity, "empty_export")
	for _, path := range []string{
		"/api/v1/admin/audit-logs?requestId=req%20alpha",
		"/api/v1/admin/audit-logs/export?requestId=" + strings.Repeat("a", 65),
	} {
		status, body := env.do(admin, http.MethodGet, path, nil, "", nil)
		expectError(t, status, body, http.StatusUnprocessableEntity, "validation_failed")
	}
	var exportedAudits int
	if err := env.db.Get(&exportedAudits, `SELECT COUNT(*) FROM audit_logs WHERE action = ?`, "audit.exported"); err != nil {
		t.Fatalf("count audit.exported rows: %v", err)
	}
	if exportedAudits != 1 {
		t.Fatalf("exactly one successful export must be audited, got %d", exportedAudits)
	}
}

func TestAuditLogCSVExportFiltersAuditAndLimits(t *testing.T) {
	env := newTestEnv(t)
	admin, _ := env.adminLogin()
	anon := newClient(t)
	ctx := context.Background()
	if err := audit.Record(ctx, env.db, audit.Entry{
		ActorEmail: "=evil@example.test", Action: "test.audit.export", ResourceType: "audit_export_test",
		ResourceID: "-danger", Result: "success", RequestID: "req-export-1", IP: "203.0.113.77",
		Details:   map[string]any{"note": "=1+1", "text": "含逗号,和\"引号\""},
		CreatedAt: time.Date(2020, 1, 1, 9, 0, 0, 0, time.UTC),
	}); err != nil {
		t.Fatalf("record exportable audit row: %v", err)
	}
	if err := audit.Record(ctx, env.db, audit.Entry{
		Action: "test.audit.other", ResourceType: "audit_export_other", Result: "success",
		ResourceID: "other", CreatedAt: time.Date(2020, 1, 1, 9, 1, 0, 0, time.UTC),
	}); err != nil {
		t.Fatalf("record other audit row: %v", err)
	}

	status, body := env.do(anon, http.MethodGet, "/api/v1/admin/audit-logs/export", nil, "", nil)
	expectError(t, status, body, http.StatusUnauthorized, "unauthenticated")

	exportedAudits := func() int {
		t.Helper()
		var count int
		if err := env.db.Get(&count, `SELECT COUNT(*) FROM audit_logs WHERE action = ?`, "audit.exported"); err != nil {
			t.Fatalf("count exported audits: %v", err)
		}
		return count
	}

	// Same filters as the list endpoint; the CSV has one header plus one row.
	status, csvBody, headers := env.getRaw(admin, "/api/v1/admin/audit-logs/export?action=test.audit.export&resourceType=audit_export_test")
	mustStatus(t, status, csvBody, http.StatusOK)
	firstDigest := csvDigestHex(csvBody)
	if !strings.Contains(headers.Get("Content-Type"), "text/csv") ||
		!strings.Contains(headers.Get("Content-Disposition"), `attachment; filename="mingli-audit-logs-`) ||
		!strings.HasSuffix(strings.TrimSpace(headers.Get("Content-Disposition")), `.csv"`) {
		t.Fatalf("unexpected audit export headers: %v", headers)
	}
	if headers.Get("X-Content-SHA256") != firstDigest {
		t.Fatalf("audit export digest header = %q, want %q", headers.Get("X-Content-SHA256"), firstDigest)
	}
	records, err := csv.NewReader(bytes.NewReader(csvBody)).ReadAll()
	if err != nil {
		t.Fatalf("parse exported audit CSV: %v", err)
	}
	wantHeader := "id,created_at,action,actor_user_id,actor_email,resource_type,resource_id,result,request_id,ip,details_json"
	if len(records) != 2 || strings.Join(records[0], ",") != wantHeader {
		t.Fatalf("unexpected audit CSV shape: rows=%d header=%v", len(records), records[0])
	}
	row := records[1]
	if len(row) != 11 || row[1] != "2020-01-01T09:00:00Z" || row[2] != "test.audit.export" ||
		row[4] != "'=evil@example.test" || row[5] != "audit_export_test" || row[6] != "'-danger" ||
		row[7] != "success" || row[8] != "req-export-1" || row[9] != "203.0.113.77" {
		t.Fatalf("unexpected audit CSV row: %v", row)
	}
	if !strings.Contains(row[10], `"note":"=1+1"`) || !strings.Contains(row[10], "含逗号") || !strings.Contains(row[10], "引号") {
		t.Fatalf("details_json must round-trip quoted/comma content: %q", row[10])
	}
	if exportedAudits() != 1 {
		t.Fatalf("export must write one audit.exported row, got %d", exportedAudits())
	}
	var detailsJSON string
	if err := env.db.Get(&detailsJSON, `SELECT details_json FROM audit_logs WHERE action = ?`, "audit.exported"); err != nil {
		t.Fatalf("load audit.exported details: %v", err)
	}
	for _, want := range []string{
		`"rows":1`, `"bytes":` + strconv.Itoa(len(csvBody)), `"sha256":"` + firstDigest + `"`,
		`"action":"test.audit.export"`, `"resourceType":"audit_export_test"`, `"actor":""`,
	} {
		if !strings.Contains(detailsJSON, want) {
			t.Fatalf("audit.exported details missing %s: %s", want, detailsJSON)
		}
	}

	// Date filters apply to the export; newest first.
	status, dateBody, dateHeaders := env.getRaw(admin, "/api/v1/admin/audit-logs/export?from=2020-01-01T08:00:00Z&to=2020-01-01T09:02:00Z")
	mustStatus(t, status, dateBody, http.StatusOK)
	if dateHeaders.Get("X-Content-SHA256") != csvDigestHex(dateBody) {
		t.Fatalf("date-filtered export digest = %q, want %q", dateHeaders.Get("X-Content-SHA256"), csvDigestHex(dateBody))
	}
	dateRecords, err := csv.NewReader(bytes.NewReader(dateBody)).ReadAll()
	if err != nil {
		t.Fatalf("parse date-filtered export: %v", err)
	}
	if len(dateRecords) != 3 || dateRecords[1][2] != "test.audit.other" || dateRecords[2][2] != "test.audit.export" {
		t.Fatalf("date-filtered export wrong: %v", dateRecords)
	}
	if exportedAudits() != 2 {
		t.Fatalf("second export must write another audit.exported row, got %d", exportedAudits())
	}

	// Empty results, invalid filters and oversized results are refused without an
	// export audit entry.
	status, body = env.do(admin, http.MethodGet, "/api/v1/admin/audit-logs/export?action=no.such.action", nil, "", nil)
	expectError(t, status, body, http.StatusUnprocessableEntity, "empty_export")
	status, body = env.do(admin, http.MethodGet, "/api/v1/admin/audit-logs/export?action=bad%20action", nil, "", nil)
	expectError(t, status, body, http.StatusUnprocessableEntity, "validation_failed")
	if exportedAudits() != 2 {
		t.Fatalf("refused exports must not be audited as exported, got %d", exportedAudits())
	}

	tx, err := env.db.Beginx()
	if err != nil {
		t.Fatalf("begin bulk audit tx: %v", err)
	}
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for i := 0; i < 5001; i++ {
		if err := audit.Record(ctx, tx, audit.Entry{
			Action: "bulk.audit.row", ResourceType: "audit_export_bulk", ResourceID: fmt.Sprintf("bulk-%d", i),
			Details: map[string]any{"i": i}, CreatedAt: base.Add(time.Duration(i) * time.Second),
		}); err != nil {
			t.Fatalf("record bulk audit %d: %v", i, err)
		}
	}
	if err := tx.Commit(); err != nil {
		t.Fatalf("commit bulk audit tx: %v", err)
	}
	status, body = env.do(admin, http.MethodGet, "/api/v1/admin/audit-logs/export?action=bulk.audit.row", nil, "", nil)
	expectError(t, status, body, http.StatusUnprocessableEntity, "export_too_large")
	_, _, details := errorDetails[struct {
		Total   int `json:"total"`
		MaxRows int `json:"maxRows"`
	}](t, body)
	if details.Total != 5001 || details.MaxRows != 5000 {
		t.Fatalf("export_too_large details wrong: %+v", details)
	}
	if exportedAudits() != 2 {
		t.Fatalf("oversized export must not be audited as exported, got %d", exportedAudits())
	}
}
