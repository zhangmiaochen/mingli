package api_test

import (
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"testing"
)

type auditListItem struct {
	ActorEmail   string `json:"actorEmail"`
	Action       string `json:"action"`
	ResourceType string `json:"resourceType"`
	Result       string `json:"result"`
}

type auditListPage struct {
	Items []auditListItem `json:"items"`
	Total int             `json:"total"`
}

func auditLogsURL(action, resourceType, result, actor string, limit, offset int) string {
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
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			status, body := env.do(admin, http.MethodGet, tc.path, nil, "", nil)
			expectError(t, status, body, http.StatusUnprocessableEntity, "validation_failed")
		})
	}
}
