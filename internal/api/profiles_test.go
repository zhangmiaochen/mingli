package api_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"mingli.local/platform/internal/infrastructure/cryptox"
	"mingli.local/platform/internal/modules/profiles"
	core "mingli.local/platform/pkg/core/calendar"
)

type calendarSummary struct {
	SolarDate struct {
		Year  int `json:"year"`
		Month int `json:"month"`
		Day   int `json:"day"`
	} `json:"solarDate"`
	LunarDate struct {
		Year        int  `json:"year"`
		Month       int  `json:"month"`
		Day         int  `json:"day"`
		IsLeapMonth bool `json:"isLeapMonth"`
	} `json:"lunarDate"`
	Instant *struct {
		UTC string `json:"utc"`
	} `json:"instant"`
	Warnings   []string `json:"warnings"`
	Provenance struct {
		AlgorithmVersion string `json:"algorithmVersion"`
		RuleVersion      string `json:"ruleVersion"`
	} `json:"provenance"`
}

type profileDetailResponse struct {
	ID             string `json:"id"`
	OwnerUserID    string `json:"ownerUserId"`
	DisplayName    string `json:"displayName"`
	Relationship   string `json:"relationship"`
	Gender         string `json:"gender"`
	Notes          string `json:"notes"`
	CurrentVersion int    `json:"currentVersion"`
	Access         string `json:"access"`
	CurrentBirth   struct {
		ID                       string           `json:"id"`
		Version                  int              `json:"version"`
		Calendar                 *calendarSummary `json:"calendar"`
		CalendarAlgorithmVersion string           `json:"calendarAlgorithmVersion"`
		CalendarRuleKey          string           `json:"calendarRuleKey"`
		CalendarRuleVersion      string           `json:"calendarRuleVersion"`
		CalendarDataVersion      string           `json:"calendarDataVersion"`
	} `json:"currentBirth"`
	Calendar *calendarSummary `json:"calendar"`
}

func exactProfileBody(name string, accuracy string) map[string]any {
	calendarInput := map[string]any{
		"calendarType": "gregorian", "year": 2024, "month": 2, "day": 10,
		"isLeapMonth": false, "timeAccuracy": "exact", "time": "08:30",
		"rangeStart": "", "rangeEnd": "", "shichen": "", "timezone": "Asia/Shanghai",
	}
	switch accuracy {
	case "unknown":
		calendarInput["timeAccuracy"] = "unknown"
		calendarInput["time"] = ""
	case "approximate":
		calendarInput["timeAccuracy"] = "approximate"
	case "range":
		calendarInput["timeAccuracy"] = "range"
		calendarInput["time"] = ""
		calendarInput["rangeStart"] = "08:00"
		calendarInput["rangeEnd"] = "10:00"
	case "shichen":
		calendarInput["timeAccuracy"] = "shichen"
		calendarInput["time"] = ""
		calendarInput["shichen"] = "辰"
	}
	return map[string]any{
		"displayName": name, "relationship": "self", "gender": "female", "notes": "仅用于接口验证的合成档案",
		"birth": map[string]any{
			"calendar": calendarInput, "country": "中国", "province": "上海", "city": "上海",
			"placeName": "合成地点", "latitude": 31.2304, "longitude": 121.4737,
			"coordinateSource": "synthetic-test", "timezoneConfirmed": true,
		},
	}
}

func TestProfileLifecycleSharingAndEncryption(t *testing.T) {
	env := newTestEnv(t)
	admin, adminCSRF := env.adminLogin()
	env.createUser(admin, adminCSRF, "family@example.test", "StrongPassw0rd-2026!", "家庭管理员", []string{"user"})
	sharedID := env.createUser(admin, adminCSRF, "shared@example.test", "StrongPassw0rd-2026!", "共享成员", []string{"user"})
	owner, ownerSession := env.userLogin("family@example.test", "StrongPassw0rd-2026!", "user")
	shared, sharedSession := env.userLogin("shared@example.test", "StrongPassw0rd-2026!", "user")

	// Mutations require CSRF, and unavailable records must not leak via 403.
	status, body := env.do(owner, http.MethodPost, "/api/v1/profiles", exactProfileBody("私密档案甲", "exact"), "", nil)
	expectError(t, status, body, http.StatusForbidden, "csrf_invalid")
	status, body = env.do(owner, http.MethodPost, "/api/v1/profiles", exactProfileBody("私密档案甲", "exact"), ownerSession.CSRFToken, nil)
	if status != http.StatusCreated {
		t.Fatalf("create profile: %d %s", status, body)
	}
	created := decode[profileDetailResponse](t, body)
	if created.Access != "owner" || created.CurrentVersion != 1 || created.Calendar == nil {
		t.Fatalf("unexpected created profile: %s", body)
	}
	if created.Calendar.Instant == nil || created.Calendar.Instant.UTC != "2024-02-10T00:30:00Z" {
		t.Fatalf("unexpected calendar instant: %s", body)
	}
	if created.Calendar.LunarDate.Year != 2024 || created.Calendar.LunarDate.Month != 1 || created.Calendar.LunarDate.Day != 1 {
		t.Fatalf("unexpected lunar date: %+v", created.Calendar.LunarDate)
	}

	// PII must not be present in encrypted SQLite columns.
	var encryptedProfiles []string
	if err := env.db.Select(&encryptedProfiles, `SELECT payload_encrypted FROM profiles WHERE id = ?`, created.ID); err != nil {
		t.Fatalf("read encrypted profile: %v", err)
	}
	if len(encryptedProfiles) != 1 || strings.Contains(encryptedProfiles[0], "私密档案甲") || strings.Contains(encryptedProfiles[0], "合成") {
		t.Fatalf("profile payload was stored in plaintext")
	}
	var encryptedBirths []string
	if err := env.db.Select(&encryptedBirths, `SELECT payload_encrypted FROM birth_infos WHERE profile_id = ?`, created.ID); err != nil {
		t.Fatalf("read encrypted birth info: %v", err)
	}
	if len(encryptedBirths) != 1 || strings.Contains(encryptedBirths[0], "上海") || strings.Contains(encryptedBirths[0], "31.2304") {
		t.Fatalf("birth payload was stored in plaintext")
	}

	status, body = env.do(owner, http.MethodGet, "/api/v1/profiles", nil, "", nil)
	if status != http.StatusOK || !strings.Contains(string(body), `"total":1`) || !strings.Contains(string(body), `"access":"owner"`) {
		t.Fatalf("owner list: %d %s", status, body)
	}
	status, body = env.do(shared, http.MethodGet, "/api/v1/profiles/"+created.ID, nil, "", nil)
	expectError(t, status, body, http.StatusNotFound, "not_found")
	status, body = env.do(shared, http.MethodGet, "/api/v1/profiles", nil, "", nil)
	if status != http.StatusOK || !strings.Contains(string(body), `"total":0`) {
		t.Fatalf("unshared list: %d %s", status, body)
	}

	status, body = env.do(owner, http.MethodPost, "/api/v1/profiles/"+created.ID+"/shares",
		map[string]any{"email": "shared@example.test", "access": "view"}, ownerSession.CSRFToken, nil)
	if status != http.StatusCreated {
		t.Fatalf("share profile: %d %s", status, body)
	}
	status, body = env.do(owner, http.MethodGet, "/api/v1/profiles/"+created.ID+"/shares", nil, "", nil)
	if status != http.StatusOK || !strings.Contains(string(body), `"email":"shared@example.test"`) || !strings.Contains(string(body), `"access":"view"`) {
		t.Fatalf("owner share list: %d %s", status, body)
	}
	status, body = env.do(shared, http.MethodGet, "/api/v1/profiles", nil, "", nil)
	if status != http.StatusOK || !strings.Contains(string(body), `"access":"view"`) {
		t.Fatalf("shared list: %d %s", status, body)
	}
	status, body = env.do(shared, http.MethodGet, "/api/v1/profiles/"+created.ID, nil, "", nil)
	if status != http.StatusOK {
		t.Fatalf("shared detail: %d %s", status, body)
	}
	status, body = env.do(owner, http.MethodDelete, "/api/v1/profiles/"+created.ID+"/shares/"+sharedID, nil, ownerSession.CSRFToken, nil)
	if status != http.StatusNoContent {
		t.Fatalf("revoke share: %d %s", status, body)
	}
	status, body = env.do(shared, http.MethodGet, "/api/v1/profiles/"+created.ID, nil, "", nil)
	expectError(t, status, body, http.StatusNotFound, "not_found")
	status, body = env.do(owner, http.MethodGet, "/api/v1/profiles/"+created.ID+"/shares", nil, "", nil)
	if status != http.StatusOK || !strings.Contains(string(body), `"total":0`) {
		t.Fatalf("share list after revoke: %d %s", status, body)
	}
	status, body = env.do(owner, http.MethodPost, "/api/v1/profiles/"+created.ID+"/shares",
		map[string]any{"email": "shared@example.test", "access": "view"}, ownerSession.CSRFToken, nil)
	if status != http.StatusCreated {
		t.Fatalf("re-share profile: %d %s", status, body)
	}
	status, body = env.do(shared, http.MethodPatch, "/api/v1/profiles/"+created.ID,
		map[string]any{"notes": "不应允许的修改"}, sharedSession.CSRFToken, nil)
	expectError(t, status, body, http.StatusForbidden, "forbidden")
	status, body = env.do(shared, http.MethodPost, "/api/v1/profiles/"+created.ID+"/birth-infos",
		map[string]any{"birth": exactProfileBody("ignored", "unknown")["birth"]}, sharedSession.CSRFToken, nil)
	expectError(t, status, body, http.StatusForbidden, "forbidden")
	status, body = env.do(shared, http.MethodGet, "/api/v1/profiles/"+created.ID+"/shares", nil, "", nil)
	expectError(t, status, body, http.StatusForbidden, "forbidden")
	status, body = env.do(shared, http.MethodDelete, "/api/v1/profiles/"+created.ID, nil, sharedSession.CSRFToken, nil)
	expectError(t, status, body, http.StatusForbidden, "forbidden")

	// A new birth-information version must preserve version 1 and not use noon for unknown time.
	status, body = env.do(owner, http.MethodPost, "/api/v1/profiles/"+created.ID+"/birth-infos",
		map[string]any{"birth": exactProfileBody("ignored", "unknown")["birth"]}, ownerSession.CSRFToken, nil)
	if status != http.StatusCreated {
		t.Fatalf("add birth info: %d %s", status, body)
	}
	updated := decode[profileDetailResponse](t, body)
	if updated.CurrentVersion != 2 || updated.Calendar == nil || updated.Calendar.Instant != nil {
		t.Fatalf("unknown-time version fabricated an instant: %s", body)
	}
	if len(updated.Calendar.Warnings) == 0 || !strings.Contains(updated.Calendar.Warnings[0], "12:00") {
		t.Fatalf("unknown-time warning missing: %s", body)
	}
	status, body = env.do(owner, http.MethodGet, "/api/v1/profiles/"+created.ID+"/birth-infos", nil, "", nil)
	if status != http.StatusOK {
		t.Fatalf("birth history: %d %s", status, body)
	}
	var history struct {
		Items []struct {
			Version int `json:"version"`
			Payload struct {
				Calendar struct {
					TimeAccuracy string `json:"timeAccuracy"`
				} `json:"calendar"`
			} `json:"payload"`
		} `json:"items"`
		Total int `json:"total"`
	}
	if err := json.Unmarshal(body, &history); err != nil || history.Total != 2 || history.Items[0].Version != 2 || history.Items[1].Version != 1 || history.Items[1].Payload.Calendar.TimeAccuracy != "exact" {
		t.Fatalf("immutable birth history broken: %s", body)
	}

	// Upgrading to edit allows metadata changes but never owner-only sharing/deletion.
	status, body = env.do(owner, http.MethodPost, "/api/v1/profiles/"+created.ID+"/shares",
		map[string]any{"email": "shared@example.test", "access": "edit"}, ownerSession.CSRFToken, nil)
	if status != http.StatusCreated {
		t.Fatalf("upgrade share: %d %s", status, body)
	}
	status, body = env.do(shared, http.MethodPatch, "/api/v1/profiles/"+created.ID,
		map[string]any{"notes": "编辑权限可修改备注"}, sharedSession.CSRFToken, nil)
	if status != http.StatusOK || !strings.Contains(string(body), `"notes":"编辑权限可修改备注"`) {
		t.Fatalf("editor patch: %d %s", status, body)
	}
	status, body = env.do(shared, http.MethodDelete, "/api/v1/profiles/"+created.ID, nil, sharedSession.CSRFToken, nil)
	expectError(t, status, body, http.StatusForbidden, "forbidden")

	status, body = env.do(owner, http.MethodDelete, "/api/v1/profiles/"+created.ID, nil, ownerSession.CSRFToken, nil)
	if status != http.StatusNoContent {
		t.Fatalf("delete profile: %d %s", status, body)
	}
	status, body = env.do(shared, http.MethodGet, "/api/v1/profiles/"+created.ID, nil, "", nil)
	expectError(t, status, body, http.StatusNotFound, "not_found")
	var birthCount, shareCount int
	_ = env.db.Get(&birthCount, `SELECT COUNT(*) FROM birth_infos WHERE profile_id = ?`, created.ID)
	_ = env.db.Get(&shareCount, `SELECT COUNT(*) FROM profile_shares WHERE profile_id = ?`, created.ID)
	if birthCount != 0 || shareCount != 0 {
		t.Fatalf("profile delete did not cascade: births=%d shares=%d", birthCount, shareCount)
	}

	status, body = env.do(admin, http.MethodGet, "/api/v1/admin/audit-logs?limit=100", nil, "", nil)
	if status != http.StatusOK {
		t.Fatalf("profile audit request: %d %s", status, body)
	}
	for _, action := range []string{"profile.created", "profile.birth_info_created", "profile.shared", "profile.updated", "profile.deleted"} {
		if !strings.Contains(string(body), action) {
			t.Fatalf("profile audit action %s missing: %s", action, body)
		}
	}
}

func TestProfileCalendarSnapshotPersistedAndImmutable(t *testing.T) {
	env := newTestEnv(t)
	admin, adminCSRF := env.adminLogin()
	env.createUser(admin, adminCSRF, "snapshot@example.test", "StrongPassw0rd-2026!", "历法快照验证", []string{"user"})
	user, session := env.userLogin("snapshot@example.test", "StrongPassw0rd-2026!", "user")

	status, body := env.do(user, http.MethodPost, "/api/v1/profiles", exactProfileBody("历法快照档案", "exact"), session.CSRFToken, nil)
	if status != http.StatusCreated {
		t.Fatalf("create profile: %d %s", status, body)
	}
	created := decode[profileDetailResponse](t, body)
	if created.CurrentBirth.Calendar == nil || created.CurrentBirth.Calendar.Instant == nil ||
		created.CurrentBirth.Calendar.Instant.UTC != "2024-02-10T00:30:00Z" {
		t.Fatalf("created birth snapshot not returned: %s", body)
	}
	if created.CurrentBirth.CalendarAlgorithmVersion != core.AlgorithmVersion ||
		created.CurrentBirth.CalendarRuleKey != core.RuleKey ||
		created.CurrentBirth.CalendarRuleVersion != core.RuleVersion ||
		created.CurrentBirth.CalendarDataVersion != core.DataVersion {
		t.Fatalf("created birth calendar versions wrong: %+v", created.CurrentBirth)
	}

	type storedSnapshot struct {
		Snapshot         string `db:"calendar_snapshot_encrypted"`
		AlgorithmVersion string `db:"calendar_algorithm_version"`
		RuleKey          string `db:"calendar_rule_key"`
		RuleVersion      string `db:"calendar_rule_version"`
		DataVersion      string `db:"calendar_data_version"`
	}
	var stored storedSnapshot
	if err := env.db.Get(&stored, `SELECT calendar_snapshot_encrypted, calendar_algorithm_version,
		calendar_rule_key, calendar_rule_version, calendar_data_version
		FROM birth_infos WHERE id = ?`, created.CurrentBirth.ID); err != nil {
		t.Fatalf("read stored birth snapshot: %v", err)
	}
	if !strings.HasPrefix(stored.Snapshot, "enc:v1:") || strings.Contains(stored.Snapshot, "2024-02-10") ||
		strings.Contains(stored.Snapshot, "甲辰") {
		t.Fatalf("calendar snapshot was not encrypted at rest")
	}
	if stored.AlgorithmVersion != core.AlgorithmVersion || stored.RuleKey != core.RuleKey ||
		stored.RuleVersion != core.RuleVersion || stored.DataVersion != core.DataVersion {
		t.Fatalf("stored calendar version columns wrong: %+v", stored)
	}

	// The history endpoint exposes the same immutable snapshot metadata.
	status, body = env.do(user, http.MethodGet, "/api/v1/profiles/"+created.ID+"/birth-infos", nil, "", nil)
	if status != http.StatusOK {
		t.Fatalf("birth snapshot history: %d %s", status, body)
	}
	var history struct {
		Items []struct {
			Version  int              `json:"version"`
			Calendar *calendarSummary `json:"calendar"`
			RuleKey  string           `json:"calendarRuleKey"`
			RuleVer  string           `json:"calendarRuleVersion"`
		} `json:"items"`
		Total int `json:"total"`
	}
	if err := json.Unmarshal(body, &history); err != nil || history.Total != 1 || len(history.Items) != 1 ||
		history.Items[0].Calendar == nil || history.Items[0].Calendar.Instant == nil ||
		history.Items[0].RuleKey != core.RuleKey || history.Items[0].RuleVer != core.RuleVersion {
		t.Fatalf("birth history snapshot metadata wrong: %s", body)
	}

	// Replace the authenticated snapshot with a validly sealed result carrying a
	// sentinel warning. A read must serve the stored snapshot instead of
	// recomputing from the input; only a holder of the test key can seal this.
	box, err := cryptox.NewFromBase64("MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY=")
	if err != nil {
		t.Fatalf("test encryption box: %v", err)
	}
	sentinelInput := core.Input{
		CalendarType: core.CalendarGregorian, Year: 2024, Month: 2, Day: 10,
		TimeAccuracy: core.AccuracyExact, Time: "08:30", Timezone: "Asia/Shanghai",
	}
	sentinelResult, err := core.Convert(sentinelInput)
	if err != nil {
		t.Fatalf("convert sentinel input: %v", err)
	}
	sentinelResult.Warnings = []string{"synthetic snapshot sentinel: stored result served"}
	sealed, err := box.SealJSON("birth_calendar:"+created.CurrentBirth.ID, profiles.CalendarSnapshot{
		SchemaVersion: profiles.CalendarSnapshotSchema, RuleKey: core.RuleKey, DataVersion: core.DataVersion,
		CapturedAt: time.Now().UTC(), Result: sentinelResult,
	})
	if err != nil {
		t.Fatalf("seal sentinel snapshot: %v", err)
	}
	if _, err := env.db.Exec(`UPDATE birth_infos SET calendar_snapshot_encrypted = ? WHERE id = ?`, sealed, created.CurrentBirth.ID); err != nil {
		t.Fatalf("store sentinel snapshot: %v", err)
	}
	status, body = env.do(user, http.MethodGet, "/api/v1/profiles/"+created.ID, nil, "", nil)
	if status != http.StatusOK {
		t.Fatalf("read sentinel snapshot: %d %s", status, body)
	}
	served := decode[profileDetailResponse](t, body)
	if served.Calendar == nil || len(served.Calendar.Warnings) == 0 ||
		!strings.Contains(served.Calendar.Warnings[0], "synthetic snapshot sentinel") ||
		served.CurrentBirth.Calendar == nil || len(served.CurrentBirth.Calendar.Warnings) == 0 {
		t.Fatalf("read recomputed instead of serving the persisted snapshot: %s", body)
	}

	// Changing an indexed version column without the matching authenticated
	// snapshot must fail closed rather than misattribute the record.
	if _, err := env.db.Exec(`UPDATE birth_infos SET calendar_rule_version = '9.9.9' WHERE id = ?`, created.CurrentBirth.ID); err != nil {
		t.Fatalf("tamper calendar rule version: %v", err)
	}
	status, body = env.do(user, http.MethodGet, "/api/v1/profiles/"+created.ID, nil, "", nil)
	expectError(t, status, body, http.StatusInternalServerError, "internal_error")

	// A legacy row with neither snapshot nor version columns remains readable
	// through the compatibility calculation path.
	if _, err := env.db.Exec(`UPDATE birth_infos SET calendar_snapshot_encrypted = '',
		calendar_algorithm_version = '', calendar_rule_key = '', calendar_rule_version = '',
		calendar_data_version = '' WHERE id = ?`, created.CurrentBirth.ID); err != nil {
		t.Fatalf("simulate legacy birth row: %v", err)
	}
	status, body = env.do(user, http.MethodGet, "/api/v1/profiles/"+created.ID, nil, "", nil)
	if status != http.StatusOK {
		t.Fatalf("read legacy birth row: %d %s", status, body)
	}
	legacy := decode[profileDetailResponse](t, body)
	if legacy.Calendar == nil || legacy.Calendar.Instant == nil || legacy.Calendar.Instant.UTC != "2024-02-10T00:30:00Z" {
		t.Fatalf("legacy fallback calendar wrong: %s", body)
	}
	if legacy.CurrentBirth.Calendar != nil || legacy.CurrentBirth.CalendarRuleVersion != "" {
		t.Fatalf("legacy row should not claim a stored snapshot: %s", body)
	}
}

func TestProfileBirthValidationAndCalendarPreview(t *testing.T) {
	env := newTestEnv(t)
	admin, adminCSRF := env.adminLogin()
	env.createUser(admin, adminCSRF, "calendar@example.test", "StrongPassw0rd-2026!", "历法校验", []string{"user"})
	user, session := env.userLogin("calendar@example.test", "StrongPassw0rd-2026!", "user")

	invalid := exactProfileBody("无效档案", "unknown")
	birth := invalid["birth"].(map[string]any)
	calendarInput := birth["calendar"].(map[string]any)
	calendarInput["time"] = "12:00"
	status, body := env.do(user, http.MethodPost, "/api/v1/profiles", invalid, session.CSRFToken, nil)
	expectError(t, status, body, http.StatusUnprocessableEntity, "validation_failed")

	invalid = exactProfileBody("夏令时缺口", "exact")
	birth = invalid["birth"].(map[string]any)
	calendarInput = birth["calendar"].(map[string]any)
	calendarInput["year"], calendarInput["month"], calendarInput["day"] = 2024, 3, 10
	calendarInput["time"], calendarInput["timezone"] = "02:30", "America/New_York"
	status, body = env.do(user, http.MethodPost, "/api/v1/profiles", invalid, session.CSRFToken, nil)
	expectError(t, status, body, http.StatusUnprocessableEntity, "validation_failed")

	status, body = env.do(user, http.MethodPost, "/api/v1/calendar/convert", calendarInput, "", nil)
	expectError(t, status, body, http.StatusUnprocessableEntity, "validation_failed")
	status, body = env.do(user, http.MethodPost, "/api/v1/calendar/convert", map[string]any{
		"calendarType": "lunar", "year": 2023, "month": 2, "day": 1, "isLeapMonth": true,
		"timeAccuracy": "exact", "time": "09:15", "timezone": "Asia/Shanghai",
	}, "", nil)
	if status != http.StatusOK || !strings.Contains(string(body), `"solarDate":{"year":2023,"month":3,"day":22}`) {
		t.Fatalf("calendar preview: %d %s", status, body)
	}
	status, body = env.do(user, http.MethodGet, "/api/v1/calendar/solar-terms?year=2024", nil, "", nil)
	if status != http.StatusOK || !strings.Contains(string(body), `"total":24`) || !strings.Contains(string(body), "立春") {
		t.Fatalf("solar terms: %d %s", status, body)
	}
	status, body = env.do(user, http.MethodGet, "/api/v1/calendar/solar-terms?year=bad", nil, "", nil)
	expectError(t, status, body, http.StatusBadRequest, "invalid_request")
}
