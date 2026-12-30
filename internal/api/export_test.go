package api_test

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"mingli.local/platform/internal/modules/profiles"
)

func TestUserDataExportOwnedOnlyWithSnapshotsAndAudit(t *testing.T) {
	env := newTestEnv(t)
	admin, adminCSRF := env.adminLogin()
	ownerID := env.createUser(admin, adminCSRF, "export-owner@example.test", "OwnerPassw0rd-2026!", "导出所有者", []string{"user"})
	env.createUser(admin, adminCSRF, "export-other@example.test", "OtherPassw0rd-2026!", "其他成员", []string{"user"})
	env.createUser(admin, adminCSRF, "export-empty@example.test", "EmptyPassw0rd-2026!", "空数据成员", []string{"user"})
	owner, ownerSession := env.userLogin("export-owner@example.test", "OwnerPassw0rd-2026!", "user")
	other, otherSession := env.userLogin("export-other@example.test", "OtherPassw0rd-2026!", "user")
	empty, _ := env.userLogin("export-empty@example.test", "EmptyPassw0rd-2026!", "user")

	// Owner profile with two immutable birth versions and a calendar snapshot.
	status, body := env.do(owner, http.MethodPost, "/api/v1/profiles", exactProfileBody("导出所有者档案", "exact"), ownerSession.CSRFToken, nil)
	if status != http.StatusCreated {
		t.Fatalf("create owner profile: %d %s", status, body)
	}
	ownerProfile := decode[profileDetailResponse](t, body)
	unknownBirth := map[string]any{"birth": exactProfileBody("ignored", "unknown")["birth"]}
	status, body = env.do(owner, http.MethodPost, "/api/v1/profiles/"+ownerProfile.ID+"/birth-infos", unknownBirth, ownerSession.CSRFToken, nil)
	if status != http.StatusCreated {
		t.Fatalf("add owner v2: %d %s", status, body)
	}
	status, body = env.do(owner, http.MethodPost, "/api/v1/profiles/"+ownerProfile.ID+"/shares",
		map[string]any{"email": "export-other@example.test", "access": "view"}, ownerSession.CSRFToken, nil)
	if status != http.StatusCreated {
		t.Fatalf("share owner profile: %d %s", status, body)
	}

	// A profile owned by the other user and merely shared with the owner must
	// not appear in the owner's export.
	status, body = env.do(other, http.MethodPost, "/api/v1/profiles", exactProfileBody("他人共享档案", "exact"), otherSession.CSRFToken, nil)
	if status != http.StatusCreated {
		t.Fatalf("create other profile: %d %s", status, body)
	}
	otherProfile := decode[profileDetailResponse](t, body)
	status, body = env.do(other, http.MethodPost, "/api/v1/profiles/"+otherProfile.ID+"/shares",
		map[string]any{"email": "export-owner@example.test", "access": "view"}, otherSession.CSRFToken, nil)
	if status != http.StatusCreated {
		t.Fatalf("share other profile to owner: %d %s", status, body)
	}

	// Each account has its own sample calculation; only the caller's is exported.
	status, body = env.do(owner, http.MethodPost, "/api/v1/sample-calculations",
		map[string]any{"value": 5, "note": "owner-only synthetic record"}, ownerSession.CSRFToken, nil)
	if status != http.StatusCreated {
		t.Fatalf("create owner sample: %d %s", status, body)
	}
	status, body = env.do(other, http.MethodPost, "/api/v1/sample-calculations",
		map[string]any{"value": 7, "note": "other-secret-synthetic"}, otherSession.CSRFToken, nil)
	if status != http.StatusCreated {
		t.Fatalf("create other sample: %d %s", status, body)
	}

	// Unauthenticated and admin-only sessions cannot call the user export.
	anon := newClient(t)
	status, body = env.do(anon, http.MethodGet, "/api/v1/me/export", nil, "", nil)
	expectError(t, status, body, http.StatusUnauthorized, "unauthenticated")
	status, body = env.do(admin, http.MethodGet, "/api/v1/me/export", nil, "", nil)
	expectError(t, status, body, http.StatusUnauthorized, "unauthenticated")

	status, responseBody, headers := exportRequest(t, env, owner)
	if status != http.StatusOK {
		t.Fatalf("owner export: %d %s", status, responseBody)
	}
	if !strings.Contains(headers.Get("Content-Type"), "application/json") ||
		!strings.Contains(headers.Get("Cache-Control"), "no-store") ||
		!strings.HasPrefix(headers.Get("Content-Disposition"), `attachment; filename="mingli-user-export-`) ||
		!strings.HasSuffix(headers.Get("Content-Disposition"), `.json"`) {
		t.Fatalf("unexpected export headers: %+v", headers)
	}

	var exported struct {
		SchemaVersion string    `json:"schemaVersion"`
		ExportedAt    time.Time `json:"exportedAt"`
		User          struct {
			ID          string `json:"id"`
			Email       string `json:"email"`
			DisplayName string `json:"displayName"`
			Status      string `json:"status"`
			Roles       []struct {
				Code string `json:"code"`
			} `json:"roles"`
		} `json:"user"`
		Profiles []struct {
			Profile    profileDetailResponse `json:"profile"`
			BirthInfos []struct {
				ID                       string                    `json:"id"`
				Version                  int                       `json:"version"`
				Payload                  profiles.BirthInfoPayload `json:"payload"`
				Calendar                 *calendarSummary          `json:"calendar"`
				CalendarAlgorithmVersion string                    `json:"calendarAlgorithmVersion"`
				CalendarRuleKey          string                    `json:"calendarRuleKey"`
				CalendarRuleVersion      string                    `json:"calendarRuleVersion"`
				CalendarDataVersion      string                    `json:"calendarDataVersion"`
			} `json:"birthInfos"`
			Shares []profiles.Share `json:"shares"`
		} `json:"profiles"`
		SampleCalculations []struct {
			ID    string `json:"id"`
			Input struct {
				Value int    `json:"value"`
				Note  string `json:"note"`
			} `json:"input"`
			Output struct {
				Result int `json:"result"`
			} `json:"output"`
			AlgorithmVersion string `json:"algorithmVersion"`
			RuleVersion      string `json:"ruleVersion"`
		} `json:"sampleCalculations"`
		Counts struct {
			Profiles           int `json:"profiles"`
			BirthInfos         int `json:"birthInfos"`
			ProfileShares      int `json:"profileShares"`
			SampleCalculations int `json:"sampleCalculations"`
		} `json:"counts"`
		ScopeNotes []string `json:"scopeNotes"`
	}
	if err := json.Unmarshal(responseBody, &exported); err != nil {
		t.Fatalf("decode export: %v", err)
	}
	if exported.SchemaVersion != "user-data-export-v1" || exported.ExportedAt.IsZero() ||
		exported.User.ID != ownerID || exported.User.Email != "export-owner@example.test" ||
		exported.User.DisplayName != "导出所有者" || exported.User.Status != "active" || len(exported.User.Roles) == 0 {
		t.Fatalf("export user metadata wrong: %+v", exported)
	}
	if exported.Counts.Profiles != 1 || exported.Counts.BirthInfos != 2 ||
		exported.Counts.ProfileShares != 1 || exported.Counts.SampleCalculations != 1 ||
		len(exported.Profiles) != 1 || len(exported.SampleCalculations) != 1 || len(exported.ScopeNotes) < 3 {
		t.Fatalf("export counts/scope wrong: %+v notes=%v", exported.Counts, exported.ScopeNotes)
	}
	profileExport := exported.Profiles[0]
	if profileExport.Profile.ID != ownerProfile.ID || profileExport.Profile.DisplayName != "导出所有者档案" ||
		len(profileExport.BirthInfos) != 2 || len(profileExport.Shares) != 1 {
		t.Fatalf("owned profile export wrong: %+v", profileExport)
	}
	if profileExport.Shares[0].Email != "export-other@example.test" || profileExport.Shares[0].Access != "view" {
		t.Fatalf("share export wrong: %+v", profileExport.Shares[0])
	}
	// Versions are newest first: v2 is unknown time (no instant), v1 preserves
	// its exact-time snapshot and version metadata.
	v2, v1 := profileExport.BirthInfos[0], profileExport.BirthInfos[1]
	if v2.Version != 2 || v2.Payload.Calendar.TimeAccuracy != "unknown" || v2.Calendar == nil ||
		v2.Calendar.Instant != nil || len(v2.Calendar.Warnings) == 0 ||
		v2.CalendarRuleKey != "calendar.baseline" || v2.CalendarRuleVersion != "1.0.0" ||
		v2.CalendarAlgorithmVersion != "0.1.0" || v2.CalendarDataVersion == "" {
		t.Fatalf("v2 snapshot export wrong: %+v", v2)
	}
	if v1.Version != 1 || v1.Calendar == nil || v1.Calendar.Instant == nil ||
		v1.Calendar.Instant.UTC != "2024-02-10T00:30:00Z" || v1.CalendarRuleVersion != "1.0.0" ||
		v1.CalendarAlgorithmVersion != "0.1.0" {
		t.Fatalf("v1 snapshot export wrong: %+v", v1)
	}
	sample := exported.SampleCalculations[0]
	if sample.Input.Value != 5 || sample.Input.Note != "owner-only synthetic record" || sample.Output.Result != 22 ||
		sample.AlgorithmVersion != "0.1.0" || sample.RuleVersion != "1.0.0" {
		t.Fatalf("sample export wrong: %+v", sample)
	}

	// Privacy: the export must not contain the other user's profile or sample,
	// nor password hashes, tokens, or encrypted payload markers.
	raw := string(responseBody)
	for _, forbidden := range []string{
		"他人共享档案", "other-secret-synthetic", "password_hash", "OwnerPassw0rd-2026!",
		"enc:v1:", "$2a$", "mingli_session", "csrfToken",
	} {
		if strings.Contains(raw, forbidden) {
			t.Fatalf("export leaked forbidden content %q", forbidden)
		}
	}
	// The other user's email legitimately appears as the owner's share grantee,
	// but no profile body of that user may be present.
	if strings.Count(raw, `"email": "export-other@example.test"`) != 1 {
		t.Fatalf("unexpected other-user email count in export")
	}

	// A user with no data gets empty arrays, not nulls, and an audited export.
	status, emptyBody, _ := exportRequest(t, env, empty)
	if status != http.StatusOK || !strings.Contains(string(emptyBody), `"profiles": []`) ||
		!strings.Contains(string(emptyBody), `"sampleCalculations": []`) {
		t.Fatalf("empty export shape wrong: %d %s", status, emptyBody)
	}
	var emptyExport struct {
		Profiles           []profiles.ProfileExport `json:"profiles"`
		SampleCalculations []json.RawMessage        `json:"sampleCalculations"`
	}
	// sampleResponse is unexported implementation detail; decode generically to
	// confirm both arrays are empty in the empty-account export.
	if err := json.Unmarshal(emptyBody, &emptyExport); err != nil || len(emptyExport.Profiles) != 0 || len(emptyExport.SampleCalculations) != 0 {
		t.Fatalf("empty export decode wrong: %v", err)
	}

	var auditCount int
	if err := env.db.Get(&auditCount, `SELECT COUNT(*) FROM audit_logs WHERE action = 'user.data_exported' AND resource_id = ?`, ownerID); err != nil {
		t.Fatalf("count export audit: %v", err)
	}
	if auditCount != 1 {
		t.Fatalf("owner export audit count = %d, want 1", auditCount)
	}
}

// exportRequest performs a raw GET so the test can inspect response headers,
// which the shared env.do helper intentionally does not expose.
func exportRequest(t *testing.T, env *testEnv, client *http.Client) (int, []byte, http.Header) {
	t.Helper()
	request, err := http.NewRequest(http.MethodGet, env.server.URL+"/api/v1/me/export", nil)
	if err != nil {
		t.Fatalf("create export request: %v", err)
	}
	response, err := client.Do(request)
	if err != nil {
		t.Fatalf("GET /api/v1/me/export: %v", err)
	}
	defer response.Body.Close()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatalf("read export body: %v", err)
	}
	return response.StatusCode, body, response.Header
}
