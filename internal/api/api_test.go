package api_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jmoiron/sqlx"

	"mingli.local/platform/internal/admin"
	"mingli.local/platform/internal/api"
	"mingli.local/platform/internal/infrastructure/config"
	"mingli.local/platform/internal/infrastructure/cryptox"
	"mingli.local/platform/internal/infrastructure/database"
	"mingli.local/platform/internal/modules/almanac"
	"mingli.local/platform/internal/modules/bazi"
	"mingli.local/platform/internal/modules/datacenter"
	"mingli.local/platform/internal/modules/identity"
	"mingli.local/platform/internal/modules/naming"
	"mingli.local/platform/internal/modules/profiles"
	"mingli.local/platform/internal/modules/samplecalc"
	taskmod "mingli.local/platform/internal/modules/tasks"
	"mingli.local/platform/internal/rules"
	core "mingli.local/platform/pkg/core/samplecalc"
)

type testEnv struct {
	t      *testing.T
	db     *sqlx.DB
	server *httptest.Server
}

type sessionResponse struct {
	User struct {
		ID          string   `json:"id"`
		Email       string   `json:"email"`
		DisplayName string   `json:"displayName"`
		Permissions []string `json:"permissions"`
	} `json:"user"`
	CSRFToken string `json:"csrfToken"`
}

type errorResponse struct {
	Error struct {
		Code      string `json:"code"`
		Message   string `json:"message"`
		RequestID string `json:"requestId"`
	} `json:"error"`
}

func newTestEnv(t *testing.T) *testEnv {
	t.Helper()
	ctx := context.Background()
	db, err := database.Open(ctx, "sqlite", filepath.Join(t.TempDir(), "api-test.db"))
	if err != nil {
		t.Fatalf("open test db: %v", err)
	}
	if err := database.Migrate(ctx, db, "sqlite"); err != nil {
		t.Fatalf("migrate test db: %v", err)
	}
	if err := identity.SeedRBAC(ctx, db); err != nil {
		t.Fatalf("seed rbac: %v", err)
	}
	cfg := config.Config{
		Environment: "test", HTTPAddr: ":0", DBDriver: "sqlite", DBDSN: "file:test",
		SessionTTL: time.Hour, BcryptCost: 4, MaxBodyBytes: 1 << 20,
		WorkerID: "test-worker", WorkerPoll: 20 * time.Millisecond, TaskLeaseTimeout: time.Minute,
	}
	identityService, err := identity.NewService(db, cfg.BcryptCost, cfg.SessionTTL)
	if err != nil {
		t.Fatalf("identity service: %v", err)
	}
	created, err := identityService.EnsureAdmin(ctx, "root@example.test", "StrongPassw0rd-2026!", "测试管理员")
	if err != nil || !created {
		t.Fatalf("bootstrap admin: created=%v err=%v", created, err)
	}
	box, err := cryptox.NewFromBase64("MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY=")
	if err != nil {
		t.Fatalf("test encryption box: %v", err)
	}
	adminService := admin.NewService(db, admin.RuntimeInfo{
		AppVersion: "test", Commit: "test", AlgorithmVersion: core.AlgorithmVersion,
		RuleVersion: core.RuleVersion, Database: "sqlite", Environment: "test",
	})
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	if os.Getenv("TEST_SERVER_LOGS") == "1" {
		logger = slog.New(slog.NewTextHandler(os.Stderr, nil))
	}
	ruleService, err := rules.NewService(ctx, db)
	if err != nil {
		t.Fatalf("rules service: %v", err)
	}
	namingService, err := naming.NewService()
	if err != nil {
		t.Fatalf("naming service: %v", err)
	}
	almanacService, err := almanac.NewService()
	if err != nil {
		t.Fatalf("almanac service: %v", err)
	}
	baziService := bazi.NewService()
	handler := api.NewHandler(api.Dependencies{
		Config: cfg, DB: db, Identity: identityService,
		Sample: samplecalc.New(db), Profiles: profiles.NewService(db, box, "sqlite"),
		Data: datacenter.NewService(db, "sqlite"), Rules: ruleService, Naming: namingService, Almanac: almanacService, Bazi: baziService,
		Admin: adminService, Logger: logger,
	})
	server := httptest.NewServer(handler)
	t.Cleanup(func() {
		server.Close()
		_ = db.Close()
	})
	return &testEnv{t: t, db: db, server: server}
}

func newClient(t *testing.T) *http.Client {
	t.Helper()
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatalf("cookie jar: %v", err)
	}
	return &http.Client{Jar: jar, Timeout: 10 * time.Second}
}

func (e *testEnv) do(client *http.Client, method, path string, body any, csrf string, headers map[string]string) (int, []byte) {
	e.t.Helper()
	var reader io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			e.t.Fatalf("marshal request: %v", err)
		}
		reader = bytes.NewReader(encoded)
	}
	request, err := http.NewRequest(method, e.server.URL+path, reader)
	if err != nil {
		e.t.Fatalf("create request: %v", err)
	}
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	if csrf != "" {
		request.Header.Set("X-CSRF-Token", csrf)
	}
	for key, value := range headers {
		request.Header.Set(key, value)
	}
	response, err := client.Do(request)
	if err != nil {
		e.t.Fatalf("%s %s: %v", method, path, err)
	}
	defer response.Body.Close()
	data, err := io.ReadAll(response.Body)
	if err != nil {
		e.t.Fatalf("read response: %v", err)
	}
	return response.StatusCode, data
}

func decode[T any](t *testing.T, data []byte) T {
	t.Helper()
	var out T
	if err := json.Unmarshal(data, &out); err != nil {
		t.Fatalf("decode %s: %v", string(data), err)
	}
	return out
}

func expectError(t *testing.T, status int, body []byte, wantStatus int, wantCode string) {
	t.Helper()
	if status != wantStatus {
		t.Fatalf("status=%d want=%d body=%s", status, wantStatus, body)
	}
	envelope := decode[errorResponse](t, body)
	if envelope.Error.Code != wantCode || envelope.Error.RequestID == "" {
		t.Fatalf("unexpected error envelope: %+v", envelope)
	}
}

func (e *testEnv) adminLogin() (*http.Client, string) {
	e.t.Helper()
	client := newClient(e.t)
	status, body := e.do(client, http.MethodPost, "/api/v1/admin/auth/login",
		map[string]string{"email": "root@example.test", "password": "StrongPassw0rd-2026!"}, "", nil)
	if status != http.StatusOK {
		e.t.Fatalf("admin login failed: %d %s", status, body)
	}
	session := decode[sessionResponse](e.t, body)
	if session.CSRFToken == "" || session.User.ID == "" {
		e.t.Fatalf("invalid login session: %+v", session)
	}
	return client, session.CSRFToken
}

func (e *testEnv) createUser(admin *http.Client, csrf, email, password, name string, roles []string) string {
	e.t.Helper()
	status, body := e.do(admin, http.MethodPost, "/api/v1/admin/users",
		map[string]any{"email": email, "password": password, "displayName": name, "roleCodes": roles}, csrf, nil)
	if status != http.StatusCreated {
		e.t.Fatalf("create user %s: %d %s", email, status, body)
	}
	var user struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(body, &user); err != nil {
		e.t.Fatalf("decode created user: %v", err)
	}
	return user.ID
}

func (e *testEnv) userLogin(email, password, kind string) (*http.Client, sessionResponse) {
	e.t.Helper()
	client := newClient(e.t)
	path := "/api/v1/auth/login"
	if kind == "admin" {
		path = "/api/v1/admin/auth/login"
	}
	status, body := e.do(client, http.MethodPost, path, map[string]string{"email": email, "password": password}, "", nil)
	if status != http.StatusOK {
		e.t.Fatalf("login %s failed: %d %s", email, status, body)
	}
	return client, decode[sessionResponse](e.t, body)
}

func TestAdminLoginCSRFAndSessionSeparation(t *testing.T) {
	env := newTestEnv(t)
	anon := newClient(t)
	status, body := env.do(anon, http.MethodGet, "/api/v1/admin/overview", nil, "", nil)
	expectError(t, status, body, http.StatusUnauthorized, "unauthenticated")

	status, body = env.do(anon, http.MethodPost, "/api/v1/admin/auth/login",
		map[string]string{"email": "root@example.test", "password": "wrong-password"}, "", nil)
	expectError(t, status, body, http.StatusUnauthorized, "invalid_credentials")

	admin, csrf := env.adminLogin()
	status, body = env.do(admin, http.MethodPost, "/api/v1/admin/users",
		map[string]any{"email": "reader@example.test", "password": "ReadingPassw0rd-2026!", "displayName": "只读审核员", "roleCodes": []string{"reviewer"}}, "", nil)
	expectError(t, status, body, http.StatusForbidden, "csrf_invalid")

	status, body = env.do(admin, http.MethodPost, "/api/v1/admin/users",
		map[string]any{"email": "reader@example.test", "password": "ReadingPassw0rd-2026!", "displayName": "只读审核员", "roleCodes": []string{"reviewer"}}, csrf, nil)
	if status != http.StatusCreated {
		t.Fatalf("create reviewer: %d %s", status, body)
	}

	reader, readerSession := env.userLogin("reader@example.test", "ReadingPassw0rd-2026!", "admin")
	status, body = env.do(reader, http.MethodGet, "/api/v1/admin/overview", nil, "", nil)
	if status != http.StatusOK {
		t.Fatalf("reviewer overview: %d %s", status, body)
	}
	status, body = env.do(reader, http.MethodGet, "/api/v1/admin/audit-logs", nil, "", nil)
	if status != http.StatusOK {
		t.Fatalf("reviewer audit list: %d %s", status, body)
	}
	status, body = env.do(reader, http.MethodPost, "/api/v1/admin/users",
		map[string]any{"email": "blocked@example.test", "password": "BlockedPassw0rd-2026!", "displayName": "不应创建", "roleCodes": []string{"user"}}, readerSession.CSRFToken, nil)
	expectError(t, status, body, http.StatusForbidden, "forbidden")

	// A web session cannot authorize the admin surface, and an admin session is
	// likewise not accepted as a user-facing cookie.
	webReader, _ := env.userLogin("reader@example.test", "ReadingPassw0rd-2026!", "user")
	status, body = env.do(webReader, http.MethodGet, "/api/v1/admin/overview", nil, "", nil)
	expectError(t, status, body, http.StatusUnauthorized, "unauthenticated")

	userOnlyID := env.createUser(admin, csrf, "member@example.test", "VisitorPassw0rd-2026!", "普通成员", []string{"user"})
	_ = userOnlyID
	member := newClient(t)
	status, body = env.do(member, http.MethodPost, "/api/v1/admin/auth/login",
		map[string]string{"email": "member@example.test", "password": "VisitorPassw0rd-2026!"}, "", nil)
	expectError(t, status, body, http.StatusForbidden, "forbidden")

	status, body = env.do(admin, http.MethodPost, "/api/v1/admin/auth/logout", nil, csrf, nil)
	if status != http.StatusNoContent {
		t.Fatalf("admin logout: %d %s", status, body)
	}
	status, body = env.do(admin, http.MethodGet, "/api/v1/admin/auth/me", nil, "", nil)
	expectError(t, status, body, http.StatusUnauthorized, "unauthenticated")
}

func TestSampleHistoryOwnershipAndAudit(t *testing.T) {
	env := newTestEnv(t)
	admin, adminCSRF := env.adminLogin()
	env.createUser(admin, adminCSRF, "user-a@example.test", "UserAPassw0rd-2026!", "用户甲", []string{"user"})
	env.createUser(admin, adminCSRF, "user-b@example.test", "UserBPassw0rd-2026!", "用户乙", []string{"user"})
	userA, sessionA := env.userLogin("user-a@example.test", "UserAPassw0rd-2026!", "user")
	userB, _ := env.userLogin("user-b@example.test", "UserBPassw0rd-2026!", "user")

	status, body := env.do(userA, http.MethodPost, "/api/v1/sample-calculations",
		map[string]any{"value": 5, "note": "工程验证"}, sessionA.CSRFToken, nil)
	if status != http.StatusCreated {
		t.Fatalf("create sample: %d %s", status, body)
	}
	var created struct {
		ID     string `json:"id"`
		Output struct {
			Result      int    `json:"result"`
			InputDigest string `json:"inputDigest"`
		} `json:"output"`
	}
	if err := json.Unmarshal(body, &created); err != nil {
		t.Fatalf("decode sample: %v", err)
	}
	if created.Output.Result != 22 || len(created.Output.InputDigest) != 64 {
		t.Fatalf("unexpected sample output: %s", body)
	}
	status, body = env.do(userA, http.MethodPost, "/api/v1/sample-calculations",
		map[string]any{"value": 5, "note": "工程验证"}, sessionA.CSRFToken, nil)
	if status != http.StatusCreated {
		t.Fatalf("second sample: %d %s", status, body)
	}

	status, body = env.do(userA, http.MethodGet, "/api/v1/sample-calculations?limit=10", nil, "", nil)
	if status != http.StatusOK {
		t.Fatalf("list own samples: %d %s", status, body)
	}
	var page struct {
		Items []json.RawMessage `json:"items"`
		Total int               `json:"total"`
	}
	if err := json.Unmarshal(body, &page); err != nil || page.Total != 2 || len(page.Items) != 2 {
		t.Fatalf("unexpected own sample page: %s", body)
	}
	status, body = env.do(userB, http.MethodGet, "/api/v1/sample-calculations", nil, "", nil)
	if status != http.StatusOK {
		t.Fatalf("user B list: %d %s", status, body)
	}
	if err := json.Unmarshal(body, &page); err != nil || page.Total != 0 {
		t.Fatalf("user B must not see user A records: %s", body)
	}
	status, body = env.do(userB, http.MethodGet, "/api/v1/sample-calculations/"+created.ID, nil, "", nil)
	expectError(t, status, body, http.StatusNotFound, "not_found")

	status, body = env.do(userA, http.MethodPost, "/api/v1/sample-calculations", map[string]any{"value": 1000001}, sessionA.CSRFToken, nil)
	expectError(t, status, body, http.StatusUnprocessableEntity, "validation_failed")

	status, body = env.do(admin, http.MethodGet, "/api/v1/admin/audit-logs?limit=100", nil, "", nil)
	if status != http.StatusOK {
		t.Fatalf("admin audit: %d %s", status, body)
	}
	if !strings.Contains(string(body), "sample_calculation.created") || !strings.Contains(string(body), "identity.user_created") {
		t.Fatalf("audit entries missing: %s", body)
	}
}

func TestLastSuperAdminCannotBeRemoved(t *testing.T) {
	env := newTestEnv(t)
	admin, csrf := env.adminLogin()
	status, body := env.do(admin, http.MethodGet, "/api/v1/admin/auth/me", nil, "", nil)
	if status != http.StatusOK {
		t.Fatalf("admin me: %d %s", status, body)
	}
	session := decode[sessionResponse](t, body)
	status, body = env.do(admin, http.MethodPut, "/api/v1/admin/users/"+session.User.ID+"/roles",
		map[string]any{"roleCodes": []string{"reviewer"}}, csrf, nil)
	expectError(t, status, body, http.StatusConflict, "last_super_admin")
}

func TestTaskClaimCompletionAndIdempotency(t *testing.T) {
	env := newTestEnv(t)
	admin, csrf := env.adminLogin()
	payload := map[string]any{"type": "system.echo", "payload": map[string]any{"message": "hello worker"}}
	headers := map[string]string{"Idempotency-Key": "r0-echo-test-1"}
	status, body := env.do(admin, http.MethodPost, "/api/v1/admin/tasks", payload, csrf, headers)
	if status != http.StatusCreated {
		t.Fatalf("enqueue task: %d %s", status, body)
	}
	var first struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(body, &first); err != nil {
		t.Fatalf("decode task: %v", err)
	}
	status, body = env.do(admin, http.MethodPost, "/api/v1/admin/tasks", payload, csrf, headers)
	if status != http.StatusOK {
		t.Fatalf("idempotent enqueue should return 200: %d %s", status, body)
	}
	var second struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(body, &second)
	if second.ID != first.ID {
		t.Fatalf("idempotent enqueue returned a new task: %s vs %s", first.ID, second.ID)
	}
	status, body = env.do(admin, http.MethodGet, "/api/v1/admin/tasks", nil, "", nil)
	if status != http.StatusOK || !strings.Contains(string(body), first.ID) {
		t.Fatalf("list tasks: %d %s", status, body)
	}
	task, err := taskmod.Claim(context.Background(), env.db, "sqlite", "test-worker", time.Now().UTC())
	if err != nil || task == nil {
		t.Fatalf("claim task: task=%v err=%v", task, err)
	}
	if task.ID != first.ID || task.Status != "running" || task.Attempts != 1 {
		t.Fatalf("unexpected claim: %+v", task)
	}
	if err := taskmod.Complete(context.Background(), env.db, *task, "test-worker", map[string]any{"message": "hello worker", "verified": true}); err != nil {
		t.Fatalf("complete task: %v", err)
	}
	if other, err := taskmod.Claim(context.Background(), env.db, "sqlite", "test-worker", time.Now().UTC()); err != nil || other != nil {
		t.Fatalf("queue should be empty: task=%v err=%v", other, err)
	}
	status, body = env.do(admin, http.MethodGet, "/api/v1/admin/tasks", nil, "", nil)
	if status != http.StatusOK || !strings.Contains(string(body), `"status":"succeeded"`) || !strings.Contains(string(body), `"verified":true`) {
		t.Fatalf("completed task not visible: %d %s", status, body)
	}
}

func TestReadyAndJSONErrors(t *testing.T) {
	env := newTestEnv(t)
	client := newClient(t)
	status, body := env.do(client, http.MethodGet, "/readyz", nil, "", nil)
	if status != http.StatusOK || !strings.Contains(string(body), "ready") {
		t.Fatalf("ready: %d %s", status, body)
	}
	status, body = env.do(client, http.MethodGet, "/api/v1/no-such-path", nil, "", nil)
	expectError(t, status, body, http.StatusNotFound, "not_found")
	status, body = env.do(client, http.MethodGet, "/api/v1/auth/login", nil, "", nil)
	expectError(t, status, body, http.StatusMethodNotAllowed, "method_not_allowed")
}
