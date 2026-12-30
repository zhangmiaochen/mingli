package api_test

import (
	"net/http"
	"strings"
	"testing"

	calcore "mingli.local/platform/pkg/core/calendar"
	"mingli.local/platform/pkg/core/samplecalc"
)

// ------------------------------------------------------------------ helpers

type ruleJSON struct {
	ID               string         `json:"id"`
	RuleKey          string         `json:"ruleKey"`
	Name             string         `json:"name"`
	Module           string         `json:"module"`
	Version          string         `json:"version"`
	AlgorithmVersion string         `json:"algorithmVersion"`
	Scope            string         `json:"scope"`
	Description      string         `json:"description"`
	Params           map[string]any `json:"params"`
	DataRefs         []string       `json:"dataRefs"`
	AffectedFields   []string       `json:"affectedFields"`
	Status           string         `json:"status"`
	ChangeNote       string         `json:"changeNote"`
	BasedOnID        *string        `json:"basedOnId"`
	CreatedBy        string         `json:"createdBy"`
	CreatedByEmail   string         `json:"createdByEmail"`
	CreatedAt        string         `json:"createdAt"`
	UpdatedAt        string         `json:"updatedAt"`
	SubmittedBy      *string        `json:"submittedBy"`
	SubmittedByEmail string         `json:"submittedByEmail"`
	SubmittedAt      *string        `json:"submittedAt"`
	ReviewedBy       *string        `json:"reviewedBy"`
	ReviewedByEmail  string         `json:"reviewedByEmail"`
	ReviewedAt       *string        `json:"reviewedAt"`
	ReviewNote       string         `json:"reviewNote"`
	PublishedBy      *string        `json:"publishedBy"`
	PublishedByEmail string         `json:"publishedByEmail"`
	PublishedAt      *string        `json:"publishedAt"`
	RetiredBy        *string        `json:"retiredBy"`
	RetiredByEmail   string         `json:"retiredByEmail"`
	RetiredAt        *string        `json:"retiredAt"`
	RetireNote       string         `json:"retireNote"`
}

type rulePage struct {
	Items []ruleJSON `json:"items"`
	Total int        `json:"total"`
}

type algorithmJSON struct {
	Code               string `json:"code"`
	Module             string `json:"module"`
	Version            string `json:"version"`
	Name               string `json:"name"`
	Description        string `json:"description"`
	SourceRef          string `json:"sourceRef"`
	Dependency         string `json:"dependency"`
	RuleKey            string `json:"ruleKey"`
	Status             string `json:"status"`
	CreatedBy          string `json:"createdBy"`
	CreatedAt          string `json:"createdAt"`
	ParametersConsumed bool   `json:"parametersConsumed"`
}

type algorithmPage struct {
	Items []algorithmJSON `json:"items"`
	Total int             `json:"total"`
}

type caseJSON struct {
	CaseID      string         `json:"caseId"`
	Name        string         `json:"name"`
	Passed      bool           `json:"passed"`
	Expected    map[string]any `json:"expected"`
	Actual      map[string]any `json:"actual"`
	Differences []string       `json:"differences"`
}

type validationRunJSON struct {
	ID               string     `json:"id"`
	Category         string     `json:"category"`
	AlgorithmVersion string     `json:"algorithmVersion"`
	Status           string     `json:"status"`
	Total            int        `json:"total"`
	Passed           int        `json:"passed"`
	Failed           int        `json:"failed"`
	DurationMs       int64      `json:"durationMs"`
	Results          []caseJSON `json:"results"`
	RunBy            string     `json:"runBy"`
	RunByEmail       string     `json:"runByEmail"`
	CreatedAt        string     `json:"createdAt"`
}

type runPage struct {
	Items []validationRunJSON `json:"items"`
	Total int                 `json:"total"`
}

type categoryJSON struct {
	Category         string             `json:"category"`
	Name             string             `json:"name"`
	Status           string             `json:"status"`
	Available        bool               `json:"available"`
	Description      string             `json:"description"`
	AlgorithmVersion string             `json:"algorithmVersion"`
	LatestRun        *validationRunJSON `json:"latestRun"`
}

type categoryPage struct {
	Items []categoryJSON `json:"items"`
	Total int            `json:"total"`
}

type impactJSON struct {
	RuleID           string   `json:"ruleId"`
	RuleKey          string   `json:"ruleKey"`
	Version          string   `json:"version"`
	Module           string   `json:"module"`
	Status           string   `json:"status"`
	AffectedFields   []string `json:"affectedFields"`
	DataRefs         []string `json:"dataRefs"`
	AutoRecompute    bool     `json:"autoRecompute"`
	Note             string   `json:"note"`
	CurrentPublished *struct {
		ID          string  `json:"id"`
		RuleKey     string  `json:"ruleKey"`
		Version     string  `json:"version"`
		Status      string  `json:"status"`
		PublishedAt *string `json:"publishedAt"`
	} `json:"currentPublished"`
	History struct {
		VersionTracked    bool   `json:"versionTracked"`
		RecordCount       int    `json:"recordCount"`
		VersionReferences *int   `json:"versionReferences"`
		RuleKeyReferences *int   `json:"ruleKeyReferences"`
		Note              string `json:"note"`
	} `json:"history"`
	AffectedProfileFields []string `json:"affectedProfileFields"`
}

type rulesErrorEnvelope struct {
	Error struct {
		Code      string         `json:"code"`
		Message   string         `json:"message"`
		RequestID string         `json:"requestId"`
		Details   map[string]any `json:"details"`
	} `json:"error"`
}

func rulesAdminID(t *testing.T, env *testEnv, client *http.Client) string {
	t.Helper()
	status, body := env.do(client, http.MethodGet, "/api/v1/admin/auth/me", nil, "", nil)
	if status != http.StatusOK {
		t.Fatalf("admin me: %d %s", status, body)
	}
	return decode[sessionResponse](t, body).User.ID
}

func rulesSecondAdmin(t *testing.T, env *testEnv, root *http.Client, rootCSRF string) (*http.Client, string, string) {
	t.Helper()
	env.createUser(root, rootCSRF, "admin2@example.test", "SecondAdminPassw0rd-2026!", "第二管理员", []string{"super_admin"})
	client, session := env.userLogin("admin2@example.test", "SecondAdminPassw0rd-2026!", "admin")
	return client, session.CSRFToken, session.User.ID
}

func rulesThirdAdmin(t *testing.T, env *testEnv, root *http.Client, rootCSRF string) (*http.Client, string, string) {
	t.Helper()
	env.createUser(root, rootCSRF, "admin3@example.test", "ThirdAdminPassw0rd-2026!", "第三管理员", []string{"super_admin"})
	client, session := env.userLogin("admin3@example.test", "ThirdAdminPassw0rd-2026!", "admin")
	return client, session.CSRFToken, session.User.ID
}

func rulesMember(t *testing.T, env *testEnv, root *http.Client, rootCSRF string) (*http.Client, sessionResponse) {
	t.Helper()
	env.createUser(root, rootCSRF, "rules-member@example.test", "StrongPassw0rd-2026!", "普通成员", []string{"user"})
	return env.userLogin("rules-member@example.test", "StrongPassw0rd-2026!", "user")
}

func rulesSampleBody(version, name string, params map[string]any) map[string]any {
	return map[string]any{
		"ruleKey": "sample.formula", "name": name, "module": "sample", "version": version,
		"algorithmVersion": samplecalc.AlgorithmVersion, "scope": "sample 模块工程验证",
		"description": "合成规则，仅用于 R1 规则版本链路测试",
		"params":      params, "dataRefs": []string{"hanzi"}, "affectedFields": []string{"result", "formula"},
		"changeNote": "创建合成规则 " + version,
	}
}

func rulesCalendarBody(version string) map[string]any {
	return map[string]any{
		"ruleKey": "calendar.baseline", "name": "历法基线规则", "module": "calendar", "version": version,
		"algorithmVersion": calcore.AlgorithmVersion, "scope": "历法基础",
		"description": "合成历法规则，仅用于 R1 影响分析测试",
		"params":      map[string]any{"baseline": calcore.GanZhiBasis}, "dataRefs": []string{"astronomy"},
		"affectedFields": []string{"birth.calendar.lunarDate", "birth.calendar.instant"},
		"changeNote":     "创建历法规则 " + version,
	}
}

func rulesProfileBody() map[string]any {
	return map[string]any{
		"displayName": "规则影响分析档案", "relationship": "self", "gender": "female",
		"notes": "仅用于规则影响统计的合成档案",
		"birth": map[string]any{
			"calendar": map[string]any{
				"calendarType": "gregorian", "year": 2024, "month": 2, "day": 10, "isLeapMonth": false,
				"timeAccuracy": "exact", "time": "08:30", "rangeStart": "", "rangeEnd": "",
				"shichen": "", "timezone": "Asia/Shanghai",
			},
			"country": "中国", "province": "上海", "city": "上海", "placeName": "合成地点",
			"latitude": 31.2304, "longitude": 121.4737,
			"coordinateSource": "synthetic-test", "timezoneConfirmed": true,
		},
	}
}

func rulesCreate(t *testing.T, env *testEnv, client *http.Client, csrf string, body map[string]any) ruleJSON {
	t.Helper()
	status, raw := env.do(client, http.MethodPost, "/api/v1/admin/rules", body, csrf, nil)
	if status != http.StatusCreated {
		t.Fatalf("create rule: %d %s", status, raw)
	}
	return decode[ruleJSON](t, raw)
}

func rulesSubmit(t *testing.T, env *testEnv, client *http.Client, csrf, id string) ruleJSON {
	t.Helper()
	status, raw := env.do(client, http.MethodPost, "/api/v1/admin/rules/"+id+"/submit", nil, csrf, nil)
	if status != http.StatusOK {
		t.Fatalf("submit rule: %d %s", status, raw)
	}
	return decode[ruleJSON](t, raw)
}

func rulesRunValidation(t *testing.T, env *testEnv, client *http.Client, csrf, category, version string) validationRunJSON {
	t.Helper()
	status, raw := env.do(client, http.MethodPost, "/api/v1/admin/rules/validations/run",
		map[string]string{"category": category, "algorithmVersion": version}, csrf, nil)
	if status != http.StatusCreated {
		t.Fatalf("run validation %s@%s: %d %s", category, version, status, raw)
	}
	return decode[validationRunJSON](t, raw)
}

func rulesReviewOK(t *testing.T, env *testEnv, client *http.Client, csrf, id, decision, note string) ruleJSON {
	t.Helper()
	status, raw := env.do(client, http.MethodPost, "/api/v1/admin/rules/"+id+"/review",
		map[string]string{"decision": decision, "note": note}, csrf, nil)
	if status != http.StatusOK {
		t.Fatalf("review rule %s: %d %s", id, status, raw)
	}
	return decode[ruleJSON](t, raw)
}

func rulesGetRule(t *testing.T, env *testEnv, client *http.Client, id string) ruleJSON {
	t.Helper()
	status, raw := env.do(client, http.MethodGet, "/api/v1/admin/rules/"+id, nil, "", nil)
	if status != http.StatusOK {
		t.Fatalf("get rule %s: %d %s", id, status, raw)
	}
	return decode[ruleJSON](t, raw)
}

func rulesImpact(t *testing.T, env *testEnv, client *http.Client, id string) impactJSON {
	t.Helper()
	status, raw := env.do(client, http.MethodGet, "/api/v1/admin/rules/"+id+"/impact", nil, "", nil)
	if status != http.StatusOK {
		t.Fatalf("impact rule %s: %d %s", id, status, raw)
	}
	return decode[impactJSON](t, raw)
}

func rulesDecodeError(t *testing.T, status int, body []byte, wantStatus int, wantCode string) rulesErrorEnvelope {
	t.Helper()
	if status != wantStatus {
		t.Fatalf("status=%d want=%d body=%s", status, wantStatus, body)
	}
	envelope := decode[rulesErrorEnvelope](t, body)
	if envelope.Error.Code != wantCode || envelope.Error.RequestID == "" {
		t.Fatalf("unexpected error envelope: %s", body)
	}
	return envelope
}

func rulesCount(t *testing.T, env *testEnv, query string, args ...any) int {
	t.Helper()
	var count int
	if err := env.db.Get(&count, query, args...); err != nil {
		t.Fatalf("count query %q: %v", query, err)
	}
	return count
}

func rulesString(t *testing.T, value *string, label string) string {
	t.Helper()
	if value == nil {
		t.Fatalf("%s is nil", label)
	}
	return *value
}

func rulesMapString(t *testing.T, m map[string]any, key, want string) {
	t.Helper()
	got, ok := m[key]
	if !ok {
		t.Fatalf("key %q missing in %v", key, m)
	}
	if value, ok := got.(string); !ok || value != want {
		t.Fatalf("key %q = %v (%T), want %q", key, got, got, want)
	}
}

func rulesMapNumber(t *testing.T, m map[string]any, key string, want float64) {
	t.Helper()
	got, ok := m[key]
	if !ok {
		t.Fatalf("key %q missing in %v", key, m)
	}
	value, ok := got.(float64)
	if !ok || value != want {
		t.Fatalf("key %q = %v (%T), want %v", key, got, got, want)
	}
}

func rulesMapBool(t *testing.T, m map[string]any, key string, want bool) {
	t.Helper()
	got, ok := m[key]
	if !ok {
		t.Fatalf("key %q missing in %v", key, m)
	}
	value, ok := got.(bool)
	if !ok || value != want {
		t.Fatalf("key %q = %v (%T), want %v", key, got, got, want)
	}
}

// ------------------------------------------------------------------- tests

func TestRulesPermissionCSRFAndAlgorithms(t *testing.T) {
	env := newTestEnv(t)
	anon := newClient(t)
	status, body := env.do(anon, http.MethodGet, "/api/v1/admin/rules/algorithms", nil, "", nil)
	expectError(t, status, body, http.StatusUnauthorized, "unauthenticated")

	root, rootCSRF := env.adminLogin()
	if rootID := rulesAdminID(t, env, root); rootID == "" {
		t.Fatal("root admin id missing")
	}

	// A reviewer can read every rules surface but cannot perform any write.
	env.createUser(root, rootCSRF, "rules-reviewer@example.test", "ReviewerPassw0rd-2026!", "只读审核员", []string{"reviewer"})
	reviewer, reviewerSession := env.userLogin("rules-reviewer@example.test", "ReviewerPassw0rd-2026!", "admin")
	for _, path := range []string{
		"/api/v1/admin/rules/algorithms", "/api/v1/admin/rules",
		"/api/v1/admin/rules/validations", "/api/v1/admin/rules/validations/runs",
	} {
		status, body = env.do(reviewer, http.MethodGet, path, nil, "", nil)
		if status != http.StatusOK {
			t.Fatalf("reviewer GET %s: %d %s", path, status, body)
		}
	}
	status, body = env.do(reviewer, http.MethodPost, "/api/v1/admin/rules",
		rulesSampleBody("1.0.0", "只读账号不应能创建", map[string]any{}), reviewerSession.CSRFToken, nil)
	expectError(t, status, body, http.StatusForbidden, "forbidden")
	status, body = env.do(reviewer, http.MethodPost, "/api/v1/admin/rules/validations/run",
		map[string]string{"category": "sample", "algorithmVersion": samplecalc.AlgorithmVersion}, reviewerSession.CSRFToken, nil)
	expectError(t, status, body, http.StatusForbidden, "forbidden")
	status, body = env.do(reviewer, http.MethodPost, "/api/v1/admin/rules/does-not-exist/submit", nil, reviewerSession.CSRFToken, nil)
	expectError(t, status, body, http.StatusForbidden, "forbidden")

	// An admin without admin.rules.read is denied on reads as well.
	env.createUser(root, rootCSRF, "data-admin@example.test", "DataAdminPassw0rd-2026!", "数据管理员", []string{"data_admin"})
	dataAdmin, _ := env.userLogin("data-admin@example.test", "DataAdminPassw0rd-2026!", "admin")
	status, body = env.do(dataAdmin, http.MethodGet, "/api/v1/admin/rules", nil, "", nil)
	expectError(t, status, body, http.StatusForbidden, "forbidden")

	// Missing CSRF on a write is rejected before touching the service.
	status, body = env.do(root, http.MethodPost, "/api/v1/admin/rules",
		rulesSampleBody("1.0.0", "缺少 CSRF", map[string]any{}), "", nil)
	expectError(t, status, body, http.StatusForbidden, "csrf_invalid")

	// Unknown request fields (for example an attempted script upload) are rejected.
	withScript := rulesSampleBody("1.0.0", "脚本字段", map[string]any{})
	withScript["script"] = "return 1"
	withScript["executable"] = true
	status, body = env.do(root, http.MethodPost, "/api/v1/admin/rules", withScript, rootCSRF, nil)
	expectError(t, status, body, http.StatusBadRequest, "invalid_request")

	// Algorithms are code-owned and read-only; the list mirrors real constants.
	status, body = env.do(root, http.MethodGet, "/api/v1/admin/rules/algorithms", nil, "", nil)
	if status != http.StatusOK {
		t.Fatalf("list algorithms: %d %s", status, body)
	}
	algorithms := decode[algorithmPage](t, body)
	if algorithms.Total != 2 || len(algorithms.Items) != 2 {
		t.Fatalf("unexpected algorithms: %s", body)
	}
	byModule := map[string]algorithmJSON{}
	for _, item := range algorithms.Items {
		byModule[item.Module] = item
	}
	calendarAlgorithm, ok := byModule["calendar"]
	if !ok {
		t.Fatalf("calendar algorithm missing: %s", body)
	}
	if calendarAlgorithm.Code != "calendar" || calendarAlgorithm.Name != "历法基础" ||
		calendarAlgorithm.Version != calcore.AlgorithmVersion || calendarAlgorithm.Dependency != calcore.LibraryVersion ||
		calendarAlgorithm.RuleKey != "calendar.baseline" || calendarAlgorithm.SourceRef != "pkg/core/calendar" ||
		calendarAlgorithm.Status != "published" || calendarAlgorithm.CreatedBy != "system" || calendarAlgorithm.CreatedAt == "" ||
		calendarAlgorithm.ParametersConsumed {
		t.Fatalf("unexpected calendar algorithm: %+v", calendarAlgorithm)
	}
	sampleAlgorithm, ok := byModule["sample"]
	if !ok {
		t.Fatalf("sample algorithm missing: %s", body)
	}
	if sampleAlgorithm.Code != "sample" || sampleAlgorithm.Name != "工程验证样例" ||
		sampleAlgorithm.Version != samplecalc.AlgorithmVersion || sampleAlgorithm.Dependency != samplecalc.Formula ||
		sampleAlgorithm.RuleKey != "sample.formula" || sampleAlgorithm.SourceRef != "pkg/core/samplecalc" ||
		sampleAlgorithm.Status != "published" || sampleAlgorithm.CreatedBy != "system" || sampleAlgorithm.ParametersConsumed {
		t.Fatalf("unexpected sample algorithm: %+v", sampleAlgorithm)
	}

	// There is no write route for algorithm versions.
	status, body = env.do(root, http.MethodPost, "/api/v1/admin/rules/algorithms",
		map[string]any{"version": "9.9.9"}, rootCSRF, nil)
	expectError(t, status, body, http.StatusMethodNotAllowed, "method_not_allowed")
}

func TestRulesCreateValidationAndEdit(t *testing.T) {
	env := newTestEnv(t)
	root, rootCSRF := env.adminLogin()
	rootID := rulesAdminID(t, env, root)

	invalidCases := []struct {
		name   string
		mutate func(map[string]any)
	}{
		{"params array", func(b map[string]any) { b["params"] = []any{1, 2} }},
		{"params string", func(b map[string]any) { b["params"] = "not-an-object" }},
		{"params null", func(b map[string]any) { b["params"] = nil }},
		{"params oversized", func(b map[string]any) { b["params"] = map[string]any{"pad": strings.Repeat("x", 17*1024)} }},
		{"version not semver", func(b map[string]any) { b["version"] = "1.0" }},
		{"version leading zero", func(b map[string]any) { b["version"] = "01.0.0" }},
		{"ruleKey invalid", func(b map[string]any) { b["ruleKey"] = "Bad Key" }},
		{"module unknown", func(b map[string]any) { b["module"] = "astrology" }},
		{"algorithm mismatch", func(b map[string]any) { b["algorithmVersion"] = "9.9.9" }},
		{"name empty", func(b map[string]any) { b["name"] = "   " }},
		{"dataRefs empty element", func(b map[string]any) { b["dataRefs"] = []string{"hanzi", " "} }},
		{"affectedFields element too long", func(b map[string]any) { b["affectedFields"] = []string{strings.Repeat("f", 101)} }},
	}
	for _, tc := range invalidCases {
		body := rulesSampleBody("1.0.0", "校验用例 "+tc.name, map[string]any{"coefficient": 3})
		tc.mutate(body)
		status, raw := env.do(root, http.MethodPost, "/api/v1/admin/rules", body, rootCSRF, nil)
		expectError(t, status, raw, http.StatusUnprocessableEntity, "validation_failed")
	}
	status, raw := env.do(root, http.MethodGet, "/api/v1/admin/rules", nil, "", nil)
	if status != http.StatusOK {
		t.Fatalf("list after invalid creates: %d %s", status, raw)
	}
	if page := decode[rulePage](t, raw); page.Total != 0 || len(page.Items) != 0 {
		t.Fatalf("invalid creates must not persist rows: %s", raw)
	}

	// Valid draft.
	createdBody := rulesSampleBody("1.0.0", "工程验证样例规则", map[string]any{"coefficient": 3, "offset": 7})
	status, raw = env.do(root, http.MethodPost, "/api/v1/admin/rules", createdBody, rootCSRF, nil)
	if status != http.StatusCreated {
		t.Fatalf("create draft: %d %s", status, raw)
	}
	created := decode[ruleJSON](t, raw)
	if created.ID == "" || created.Status != "draft" || created.RuleKey != "sample.formula" ||
		created.Module != "sample" || created.Version != "1.0.0" ||
		created.AlgorithmVersion != samplecalc.AlgorithmVersion || created.Scope != "sample 模块工程验证" ||
		created.Description != "合成规则，仅用于 R1 规则版本链路测试" || created.ChangeNote != "创建合成规则 1.0.0" {
		t.Fatalf("unexpected created rule: %s", raw)
	}
	if created.Params["coefficient"] != float64(3) || created.Params["offset"] != float64(7) {
		t.Fatalf("params not returned as JSON object: %s", raw)
	}
	if len(created.DataRefs) != 1 || created.DataRefs[0] != "hanzi" || len(created.AffectedFields) != 2 ||
		created.AffectedFields[0] != "result" || created.AffectedFields[1] != "formula" {
		t.Fatalf("list fields wrong: %s", raw)
	}
	if created.CreatedBy != rootID || created.CreatedByEmail != "root@example.test" || created.CreatedAt == "" {
		t.Fatalf("creator metadata wrong: %s", raw)
	}
	if created.BasedOnID != nil || created.SubmittedBy != nil || created.SubmittedAt != nil ||
		created.ReviewedBy != nil || created.ReviewedAt != nil || created.PublishedBy != nil ||
		created.PublishedAt != nil || created.RetiredBy != nil || created.RetiredAt != nil {
		t.Fatalf("fresh draft must not carry lifecycle metadata: %s", raw)
	}

	// Duplicate ruleKey+version is a 409 conflict.
	status, raw = env.do(root, http.MethodPost, "/api/v1/admin/rules", createdBody, rootCSRF, nil)
	expectError(t, status, raw, http.StatusConflict, "conflict")

	// Detail and not-found.
	if got := rulesGetRule(t, env, root, created.ID); got.ID != created.ID {
		t.Fatalf("detail mismatch: %+v", got)
	}
	status, raw = env.do(root, http.MethodGet, "/api/v1/admin/rules/does-not-exist", nil, "", nil)
	expectError(t, status, raw, http.StatusNotFound, "not_found")

	// Draft edit: only supplied fields change, history fields stay untouched.
	patch := map[string]any{
		"name":           "工程验证样例规则（修订）",
		"params":         map[string]any{"coefficient": 9, "offset": 7},
		"dataRefs":       []string{"hanzi", "classics"},
		"affectedFields": []string{"result"},
		"changeNote":     "修订参数",
	}
	status, raw = env.do(root, http.MethodPatch, "/api/v1/admin/rules/"+created.ID, patch, rootCSRF, nil)
	if status != http.StatusOK {
		t.Fatalf("patch draft: %d %s", status, raw)
	}
	edited := decode[ruleJSON](t, raw)
	if edited.Name != "工程验证样例规则（修订）" || edited.Params["coefficient"] != float64(9) ||
		edited.Params["offset"] != float64(7) || edited.ChangeNote != "修订参数" ||
		len(edited.DataRefs) != 2 || edited.DataRefs[1] != "classics" || len(edited.AffectedFields) != 1 {
		t.Fatalf("patch not applied: %s", raw)
	}
	if edited.Status != "draft" || edited.Version != "1.0.0" || edited.Scope != "sample 模块工程验证" ||
		edited.CreatedAt != created.CreatedAt || edited.CreatedBy != rootID {
		t.Fatalf("patch changed immutable fields: %s", raw)
	}

	// Invalid patches.
	status, raw = env.do(root, http.MethodPatch, "/api/v1/admin/rules/"+created.ID,
		map[string]any{"params": []any{1, 2}}, rootCSRF, nil)
	expectError(t, status, raw, http.StatusUnprocessableEntity, "validation_failed")
	status, raw = env.do(root, http.MethodPatch, "/api/v1/admin/rules/"+created.ID,
		map[string]any{"script": "evil()"}, rootCSRF, nil)
	expectError(t, status, raw, http.StatusBadRequest, "invalid_request")
	status, raw = env.do(root, http.MethodPatch, "/api/v1/admin/rules/"+created.ID,
		map[string]any{}, rootCSRF, nil)
	expectError(t, status, raw, http.StatusUnprocessableEntity, "validation_failed")
	status, raw = env.do(root, http.MethodPatch, "/api/v1/admin/rules/does-not-exist",
		map[string]any{"name": "x"}, rootCSRF, nil)
	expectError(t, status, raw, http.StatusNotFound, "not_found")

	// List filters and pagination.
	status, raw = env.do(root, http.MethodGet, "/api/v1/admin/rules?module=sample&status=draft&query=1.0.0&limit=10", nil, "", nil)
	if status != http.StatusOK {
		t.Fatalf("filtered list: %d %s", status, raw)
	}
	filtered := decode[rulePage](t, raw)
	if filtered.Total != 1 || len(filtered.Items) != 1 || filtered.Items[0].ID != created.ID {
		t.Fatalf("filtered list wrong: %s", raw)
	}
	status, raw = env.do(root, http.MethodGet, "/api/v1/admin/rules?module=calendar", nil, "", nil)
	if page := decode[rulePage](t, raw); status != http.StatusOK || page.Total != 0 || len(page.Items) != 0 {
		t.Fatalf("calendar filter should be empty: %d %s", status, raw)
	}
	status, raw = env.do(root, http.MethodGet, "/api/v1/admin/rules?limit=1&offset=1", nil, "", nil)
	if page := decode[rulePage](t, raw); status != http.StatusOK || page.Total != 1 || len(page.Items) != 0 {
		t.Fatalf("pagination wrong: %d %s", status, raw)
	}
	for _, path := range []string{
		"/api/v1/admin/rules?module=bad", "/api/v1/admin/rules?status=approved",
		"/api/v1/admin/rules?limit=0", "/api/v1/admin/rules?limit=101", "/api/v1/admin/rules?offset=-1",
	} {
		status, raw = env.do(root, http.MethodGet, path, nil, "", nil)
		if status != http.StatusBadRequest && status != http.StatusUnprocessableEntity {
			t.Fatalf("GET %s: expected 400/422, got %d %s", path, status, raw)
		}
	}

	// Submit -> in_review; in_review is no longer editable or submittable.
	submitted := rulesSubmit(t, env, root, rootCSRF, created.ID)
	if submitted.Status != "in_review" || submitted.SubmittedBy == nil || *submitted.SubmittedBy != rootID ||
		submitted.SubmittedByEmail != "root@example.test" || submitted.SubmittedAt == nil {
		t.Fatalf("unexpected submitted rule: %+v", submitted)
	}
	status, raw = env.do(root, http.MethodPatch, "/api/v1/admin/rules/"+created.ID,
		map[string]any{"name": "审核中不可编辑"}, rootCSRF, nil)
	expectError(t, status, raw, http.StatusConflict, "conflict")
	status, raw = env.do(root, http.MethodPost, "/api/v1/admin/rules/"+created.ID+"/submit", nil, rootCSRF, nil)
	expectError(t, status, raw, http.StatusConflict, "conflict")
}

func TestRulesListByRuleKeyAndVersionSiblings(t *testing.T) {
	env := newTestEnv(t)
	root, rootCSRF := env.adminLogin()
	v100 := rulesCreate(t, env, root, rootCSRF, rulesSampleBody("1.0.0", "版本列表规则 1.0.0", map[string]any{"coefficient": 3}))
	v101 := rulesCreate(t, env, root, rootCSRF, rulesSampleBody("1.0.1", "版本列表规则 1.0.1", map[string]any{"coefficient": 4}))
	calendar := rulesCreate(t, env, root, rootCSRF, rulesCalendarBody("1.0.0"))

	// ruleKey is an exact filter and combines with the other list filters.
	status, raw := env.do(root, http.MethodGet, "/api/v1/admin/rules?ruleKey=sample.formula&limit=10", nil, "", nil)
	if status != http.StatusOK {
		t.Fatalf("ruleKey list: %d %s", status, raw)
	}
	byKey := decode[rulePage](t, raw)
	if byKey.Total != 2 || len(byKey.Items) != 2 {
		t.Fatalf("ruleKey list wrong: %s", raw)
	}
	seen := map[string]bool{}
	for _, item := range byKey.Items {
		if item.RuleKey != "sample.formula" {
			t.Fatalf("ruleKey list returned %q", item.RuleKey)
		}
		seen[item.ID] = true
	}
	if !seen[v100.ID] || !seen[v101.ID] {
		t.Fatalf("ruleKey list missing a sample.formula version: %s", raw)
	}
	status, raw = env.do(root, http.MethodGet, "/api/v1/admin/rules?ruleKey=calendar.baseline&limit=10", nil, "", nil)
	if page := decode[rulePage](t, raw); status != http.StatusOK || page.Total != 1 || len(page.Items) != 1 || page.Items[0].ID != calendar.ID {
		t.Fatalf("ruleKey calendar list wrong: %d %s", status, raw)
	}
	status, raw = env.do(root, http.MethodGet, "/api/v1/admin/rules?ruleKey=sample.formula&query=1.0.1&limit=10", nil, "", nil)
	if page := decode[rulePage](t, raw); status != http.StatusOK || page.Total != 1 || len(page.Items) != 1 || page.Items[0].ID != v101.ID {
		t.Fatalf("ruleKey combined with query wrong: %d %s", status, raw)
	}
	status, raw = env.do(root, http.MethodGet, "/api/v1/admin/rules?ruleKey=Bad%20Key", nil, "", nil)
	expectError(t, status, raw, http.StatusUnprocessableEntity, "validation_failed")

	// The sibling endpoint returns every version of the requested rule's key,
	// including versions that are not in the current page, and nothing else.
	status, raw = env.do(root, http.MethodGet, "/api/v1/admin/rules/"+v100.ID+"/versions", nil, "", nil)
	if status != http.StatusOK {
		t.Fatalf("rule siblings: %d %s", status, raw)
	}
	siblings := decode[rulePage](t, raw)
	if siblings.Total != 2 || len(siblings.Items) != 2 {
		t.Fatalf("rule siblings wrong: %s", raw)
	}
	siblingIDs := map[string]bool{}
	for _, item := range siblings.Items {
		if item.RuleKey != "sample.formula" {
			t.Fatalf("rule siblings returned %q", item.RuleKey)
		}
		siblingIDs[item.ID] = true
	}
	if !siblingIDs[v100.ID] || !siblingIDs[v101.ID] || siblingIDs[calendar.ID] {
		t.Fatalf("rule siblings mismatch: %s", raw)
	}
	status, raw = env.do(root, http.MethodGet, "/api/v1/admin/rules/does-not-exist/versions", nil, "", nil)
	expectError(t, status, raw, http.StatusNotFound, "not_found")
	status, raw = env.do(newClient(t), http.MethodGet, "/api/v1/admin/rules/"+v100.ID+"/versions", nil, "", nil)
	expectError(t, status, raw, http.StatusUnauthorized, "unauthenticated")
}

func TestRulesSelfReviewAndPublishGate(t *testing.T) {
	env := newTestEnv(t)
	root, rootCSRF := env.adminLogin()
	rootID := rulesAdminID(t, env, root)
	second, secondCSRF, secondID := rulesSecondAdmin(t, env, root, rootCSRF)
	third, thirdCSRF, thirdID := rulesThirdAdmin(t, env, root, rootCSRF)

	rule1 := rulesCreate(t, env, root, rootCSRF, rulesSampleBody("1.0.0", "待审批规则一", map[string]any{"coefficient": 3, "offset": 7}))
	rulesSubmit(t, env, root, rootCSRF, rule1.ID)

	// The creator/submitter can never review, even before the gate is consulted.
	status, raw := env.do(root, http.MethodPost, "/api/v1/admin/rules/"+rule1.ID+"/review",
		map[string]string{"decision": "approve", "note": "自审"}, rootCSRF, nil)
	expectError(t, status, raw, http.StatusForbidden, "forbidden")

	// Another admin without a validation run gets the 409 gate with details.
	status, raw = env.do(second, http.MethodPost, "/api/v1/admin/rules/"+rule1.ID+"/review",
		map[string]string{"decision": "approve", "note": "先行审批"}, secondCSRF, nil)
	gate := rulesDecodeError(t, status, raw, http.StatusConflict, "validation_required")
	if gate.Error.Details["category"] != "sample" || gate.Error.Details["algorithmVersion"] != samplecalc.AlgorithmVersion ||
		gate.Error.Details["reason"] != "missing" || gate.Error.Details["requiredStatus"] != "passed" ||
		gate.Error.Details["runEndpoint"] != "/api/v1/admin/rules/validations/run" {
		t.Fatalf("unexpected gate details: %s", raw)
	}
	if gate.Error.Details["latestRunId"] != nil || gate.Error.Details["latestRunStatus"] != nil || gate.Error.Details["latestRunAt"] != nil {
		t.Fatalf("missing-run gate must not report a latest run: %s", raw)
	}
	if _, ok := gate.Error.Details["submittedAt"].(string); !ok {
		t.Fatalf("gate details must include submittedAt: %s", raw)
	}
	if msg, _ := gate.Error.Details["message"].(string); msg == "" {
		t.Fatalf("gate details must include a message: %s", raw)
	}

	// A passing run created after submission unlocks the gate.
	firstRun := rulesRunValidation(t, env, root, rootCSRF, "sample", samplecalc.AlgorithmVersion)
	if firstRun.Status != "passed" || firstRun.Total != 3 || firstRun.Passed != 3 || firstRun.Failed != 0 {
		t.Fatalf("sample validation should pass: %+v", firstRun)
	}
	published := rulesReviewOK(t, env, second, secondCSRF, rule1.ID, "approve", "验证通过后发布")
	if published.Status != "published" || published.PublishedBy == nil || *published.PublishedBy != secondID ||
		published.ReviewedBy == nil || *published.ReviewedBy != secondID || published.CreatedBy != rootID ||
		published.PublishedAt == nil || published.ReviewedAt == nil || published.ReviewNote != "验证通过后发布" {
		t.Fatalf("unexpected published rule: %+v", published)
	}

	// Second rule: root creates, the second admin submits. Both are barred from
	// reviewing it; a stale passing run also blocks publication.
	rule2 := rulesCreate(t, env, root, rootCSRF, rulesSampleBody("1.0.1", "待审批规则二", map[string]any{"coefficient": 4, "offset": 7}))
	status, raw = env.do(second, http.MethodPost, "/api/v1/admin/rules/"+rule2.ID+"/submit", nil, secondCSRF, nil)
	if status != http.StatusOK {
		t.Fatalf("second admin submit: %d %s", status, raw)
	}
	submittedRule2 := decode[ruleJSON](t, raw)
	if submittedRule2.SubmittedBy == nil || *submittedRule2.SubmittedBy != secondID || submittedRule2.SubmittedAt == nil {
		t.Fatalf("unexpected submitter snapshot: %+v", submittedRule2)
	}

	// Submitter self-review is forbidden.
	status, raw = env.do(second, http.MethodPost, "/api/v1/admin/rules/"+rule2.ID+"/review",
		map[string]string{"decision": "approve", "note": "提交人自审"}, secondCSRF, nil)
	expectError(t, status, raw, http.StatusForbidden, "forbidden")
	// Creator self-review is forbidden.
	status, raw = env.do(root, http.MethodPost, "/api/v1/admin/rules/"+rule2.ID+"/review",
		map[string]string{"decision": "approve", "note": "创建人自审"}, rootCSRF, nil)
	expectError(t, status, raw, http.StatusForbidden, "forbidden")

	// The only passing run predates rule2's submission -> stale, blocks publish.
	// The third admin is neither the creator nor the submitter, so the gate is
	// actually reached instead of failing on self-review.
	status, raw = env.do(third, http.MethodPost, "/api/v1/admin/rules/"+rule2.ID+"/review",
		map[string]string{"decision": "approve", "note": "使用旧验证"}, thirdCSRF, nil)
	gate = rulesDecodeError(t, status, raw, http.StatusConflict, "validation_required")
	if gate.Error.Details["reason"] != "stale" || gate.Error.Details["latestRunStatus"] != "passed" ||
		gate.Error.Details["latestRunId"] != firstRun.ID {
		t.Fatalf("stale gate details wrong: %s", raw)
	}
	if got := rulesGetRule(t, env, root, rule2.ID); got.Status != "in_review" {
		t.Fatalf("stale gate must not publish: %+v", got)
	}

	// Re-run after submission, then publish: rule1 is auto-retired.
	secondRun := rulesRunValidation(t, env, root, rootCSRF, "sample", samplecalc.AlgorithmVersion)
	if secondRun.Status != "passed" {
		t.Fatalf("second validation run should pass: %+v", secondRun)
	}
	published2 := rulesReviewOK(t, env, third, thirdCSRF, rule2.ID, "approve", "重新验证通过")
	if published2.Status != "published" || published2.Version != "1.0.1" || published2.ReviewedBy == nil || *published2.ReviewedBy != thirdID {
		t.Fatalf("rule2 not published: %+v", published2)
	}
	retired1 := rulesGetRule(t, env, root, rule1.ID)
	if retired1.Status != "retired" || retired1.RetiredBy == nil || *retired1.RetiredBy != thirdID ||
		retired1.RetiredAt == nil || !strings.Contains(retired1.RetireNote, "自动停用") {
		t.Fatalf("rule1 should be auto-retired: %+v", retired1)
	}
	status, raw = env.do(root, http.MethodGet, "/api/v1/admin/rules?module=sample&status=published&limit=10", nil, "", nil)
	if status != http.StatusOK {
		t.Fatalf("list published: %d %s", status, raw)
	}
	if page := decode[rulePage](t, raw); page.Total != 1 || len(page.Items) != 1 || page.Items[0].ID != rule2.ID {
		t.Fatalf("exactly one published version expected: %s", raw)
	}

	// Reviewing a non in_review version is a state conflict.
	status, raw = env.do(second, http.MethodPost, "/api/v1/admin/rules/"+rule1.ID+"/review",
		map[string]string{"decision": "approve", "note": "已停用"}, secondCSRF, nil)
	expectError(t, status, raw, http.StatusConflict, "conflict")
}

func TestRulesValidationCenter(t *testing.T) {
	env := newTestEnv(t)
	root, rootCSRF := env.adminLogin()
	rootID := rulesAdminID(t, env, root)

	status, raw := env.do(root, http.MethodGet, "/api/v1/admin/rules/validations", nil, "", nil)
	if status != http.StatusOK {
		t.Fatalf("list categories: %d %s", status, raw)
	}
	categories := decode[categoryPage](t, raw)
	wantOrder := []string{"calendar", "sample", "bazi", "ziwei", "astrology", "naming", "compatibility", "daily"}
	if categories.Total != 8 || len(categories.Items) != 8 {
		t.Fatalf("expected 8 categories: %s", raw)
	}
	for index, item := range categories.Items {
		if item.Category != wantOrder[index] {
			t.Fatalf("category[%d] = %q, want %q", index, item.Category, wantOrder[index])
		}
		available := index < 2
		if item.Available != available {
			t.Fatalf("category %s available=%v", item.Category, item.Available)
		}
		if item.LatestRun != nil {
			t.Fatalf("category %s should have no run yet", item.Category)
		}
		if available {
			wantVersion := calcore.AlgorithmVersion
			if item.Category == "sample" {
				wantVersion = samplecalc.AlgorithmVersion
			}
			if item.Status != "available" || item.AlgorithmVersion != wantVersion || item.Description == "" {
				t.Fatalf("available category incomplete: %+v", item)
			}
		} else if item.Status != "planned" || item.AlgorithmVersion != "" || item.Description == "" {
			t.Fatalf("planned category incomplete: %+v", item)
		}
	}

	// Real calendar golden run.
	calendarRun := rulesRunValidation(t, env, root, rootCSRF, "calendar", calcore.AlgorithmVersion)
	if calendarRun.Status != "passed" || calendarRun.Total != 9 || calendarRun.Passed != 9 || calendarRun.Failed != 0 ||
		len(calendarRun.Results) != 9 {
		t.Fatalf("unexpected calendar run: %+v", calendarRun)
	}
	if calendarRun.Category != "calendar" || calendarRun.AlgorithmVersion != calcore.AlgorithmVersion ||
		calendarRun.RunBy != rootID || calendarRun.RunByEmail != "root@example.test" ||
		calendarRun.CreatedAt == "" || calendarRun.DurationMs < 0 {
		t.Fatalf("calendar run metadata wrong: %+v", calendarRun)
	}
	calendarCases := map[string]caseJSON{}
	for _, item := range calendarRun.Results {
		calendarCases[item.CaseID] = item
		if !item.Passed || len(item.Differences) != 0 || len(item.Expected) == 0 || len(item.Actual) == 0 {
			t.Fatalf("calendar case %s unexpected: %+v", item.CaseID, item)
		}
	}
	for _, id := range []string{"C-01", "C-02", "C-03", "C-04", "C-05", "C-06", "C-07", "C-08", "C-09"} {
		if _, ok := calendarCases[id]; !ok {
			t.Fatalf("calendar case %s missing", id)
		}
	}
	c01 := calendarCases["C-01"]
	rulesMapString(t, c01.Actual, "utc", "2024-02-10T00:30:00Z")
	rulesMapString(t, c01.Expected, "utc", "2024-02-10T00:30:00Z")
	rulesMapString(t, c01.Actual, "localTime", "08:30:00")
	rulesMapNumber(t, c01.Actual, "offsetSeconds", 28800)
	rulesMapBool(t, c01.Actual, "dst", false)
	rulesMapNumber(t, c01.Actual, "lunarYear", 2024)
	rulesMapNumber(t, c01.Actual, "lunarMonth", 1)
	rulesMapNumber(t, c01.Actual, "lunarDay", 1)
	rulesMapBool(t, c01.Actual, "lunarLeapMonth", false)
	rulesMapString(t, c01.Actual, "yearPillar", "甲辰")
	rulesMapString(t, c01.Actual, "monthPillar", "丙寅")
	rulesMapString(t, c01.Actual, "dayPillar", "甲辰")
	rulesMapBool(t, c01.Actual, "hourPillarPresent", true)
	rulesMapString(t, c01.Actual, "provenanceAlgorithmVersion", calcore.AlgorithmVersion)
	rulesMapString(t, c01.Actual, "provenanceCalendarLibrary", calcore.LibraryVersion)
	rulesMapString(t, c01.Actual, "provenanceSolarTermZone", "UTC+08:00")

	c03 := calendarCases["C-03"]
	rulesMapString(t, c03.Actual, "lichunInstantUtc", "2024-02-04T08:27:07Z")
	rulesMapString(t, c03.Expected, "lichunInstantUtc", "2024-02-04T08:27:07Z")
	rulesMapString(t, c03.Actual, "shanghaiLocalDate", "2024-02-04")
	rulesMapString(t, c03.Actual, "honoluluLocalDate", "2024-02-03")
	rulesMapString(t, c03.Actual, "shanghaiTermOnDate", "立春")
	rulesMapString(t, c03.Actual, "honoluluTermOnDate", "立春")

	c04 := calendarCases["C-04"]
	rulesMapBool(t, c04.Actual, "rejected", true)
	rulesMapString(t, c04.Actual, "errorContains", "不存在")
	c05 := calendarCases["C-05"]
	rulesMapBool(t, c05.Actual, "rejected", true)
	rulesMapString(t, c05.Actual, "errorContains", "两个可能时刻")
	c06 := calendarCases["C-06"]
	rulesMapBool(t, c06.Actual, "instantGenerated", false)
	rulesMapBool(t, c06.Actual, "hourPillarGenerated", false)
	rulesMapBool(t, c06.Actual, "hasWarning", true)
	rulesMapBool(t, c06.Actual, "unknownWithClockRejected", true)
	c07 := calendarCases["C-07"]
	rulesMapNumber(t, c07.Actual, "lunarYear", 1986)
	rulesMapNumber(t, c07.Actual, "lunarMonth", 4)
	rulesMapNumber(t, c07.Actual, "lunarDay", 21)
	rulesMapString(t, c07.Actual, "yearPillar", "丙寅")
	rulesMapString(t, c07.Actual, "dayPillar", "癸酉")
	c08 := calendarCases["C-08"]
	rulesMapString(t, c08.Actual, "utc", "2024-07-01T16:00:00Z")
	rulesMapNumber(t, c08.Actual, "offsetSeconds", -14400)
	rulesMapBool(t, c08.Actual, "dst", true)
	c09 := calendarCases["C-09"]
	rulesMapString(t, c09.Actual, "winterSolsticeUtc", "2024-12-21T09:20:35Z")
	rulesMapString(t, c09.Actual, "shanghaiTerm", "冬至")
	rulesMapString(t, c09.Actual, "shanghaiLocalDateTime", "2024-12-21T17:20:35+08:00")
	rulesMapString(t, c09.Actual, "honoluluTerm", "冬至")
	rulesMapString(t, c09.Actual, "honoluluLocalDateTime", "2024-12-20T23:20:35-10:00")

	// Real sample golden run with digests and determinism.
	sampleRun := rulesRunValidation(t, env, root, rootCSRF, "sample", samplecalc.AlgorithmVersion)
	if sampleRun.Status != "passed" || sampleRun.Total != 3 || sampleRun.Passed != 3 || sampleRun.Failed != 0 ||
		len(sampleRun.Results) != 3 {
		t.Fatalf("unexpected sample run: %+v", sampleRun)
	}
	sampleCases := map[string]caseJSON{}
	for _, item := range sampleRun.Results {
		sampleCases[item.CaseID] = item
		if !item.Passed || len(item.Differences) != 0 {
			t.Fatalf("sample case %s unexpected: %+v", item.CaseID, item)
		}
	}
	wantSample := map[string]struct {
		result int
		digest string
	}{
		"S-01": {7, "c3b495f2025c8f4caa2afcd7486c2aa96c3a6e9d77f1e2a256f3aea470471b99"},
		"S-02": {133, "57a542825768c775f3e7f6d97dffff0d0d072dcd82806e9287f55acdc0d3b0f7"},
		"S-03": {-2, "a58082e37c2c2ccb67f7867dd833fc32818fde46d6078c98f858be29a21ae4fe"},
	}
	for id, want := range wantSample {
		item, ok := sampleCases[id]
		if !ok {
			t.Fatalf("sample case %s missing", id)
		}
		rulesMapNumber(t, item.Actual, "result", float64(want.result))
		rulesMapNumber(t, item.Expected, "result", float64(want.result))
		rulesMapString(t, item.Actual, "inputDigest", want.digest)
		rulesMapString(t, item.Expected, "inputDigest", want.digest)
		rulesMapString(t, item.Actual, "formula", samplecalc.Formula)
		rulesMapString(t, item.Actual, "algorithmVersion", samplecalc.AlgorithmVersion)
		rulesMapString(t, item.Actual, "ruleVersion", samplecalc.RuleVersion)
		rulesMapNumber(t, item.Actual, "digestHexLength", 64)
		rulesMapBool(t, item.Actual, "deterministic", true)
		rulesMapBool(t, item.Actual, "algorithmVersionMatchesCode", true)
	}

	// Rejected run requests.
	badRuns := []struct {
		name, category, version string
	}{
		{"planned category", "bazi", "0.1.0"},
		{"unknown category", "unknown", "0.1.0"},
		{"mismatched algorithm version", "calendar", "9.9.9"},
		{"empty algorithm version", "sample", ""},
	}
	for _, tc := range badRuns {
		status, raw = env.do(root, http.MethodPost, "/api/v1/admin/rules/validations/run",
			map[string]string{"category": tc.category, "algorithmVersion": tc.version}, rootCSRF, nil)
		if status != http.StatusUnprocessableEntity {
			t.Fatalf("%s: expected 422, got %d %s", tc.name, status, raw)
		}
		expectError(t, status, raw, http.StatusUnprocessableEntity, "validation_failed")
	}
	status, raw = env.do(root, http.MethodPost, "/api/v1/admin/rules/validations/run",
		map[string]any{"category": "sample", "algorithmVersion": samplecalc.AlgorithmVersion, "script": "evil()"}, rootCSRF, nil)
	expectError(t, status, raw, http.StatusBadRequest, "invalid_request")

	// Category list now carries the latest run summaries.
	status, raw = env.do(root, http.MethodGet, "/api/v1/admin/rules/validations", nil, "", nil)
	if status != http.StatusOK {
		t.Fatalf("categories after runs: %d %s", status, raw)
	}
	after := decode[categoryPage](t, raw)
	byCategory := map[string]categoryJSON{}
	for _, item := range after.Items {
		byCategory[item.Category] = item
	}
	calendarCategory := byCategory["calendar"]
	if calendarCategory.LatestRun == nil || calendarCategory.LatestRun.ID != calendarRun.ID ||
		calendarCategory.LatestRun.Status != "passed" || calendarCategory.LatestRun.Total != 9 {
		t.Fatalf("calendar latestRun wrong: %+v", calendarCategory.LatestRun)
	}
	sampleCategory := byCategory["sample"]
	if sampleCategory.LatestRun == nil || sampleCategory.LatestRun.ID != sampleRun.ID ||
		sampleCategory.LatestRun.Status != "passed" || sampleCategory.LatestRun.Total != 3 {
		t.Fatalf("sample latestRun wrong: %+v", sampleCategory.LatestRun)
	}
	if byCategory["bazi"].LatestRun != nil {
		t.Fatalf("planned category must not have runs: %+v", byCategory["bazi"].LatestRun)
	}

	// Run history is persisted with expected/actual summaries, newest first.
	status, raw = env.do(root, http.MethodGet, "/api/v1/admin/rules/validations/runs?limit=10", nil, "", nil)
	if status != http.StatusOK {
		t.Fatalf("list runs: %d %s", status, raw)
	}
	history := decode[runPage](t, raw)
	if history.Total != 2 || len(history.Items) != 2 {
		t.Fatalf("expected 2 runs: %s", raw)
	}
	if history.Items[0].ID != sampleRun.ID || history.Items[1].ID != calendarRun.ID {
		t.Fatalf("run history not newest first: %s", raw)
	}
	if len(history.Items[0].Results) != 3 || len(history.Items[1].Results) != 9 {
		t.Fatalf("persisted results missing: %s", raw)
	}
	firstSample := history.Items[0].Results[0]
	if firstSample.CaseID != "S-01" || firstSample.Actual["result"] != float64(7) ||
		firstSample.Expected["inputDigest"] != "c3b495f2025c8f4caa2afcd7486c2aa96c3a6e9d77f1e2a256f3aea470471b99" {
		t.Fatalf("persisted sample result wrong: %+v", firstSample)
	}

	status, raw = env.do(root, http.MethodGet, "/api/v1/admin/rules/validations/runs?category=calendar&limit=10", nil, "", nil)
	if page := decode[runPage](t, raw); status != http.StatusOK || page.Total != 1 || len(page.Items) != 1 || page.Items[0].ID != calendarRun.ID {
		t.Fatalf("category filter wrong: %d %s", status, raw)
	}
	status, raw = env.do(root, http.MethodGet, "/api/v1/admin/rules/validations/runs?category=bazi", nil, "", nil)
	if page := decode[runPage](t, raw); status != http.StatusOK || page.Total != 0 || len(page.Items) != 0 {
		t.Fatalf("planned category filter should be empty: %d %s", status, raw)
	}
	status, raw = env.do(root, http.MethodGet, "/api/v1/admin/rules/validations/runs?limit=1&offset=1", nil, "", nil)
	if page := decode[runPage](t, raw); status != http.StatusOK || page.Total != 2 || len(page.Items) != 1 || page.Items[0].ID != calendarRun.ID {
		t.Fatalf("runs pagination wrong: %d %s", status, raw)
	}
	status, raw = env.do(root, http.MethodGet, "/api/v1/admin/rules/validations/runs?category=unknown", nil, "", nil)
	expectError(t, status, raw, http.StatusUnprocessableEntity, "validation_failed")
	status, raw = env.do(root, http.MethodGet, "/api/v1/admin/rules/validations/runs?limit=0", nil, "", nil)
	expectError(t, status, raw, http.StatusBadRequest, "invalid_request")

	// Real persisted rows and audits.
	if got := rulesCount(t, env, "SELECT COUNT(*) FROM validation_runs"); got != 2 {
		t.Fatalf("validation_runs rows = %d, want 2", got)
	}
	if got := rulesCount(t, env, "SELECT COUNT(*) FROM audit_logs WHERE action = 'validation.run'"); got != 2 {
		t.Fatalf("validation.run audit rows = %d, want 2", got)
	}
}

func TestRulesImpactCounts(t *testing.T) {
	env := newTestEnv(t)
	root, rootCSRF := env.adminLogin()
	member, memberSession := rulesMember(t, env, root, rootCSRF)

	// Two real sample calculations through the public user API.
	for index, value := range []int{5, 9} {
		status, raw := env.do(member, http.MethodPost, "/api/v1/sample-calculations",
			map[string]any{"value": value, "note": "规则影响统计取样"}, memberSession.CSRFToken, nil)
		if status != http.StatusCreated {
			t.Fatalf("create sample calculation %d: %d %s", index, status, raw)
		}
	}
	sampleTotal := rulesCount(t, env, "SELECT COUNT(*) FROM sample_calculations")
	sampleVersionCount := rulesCount(t, env, "SELECT COUNT(*) FROM sample_calculations WHERE rule_version = ?", samplecalc.RuleVersion)
	if sampleTotal != 2 || sampleVersionCount != 2 {
		t.Fatalf("sample calculation fixtures: total=%d version=%d", sampleTotal, sampleVersionCount)
	}

	ruleV100 := rulesCreate(t, env, root, rootCSRF, rulesSampleBody("1.0.0", "影响分析规则 1.0.0", map[string]any{"coefficient": 3, "offset": 7}))
	impact := rulesImpact(t, env, root, ruleV100.ID)
	if impact.RuleID != ruleV100.ID || impact.RuleKey != "sample.formula" || impact.Version != "1.0.0" ||
		impact.Module != "sample" || impact.Status != "draft" {
		t.Fatalf("impact identity wrong: %+v", impact)
	}
	if impact.AutoRecompute || impact.Note == "" {
		t.Fatalf("impact must be read-only with a note: %+v", impact)
	}
	if len(impact.AffectedFields) != 2 || impact.AffectedFields[0] != "result" || impact.AffectedFields[1] != "formula" {
		t.Fatalf("impact affectedFields wrong: %+v", impact.AffectedFields)
	}
	if len(impact.DataRefs) != 1 || impact.DataRefs[0] != "hanzi" {
		t.Fatalf("impact dataRefs wrong: %+v", impact.DataRefs)
	}
	if !impact.History.VersionTracked || impact.History.RecordCount != sampleTotal ||
		impact.History.VersionReferences == nil || *impact.History.VersionReferences != sampleVersionCount ||
		impact.History.RuleKeyReferences == nil || *impact.History.RuleKeyReferences != sampleVersionCount ||
		impact.History.Note == "" {
		t.Fatalf("sample impact history wrong: %+v", impact.History)
	}
	if impact.CurrentPublished != nil {
		t.Fatalf("no published version expected yet: %+v", impact.CurrentPublished)
	}
	if len(impact.AffectedProfileFields) != 0 {
		t.Fatalf("sample impact must not claim profile fields: %+v", impact.AffectedProfileFields)
	}

	// A newer version has zero direct references but the same ruleKey aggregate;
	// both counts are computed from the real sample_calculations rows.
	ruleV101 := rulesCreate(t, env, root, rootCSRF, rulesSampleBody("1.0.1", "影响分析规则 1.0.1", map[string]any{"coefficient": 9, "offset": 7}))
	impactNew := rulesImpact(t, env, root, ruleV101.ID)
	if impactNew.History.VersionReferences == nil || *impactNew.History.VersionReferences != 0 ||
		impactNew.History.RuleKeyReferences == nil || *impactNew.History.RuleKeyReferences != sampleTotal ||
		impactNew.History.RecordCount != sampleTotal {
		t.Fatalf("new-version impact history wrong: %+v", impactNew.History)
	}

	// A real profile creates one birth_infos row with a persisted calendar
	// snapshot; calendar impact reports real version and rule-key attribution.
	status, raw := env.do(member, http.MethodPost, "/api/v1/profiles", rulesProfileBody(), memberSession.CSRFToken, nil)
	if status != http.StatusCreated {
		t.Fatalf("create profile for calendar impact: %d %s", status, raw)
	}
	birthTotal := rulesCount(t, env, "SELECT COUNT(*) FROM birth_infos")
	if birthTotal != 1 {
		t.Fatalf("birth_infos rows = %d, want 1", birthTotal)
	}
	calendarRule := rulesCreate(t, env, root, rootCSRF, rulesCalendarBody("1.0.0"))
	calendarImpact := rulesImpact(t, env, root, calendarRule.ID)
	if calendarImpact.RuleKey != "calendar.baseline" || calendarImpact.Module != "calendar" || calendarImpact.Version != "1.0.0" {
		t.Fatalf("calendar impact identity wrong: %+v", calendarImpact)
	}
	if calendarImpact.AutoRecompute || !strings.Contains(calendarImpact.Note, "只读") {
		t.Fatalf("calendar impact note/read-only wrong: %+v", calendarImpact)
	}
	if !calendarImpact.History.VersionTracked ||
		calendarImpact.History.VersionReferences == nil || *calendarImpact.History.VersionReferences != 1 ||
		calendarImpact.History.RuleKeyReferences == nil || *calendarImpact.History.RuleKeyReferences != 1 {
		t.Fatalf("calendar impact must attribute persisted snapshots to the baseline rule: %+v", calendarImpact.History)
	}
	if calendarImpact.History.RecordCount != birthTotal {
		t.Fatalf("calendar impact recordCount = %d, want real birth_infos total %d", calendarImpact.History.RecordCount, birthTotal)
	}
	var storedRuleKey, storedRuleVersion, storedAlgorithmVersion string
	if err := env.db.QueryRow(`SELECT calendar_rule_key, calendar_rule_version, calendar_algorithm_version
		FROM birth_infos ORDER BY created_at DESC, id DESC LIMIT 1`).
		Scan(&storedRuleKey, &storedRuleVersion, &storedAlgorithmVersion); err != nil {
		t.Fatalf("read persisted birth calendar versions: %v", err)
	}
	if storedRuleKey != "calendar.baseline" || storedRuleVersion != "1.0.0" || storedAlgorithmVersion != "0.1.0" {
		t.Fatalf("persisted birth calendar versions = %q/%q/%q", storedRuleKey, storedRuleVersion, storedAlgorithmVersion)
	}
	if calendarImpact.History.Note == "" || len(calendarImpact.AffectedProfileFields) == 0 {
		t.Fatalf("calendar impact explanation missing: %+v", calendarImpact)
	}
	if calendarImpact.CurrentPublished != nil {
		t.Fatalf("no published calendar version expected: %+v", calendarImpact.CurrentPublished)
	}

	status, raw = env.do(root, http.MethodGet, "/api/v1/admin/rules/does-not-exist/impact", nil, "", nil)
	expectError(t, status, raw, http.StatusNotFound, "not_found")
}

func TestRulesRollbackPublishRetireLifecycle(t *testing.T) {
	env := newTestEnv(t)
	root, rootCSRF := env.adminLogin()
	rootID := rulesAdminID(t, env, root)
	second, secondCSRF, secondID := rulesSecondAdmin(t, env, root, rootCSRF)

	// Publish 1.0.0 then 1.0.1; the first is auto-retired.
	v100 := rulesCreate(t, env, root, rootCSRF, rulesSampleBody("1.0.0", "工程验证样例规则", map[string]any{"coefficient": 3, "offset": 7}))
	rulesSubmit(t, env, root, rootCSRF, v100.ID)
	rulesRunValidation(t, env, root, rootCSRF, "sample", samplecalc.AlgorithmVersion)
	v100Published := rulesReviewOK(t, env, second, secondCSRF, v100.ID, "approve", "首版验证通过")
	if v100Published.Status != "published" {
		t.Fatalf("1.0.0 not published: %+v", v100Published)
	}
	v101 := rulesCreate(t, env, root, rootCSRF, rulesSampleBody("1.0.1", "工程验证样例规则", map[string]any{"coefficient": 9, "offset": 7}))
	rulesSubmit(t, env, root, rootCSRF, v101.ID)
	rulesRunValidation(t, env, root, rootCSRF, "sample", samplecalc.AlgorithmVersion)
	v101Published := rulesReviewOK(t, env, second, secondCSRF, v101.ID, "approve", "1.0.1 验证通过")
	if v101Published.Status != "published" {
		t.Fatalf("1.0.1 not published: %+v", v101Published)
	}
	v100Retired := rulesGetRule(t, env, root, v100.ID)
	if v100Retired.Status != "retired" || v100Retired.RetiredBy == nil || *v100Retired.RetiredBy != secondID ||
		v100Retired.RetiredAt == nil || !strings.Contains(v100Retired.RetireNote, "自动停用") {
		t.Fatalf("1.0.0 not auto-retired: %+v", v100Retired)
	}

	// Published and retired rows are immutable; retired rows are not submittable.
	status, raw := env.do(root, http.MethodPatch, "/api/v1/admin/rules/"+v100.ID,
		map[string]any{"name": "不允许修改历史"}, rootCSRF, nil)
	expectError(t, status, raw, http.StatusConflict, "conflict")
	status, raw = env.do(root, http.MethodPatch, "/api/v1/admin/rules/"+v101.ID,
		map[string]any{"name": "不允许修改已发布"}, rootCSRF, nil)
	expectError(t, status, raw, http.StatusConflict, "conflict")
	status, raw = env.do(root, http.MethodPost, "/api/v1/admin/rules/"+v100.ID+"/submit", nil, rootCSRF, nil)
	expectError(t, status, raw, http.StatusConflict, "conflict")
	status, raw = env.do(second, http.MethodPost, "/api/v1/admin/rules/"+v100.ID+"/review",
		map[string]string{"decision": "approve", "note": "已停用"}, secondCSRF, nil)
	expectError(t, status, raw, http.StatusConflict, "conflict")

	// Rollback drafts a new version: patch+1, content copied, linked to the target.
	status, raw = env.do(root, http.MethodPost, "/api/v1/admin/rules/"+v100.ID+"/rollback",
		map[string]string{"note": "  "}, rootCSRF, nil)
	expectError(t, status, raw, http.StatusUnprocessableEntity, "validation_failed")
	status, raw = env.do(root, http.MethodPost, "/api/v1/admin/rules/"+v100.ID+"/rollback",
		map[string]string{"note": "恢复 1.0.0 黄金参数"}, rootCSRF, nil)
	if status != http.StatusCreated {
		t.Fatalf("rollback draft: %d %s", status, raw)
	}
	rollback := decode[ruleJSON](t, raw)
	if rollback.ID == v100.ID || rollback.Status != "draft" || rollback.Version != "1.0.2" ||
		rollback.CreatedBy != rootID || rollback.CreatedByEmail != "root@example.test" {
		t.Fatalf("unexpected rollback draft: %+v", rollback)
	}
	if rollback.BasedOnID == nil || *rollback.BasedOnID != v100.ID {
		t.Fatalf("rollback basedOnId must point at target: %+v", rollback.BasedOnID)
	}
	if rollback.Params["coefficient"] != float64(3) || rollback.Params["offset"] != float64(7) {
		t.Fatalf("rollback params not copied from 1.0.0: %+v", rollback.Params)
	}
	if rollback.Name != v100.Name || rollback.Scope != v100.Scope || rollback.Description != v100.Description ||
		rollback.AlgorithmVersion != samplecalc.AlgorithmVersion ||
		len(rollback.DataRefs) != 1 || rollback.DataRefs[0] != "hanzi" ||
		len(rollback.AffectedFields) != 2 || rollback.AffectedFields[0] != "result" {
		t.Fatalf("rollback did not copy target content: %+v", rollback)
	}
	if !strings.Contains(rollback.ChangeNote, "回滚自 sample.formula v1.0.0：恢复 1.0.0 黄金参数") {
		t.Fatalf("rollback changeNote missing source: %q", rollback.ChangeNote)
	}
	if rollback.SubmittedAt != nil || rollback.ReviewedAt != nil || rollback.PublishedAt != nil || rollback.RetiredAt != nil {
		t.Fatalf("rollback draft must start clean: %+v", rollback)
	}
	// Rollback on a draft is invalid; missing id is 404.
	status, raw = env.do(root, http.MethodPost, "/api/v1/admin/rules/"+rollback.ID+"/rollback",
		map[string]string{"note": "草稿不可回滚"}, rootCSRF, nil)
	expectError(t, status, raw, http.StatusConflict, "conflict")
	status, raw = env.do(root, http.MethodPost, "/api/v1/admin/rules/does-not-exist/rollback",
		map[string]string{"note": "x"}, rootCSRF, nil)
	expectError(t, status, raw, http.StatusNotFound, "not_found")

	// Rollback draft still needs submit -> validation -> second-admin review.
	rulesSubmit(t, env, root, rootCSRF, rollback.ID)
	rulesRunValidation(t, env, root, rootCSRF, "sample", samplecalc.AlgorithmVersion)
	rollbackPublished := rulesReviewOK(t, env, second, secondCSRF, rollback.ID, "approve", "回滚版本验证通过")
	if rollbackPublished.Status != "published" || rollbackPublished.Version != "1.0.2" {
		t.Fatalf("rollback version not published: %+v", rollbackPublished)
	}
	v101Retired := rulesGetRule(t, env, root, v101.ID)
	if v101Retired.Status != "retired" || v101Retired.RetiredBy == nil || *v101Retired.RetiredBy != secondID {
		t.Fatalf("1.0.1 not auto-retired by rollback publish: %+v", v101Retired)
	}
	oldest := rulesGetRule(t, env, root, v100.ID)
	if oldest.Status != "retired" || oldest.Params["coefficient"] != float64(3) || oldest.ChangeNote != v100.ChangeNote {
		t.Fatalf("historical 1.0.0 row was modified: %+v", oldest)
	}

	// History is retained and filters reflect the single published version.
	status, raw = env.do(root, http.MethodGet, "/api/v1/admin/rules?module=sample&status=retired&limit=10", nil, "", nil)
	if page := decode[rulePage](t, raw); status != http.StatusOK || page.Total != 2 {
		t.Fatalf("expected 2 retired versions: %d %s", status, raw)
	}
	status, raw = env.do(root, http.MethodGet, "/api/v1/admin/rules?module=sample&status=published&limit=10", nil, "", nil)
	if page := decode[rulePage](t, raw); status != http.StatusOK || page.Total != 1 || len(page.Items) != 1 || page.Items[0].ID != rollback.ID {
		t.Fatalf("expected rollback as only published: %d %s", status, raw)
	}
	status, raw = env.do(root, http.MethodGet, "/api/v1/admin/rules?module=sample&limit=10", nil, "", nil)
	if page := decode[rulePage](t, raw); status != http.StatusOK || page.Total != 3 {
		t.Fatalf("all versions must be retained: %d %s", status, raw)
	}

	// Drafting a rollback from the *published* version is allowed as well; the
	// new draft is based on 1.0.2 and still must pass submit -> validation -> review.
	status, raw = env.do(root, http.MethodPost, "/api/v1/admin/rules/"+rollback.ID+"/rollback",
		map[string]string{"note": "基于已发布版本再次起草"}, rootCSRF, nil)
	if status != http.StatusCreated {
		t.Fatalf("rollback from published version: %d %s", status, raw)
	}
	v103 := decode[ruleJSON](t, raw)
	if v103.Status != "draft" || v103.Version != "1.0.3" || v103.BasedOnID == nil || *v103.BasedOnID != rollback.ID {
		t.Fatalf("unexpected draft from published rollback: %+v", v103)
	}
	if v103.Params["coefficient"] != float64(3) || v103.Params["offset"] != float64(7) {
		t.Fatalf("published rollback draft should copy 1.0.2 params: %+v", v103.Params)
	}

	// Reject flow and edit-back-to-draft.
	status, raw = env.do(root, http.MethodPost, "/api/v1/admin/rules/"+v103.ID+"/retire",
		map[string]string{"note": "草稿不可停用"}, rootCSRF, nil)
	expectError(t, status, raw, http.StatusConflict, "conflict")
	rulesSubmit(t, env, root, rootCSRF, v103.ID)
	status, raw = env.do(second, http.MethodPost, "/api/v1/admin/rules/"+v103.ID+"/review",
		map[string]string{"decision": "reject", "note": "参数依据不足，驳回"}, secondCSRF, nil)
	if status != http.StatusOK {
		t.Fatalf("reject: %d %s", status, raw)
	}
	rejected := decode[ruleJSON](t, raw)
	if rejected.Status != "rejected" || rejected.ReviewNote != "参数依据不足，驳回" ||
		rejected.ReviewedBy == nil || *rejected.ReviewedBy != secondID || rejected.ReviewedAt == nil || rejected.PublishedAt != nil {
		t.Fatalf("unexpected rejected rule: %+v", rejected)
	}
	status, raw = env.do(second, http.MethodPost, "/api/v1/admin/rules/"+v103.ID+"/review",
		map[string]string{"decision": "approve", "note": "重复审核"}, secondCSRF, nil)
	expectError(t, status, raw, http.StatusConflict, "conflict")
	status, raw = env.do(root, http.MethodPatch, "/api/v1/admin/rules/"+v103.ID,
		map[string]any{"description": "补充参数依据后重新提交"}, rootCSRF, nil)
	if status != http.StatusOK {
		t.Fatalf("edit rejected rule: %d %s", status, raw)
	}
	editedBack := decode[ruleJSON](t, raw)
	if editedBack.Status != "draft" || editedBack.Description != "补充参数依据后重新提交" ||
		editedBack.SubmittedAt != nil || editedBack.SubmittedBy != nil ||
		editedBack.ReviewedAt != nil || editedBack.ReviewedBy != nil || editedBack.ReviewNote != "" {
		t.Fatalf("rejected edit did not return to clean draft: %+v", editedBack)
	}

	// Manual retire requires a note, only works on the published version, and
	// leaves no current published rule.
	status, raw = env.do(root, http.MethodPost, "/api/v1/admin/rules/"+rollback.ID+"/retire",
		map[string]string{"note": ""}, rootCSRF, nil)
	expectError(t, status, raw, http.StatusUnprocessableEntity, "validation_failed")
	status, raw = env.do(root, http.MethodPost, "/api/v1/admin/rules/"+rollback.ID+"/retire",
		map[string]string{"note": "人工下线回滚版本"}, rootCSRF, nil)
	if status != http.StatusOK {
		t.Fatalf("manual retire: %d %s", status, raw)
	}
	retired := decode[ruleJSON](t, raw)
	if retired.Status != "retired" || retired.RetiredBy == nil || *retired.RetiredBy != rootID ||
		retired.RetiredAt == nil || retired.RetireNote != "人工下线回滚版本" {
		t.Fatalf("unexpected manually retired rule: %+v", retired)
	}
	status, raw = env.do(root, http.MethodPost, "/api/v1/admin/rules/"+rollback.ID+"/retire",
		map[string]string{"note": "重复停用"}, rootCSRF, nil)
	expectError(t, status, raw, http.StatusConflict, "conflict")
	impactAfterRetire := rulesImpact(t, env, root, v100.ID)
	if impactAfterRetire.CurrentPublished != nil {
		t.Fatalf("currentPublished must be nil after retire: %+v", impactAfterRetire.CurrentPublished)
	}

	// Audit trail covers every lifecycle action and is exposed through the API.
	var actions []string
	if err := env.db.Select(&actions, `SELECT DISTINCT action FROM audit_logs`); err != nil {
		t.Fatalf("load audit actions: %v", err)
	}
	present := map[string]bool{}
	for _, action := range actions {
		present[action] = true
	}
	for _, want := range []string{
		"rule.created", "rule.updated", "rule.submitted", "rule.reviewed", "rule.published",
		"rule.retired", "rule.rollback_drafted", "validation.run",
	} {
		if !present[want] {
			t.Fatalf("audit action %s missing; actions=%v", want, actions)
		}
	}
	if autoRetired := rulesCount(t, env, `SELECT COUNT(*) FROM audit_logs WHERE action = 'rule.retired' AND details_json LIKE '%auto_replaced%'`); autoRetired != 2 {
		t.Fatalf("auto retire audits = %d, want 2", autoRetired)
	}
	status, raw = env.do(root, http.MethodGet, "/api/v1/admin/audit-logs?limit=100", nil, "", nil)
	if status != http.StatusOK {
		t.Fatalf("audit log API: %d %s", status, raw)
	}
	for _, want := range []string{"rule.rollback_drafted", "rule.published", "rule.retired", "validation.run"} {
		if !strings.Contains(string(raw), want) {
			t.Fatalf("audit API response missing %s", want)
		}
	}
}
