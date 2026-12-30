package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"mingli.local/platform/pkg/core/calendar"
)

func TestProfileLifecycleAndVersionHistory(t *testing.T) {
	store := newEncryptedTestStore(t)
	ctx := testContext(t)

	profileInput := validProfileInput()
	profileInput.DisplayName = "  合成档案甲  "
	profileInput.Relationship = " SELF "
	profileInput.Gender = ""
	profileInput.Notes = "  合成备注  "

	created, err := store.CreateProfile(ctx, profileInput, validBirthInput())
	if err != nil {
		t.Fatalf("CreateProfile() error = %v", err)
	}
	if !regexp.MustCompile(uuidV4Pattern).MatchString(created.ID) {
		t.Errorf("profile id %q is not a UUID v4", created.ID)
	}
	if created.DisplayName != "合成档案甲" {
		t.Errorf("DisplayName = %q, want trimmed value", created.DisplayName)
	}
	if created.Relationship != "self" || created.Gender != "unspecified" {
		t.Errorf("relationship/gender = (%q, %q), want (self, unspecified)", created.Relationship, created.Gender)
	}
	if created.Notes != "合成备注" {
		t.Errorf("Notes = %q, want trimmed value", created.Notes)
	}
	if created.CurrentVersion != 1 || created.BirthVersionCount != 1 || len(created.BirthVersions) != 1 {
		t.Fatalf("created version state = %+v", created)
	}
	v1 := created.BirthVersions[0]
	if v1.Version != 1 || v1.SchemaVersion != BirthSchemaVersion || v1.ProfileID != created.ID {
		t.Errorf("v1 metadata = %+v", v1)
	}
	if v1.Payload.Calendar.Time != "08:30:00" || v1.Payload.Calendar.TimeAccuracy != calendar.AccuracyExact {
		t.Errorf("v1 calendar normalized payload = %+v", v1.Payload.Calendar)
	}
	if v1.Payload.PlaceName != "合成测试地点" || !v1.Payload.TimezoneConfirmed {
		t.Errorf("v1 place payload = %+v", v1.Payload)
	}

	// Add version 2 with unknown time: nothing may be defaulted.
	birth2 := validBirthInput()
	birth2.Calendar = calendar.Input{
		CalendarType: calendar.CalendarGregorian, Year: 2024, Month: 2, Day: 4,
		TimeAccuracy: calendar.AccuracyUnknown, Timezone: "Asia/Shanghai",
	}
	birth2.PlaceName = "合成测试地点二"
	version2, err := store.AddBirthVersion(ctx, created.ID, birth2)
	if err != nil {
		t.Fatalf("AddBirthVersion(unknown) error = %v", err)
	}
	if version2.Version != 2 || version2.ID == v1.ID {
		t.Errorf("v2 identity = %+v", version2)
	}
	if version2.Payload.Calendar.Time != "" || version2.Payload.Calendar.RangeStart != "" ||
		version2.Payload.Calendar.RangeEnd != "" || version2.Payload.Calendar.Shichen != "" {
		t.Errorf("unknown-time v2 was filled with a time: %+v", version2.Payload.Calendar)
	}
	if version2.Payload.Calendar.TimeAccuracy != calendar.AccuracyUnknown {
		t.Errorf("v2 accuracy = %q, want unknown", version2.Payload.Calendar.TimeAccuracy)
	}

	// Add version 3 as a lunar leap month with exact time.
	birth3 := validBirthInput()
	birth3.Calendar = calendar.Input{
		CalendarType: calendar.CalendarLunar, Year: 2023, Month: 2, Day: 1, IsLeapMonth: true,
		TimeAccuracy: calendar.AccuracyExact, Time: "09:15", Timezone: "Asia/Shanghai",
	}
	version3, err := store.AddBirthVersion(ctx, created.ID, birth3)
	if err != nil {
		t.Fatalf("AddBirthVersion(leap lunar) error = %v", err)
	}
	if version3.Version != 3 || !version3.Payload.Calendar.IsLeapMonth || version3.Payload.Calendar.Time != "09:15:00" {
		t.Errorf("v3 payload = %+v", version3.Payload.Calendar)
	}

	detail, err := store.GetProfile(ctx, created.ID)
	if err != nil {
		t.Fatalf("GetProfile() error = %v", err)
	}
	if detail.CurrentVersion != 3 || detail.BirthVersionCount != 3 || len(detail.BirthVersions) != 3 {
		t.Fatalf("detail version state = %+v", detail)
	}
	// Newest first.
	if detail.BirthVersions[0].Version != 3 || detail.BirthVersions[1].Version != 2 || detail.BirthVersions[2].Version != 1 {
		t.Errorf("version order = [%d, %d, %d], want [3, 2, 1]",
			detail.BirthVersions[0].Version, detail.BirthVersions[1].Version, detail.BirthVersions[2].Version)
	}
	// Historical versions are unchanged by later appends.
	if detail.BirthVersions[2].Payload.Calendar.Time != "08:30:00" ||
		detail.BirthVersions[2].Payload.PlaceName != "合成测试地点" {
		t.Errorf("v1 payload was modified: %+v", detail.BirthVersions[2].Payload)
	}
	if detail.BirthVersions[1].Payload.Calendar.Time != "" {
		t.Errorf("v2 unknown time changed: %+v", detail.BirthVersions[1].Payload.Calendar)
	}

	profiles, err := store.ListProfiles(ctx)
	if err != nil {
		t.Fatalf("ListProfiles() error = %v", err)
	}
	if len(profiles) != 1 || profiles[0].ID != created.ID || profiles[0].CurrentVersion != 3 || profiles[0].BirthVersionCount != 3 {
		t.Errorf("ListProfiles() = %+v", profiles)
	}
	if profiles[0].DisplayName != "合成档案甲" {
		t.Errorf("list display name = %q", profiles[0].DisplayName)
	}
}

func TestBirthVersionsAreAppendOnlyAtTheSQLLayer(t *testing.T) {
	store := newEncryptedTestStore(t)
	ctx := testContext(t)
	created, err := store.CreateProfile(ctx, validProfileInput(), validBirthInput())
	if err != nil {
		t.Fatalf("CreateProfile() error = %v", err)
	}
	if _, err := store.AddBirthVersion(ctx, created.ID, validBirthInput()); err != nil {
		t.Fatalf("AddBirthVersion() error = %v", err)
	}
	var birthID, payload string
	if err := store.db.QueryRowContext(ctx,
		`SELECT id, payload_encrypted FROM local_birth_versions WHERE profile_id = ? AND version_no = 1`, created.ID).Scan(&birthID, &payload); err != nil {
		t.Fatalf("read birth row: %v", err)
	}
	if _, err := store.db.ExecContext(ctx,
		`UPDATE local_birth_versions SET payload_encrypted = 'tampered' WHERE id = ?`, birthID); err == nil {
		t.Fatal("direct UPDATE of a birth version succeeded, want immutability trigger to abort")
	} else if !strings.Contains(strings.ToLower(err.Error()), "append-only") && !strings.Contains(err.Error(), "immutable") {
		t.Errorf("immutability error = %q, want an append-only/immutable message", err.Error())
	}
	if _, err := store.db.ExecContext(ctx,
		`UPDATE local_birth_versions SET version_no = 99 WHERE id = ?`, birthID); err == nil {
		t.Fatal("direct UPDATE of a birth version number succeeded")
	}
	var storedPayload string
	if err := store.db.QueryRowContext(ctx,
		`SELECT payload_encrypted FROM local_birth_versions WHERE id = ?`, birthID).Scan(&storedPayload); err != nil {
		t.Fatalf("re-read birth row: %v", err)
	}
	if storedPayload != payload {
		t.Error("birth version ciphertext changed after rejected UPDATE")
	}
	detail, err := store.GetProfile(ctx, created.ID)
	if err != nil {
		t.Fatalf("GetProfile() after rejected updates error = %v", err)
	}
	if len(detail.BirthVersions) != 2 || detail.BirthVersions[0].Version != 2 || detail.BirthVersions[1].Version != 1 {
		t.Errorf("versions after rejected updates = %+v", detail.BirthVersions)
	}
}

func TestBirthInputPreservesAllUncertaintyKinds(t *testing.T) {
	store := newEncryptedTestStore(t)
	ctx := testContext(t)
	created, err := store.CreateProfile(ctx, validProfileInput(), validBirthInput())
	if err != nil {
		t.Fatalf("CreateProfile() error = %v", err)
	}
	cases := []struct {
		name     string
		input    calendar.Input
		check    func(calendar.Input) bool
		wantTime string
	}{
		{
			name: "approximate",
			input: calendar.Input{CalendarType: calendar.CalendarGregorian, Year: 2024, Month: 2, Day: 4,
				TimeAccuracy: calendar.AccuracyApproximate, Time: "12:00", Timezone: "Asia/Shanghai"},
			wantTime: "12:00:00",
			check: func(in calendar.Input) bool {
				return in.TimeAccuracy == calendar.AccuracyApproximate && in.Time == "12:00:00"
			},
		},
		{
			name: "range",
			input: calendar.Input{CalendarType: calendar.CalendarGregorian, Year: 2024, Month: 2, Day: 4,
				TimeAccuracy: calendar.AccuracyRange, RangeStart: "08:00", RangeEnd: "10:00", Timezone: "Asia/Shanghai"},
			check: func(in calendar.Input) bool {
				return in.TimeAccuracy == calendar.AccuracyRange && in.RangeStart == "08:00:00" && in.RangeEnd == "10:00:00" &&
					in.Time == "" && in.Shichen == ""
			},
		},
		{
			name: "shichen",
			input: calendar.Input{CalendarType: calendar.CalendarGregorian, Year: 2024, Month: 2, Day: 4,
				TimeAccuracy: calendar.AccuracyShichen, Shichen: "申", Timezone: "Asia/Shanghai"},
			check: func(in calendar.Input) bool {
				return in.TimeAccuracy == calendar.AccuracyShichen && in.Shichen == "申" && in.Time == ""
			},
		},
		{
			name: "unknown",
			input: calendar.Input{CalendarType: calendar.CalendarGregorian, Year: 2024, Month: 2, Day: 4,
				TimeAccuracy: calendar.AccuracyUnknown, Timezone: "Asia/Shanghai"},
			check: func(in calendar.Input) bool {
				return in.TimeAccuracy == calendar.AccuracyUnknown && in.Time == "" && in.RangeStart == "" &&
					in.RangeEnd == "" && in.Shichen == ""
			},
		},
	}
	for i, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			birth := validBirthInput()
			birth.Calendar = tc.input
			version, err := store.AddBirthVersion(ctx, created.ID, birth)
			if err != nil {
				t.Fatalf("AddBirthVersion(%s) error = %v", tc.name, err)
			}
			if version.Version != i+2 {
				t.Errorf("version = %d, want %d", version.Version, i+2)
			}
			if !tc.check(version.Payload.Calendar) {
				t.Errorf("stored calendar = %+v, did not preserve %s uncertainty", version.Payload.Calendar, tc.name)
			}
			if tc.wantTime != "" && version.Payload.Calendar.Time != tc.wantTime {
				t.Errorf("time = %q, want %q", version.Payload.Calendar.Time, tc.wantTime)
			}
			// Range/shichen/unknown must never carry a synthesized clock value.
			if tc.name == "range" || tc.name == "shichen" || tc.name == "unknown" {
				if version.Payload.Calendar.Time != "" {
					t.Errorf("%s received a defaulted time %q", tc.name, version.Payload.Calendar.Time)
				}
			}
		})
	}
	detail, err := store.GetProfile(ctx, created.ID)
	if err != nil {
		t.Fatalf("GetProfile() error = %v", err)
	}
	if len(detail.BirthVersions) != 5 {
		t.Errorf("birth versions = %d, want 5 (initial + 4 uncertainty kinds)", len(detail.BirthVersions))
	}
}

func TestProfileValidationRejectsBadInput(t *testing.T) {
	store := newEncryptedTestStore(t)
	ctx := testContext(t)

	longName := strings.Repeat("命", MaxProfileNameRunes+1)
	longNotes := strings.Repeat("注", MaxProfileNotesRunes+1)
	longPlace := strings.Repeat("地", MaxBirthPlaceRunes+1)

	cal := func(mutate func(*calendar.Input)) calendar.Input {
		in := validBirthInput().Calendar
		mutate(&in)
		return in
	}

	cases := []struct {
		name    string
		profile ProfileInput
		birth   BirthInput
		wantSub string
	}{
		{name: "empty display name", profile: ProfileInput{DisplayName: "   ", Relationship: "self"}, birth: validBirthInput(), wantSub: "档案名称"},
		{name: "name too long", profile: ProfileInput{DisplayName: longName, Relationship: "self"}, birth: validBirthInput(), wantSub: "档案名称"},
		{name: "invalid relationship", profile: ProfileInput{DisplayName: "档案", Relationship: "enemy"}, birth: validBirthInput(), wantSub: "关系类型"},
		{name: "empty relationship", profile: ProfileInput{DisplayName: "档案"}, birth: validBirthInput(), wantSub: "关系类型"},
		{name: "invalid gender", profile: ProfileInput{DisplayName: "档案", Relationship: "self", Gender: "robot"}, birth: validBirthInput(), wantSub: "性别"},
		{name: "notes too long", profile: ProfileInput{DisplayName: "档案", Relationship: "self", Notes: longNotes}, birth: validBirthInput(), wantSub: "备注"},
		{name: "invalid calendar type", profile: validProfileInput(), birth: func() BirthInput {
			b := validBirthInput()
			b.Calendar = cal(func(in *calendar.Input) { in.CalendarType = "julian" })
			return b
		}(), wantSub: "历法类型"},
		{name: "invalid date", profile: validProfileInput(), birth: func() BirthInput {
			b := validBirthInput()
			b.Calendar = cal(func(in *calendar.Input) { in.Month = 2; in.Day = 30 })
			return b
		}(), wantSub: "公历日期"},
		{name: "empty timezone", profile: validProfileInput(), birth: func() BirthInput {
			b := validBirthInput()
			b.Calendar = cal(func(in *calendar.Input) { in.Timezone = "" })
			return b
		}(), wantSub: "IANA 时区"},
		{name: "unknown time with default clock", profile: validProfileInput(), birth: func() BirthInput {
			b := validBirthInput()
			b.Calendar = cal(func(in *calendar.Input) { in.TimeAccuracy = calendar.AccuracyUnknown })
			return b
		}(), wantSub: "未知"},
		{name: "exact time missing", profile: validProfileInput(), birth: func() BirthInput {
			b := validBirthInput()
			b.Calendar = cal(func(in *calendar.Input) { in.Time = "" })
			return b
		}(), wantSub: "HH:MM"},
		{name: "range reversed", profile: validProfileInput(), birth: func() BirthInput {
			b := validBirthInput()
			b.Calendar = cal(func(in *calendar.Input) {
				in.TimeAccuracy = calendar.AccuracyRange
				in.Time = ""
				in.RangeStart = "11:00"
				in.RangeEnd = "09:00"
			})
			return b
		}(), wantSub: "时间范围"},
		{name: "invalid shichen", profile: validProfileInput(), birth: func() BirthInput {
			b := validBirthInput()
			b.Calendar = cal(func(in *calendar.Input) {
				in.TimeAccuracy = calendar.AccuracyShichen
				in.Time = ""
				in.Shichen = "午时"
			})
			return b
		}(), wantSub: "时辰"},
		{name: "DST gap", profile: validProfileInput(), birth: func() BirthInput {
			b := validBirthInput()
			b.Calendar = calendar.Input{CalendarType: calendar.CalendarGregorian, Year: 2024, Month: 3, Day: 10,
				TimeAccuracy: calendar.AccuracyExact, Time: "02:30", Timezone: "America/New_York"}
			return b
		}(), wantSub: "不存在"},
		{name: "DST overlap", profile: validProfileInput(), birth: func() BirthInput {
			b := validBirthInput()
			b.Calendar = calendar.Input{CalendarType: calendar.CalendarGregorian, Year: 2024, Month: 11, Day: 3,
				TimeAccuracy: calendar.AccuracyExact, Time: "01:30", Timezone: "America/New_York"}
			return b
		}(), wantSub: "两个可能时刻"},
		{name: "invalid leap month", profile: validProfileInput(), birth: func() BirthInput {
			b := validBirthInput()
			b.Calendar = calendar.Input{CalendarType: calendar.CalendarLunar, Year: 2023, Month: 3, Day: 1, IsLeapMonth: true,
				TimeAccuracy: calendar.AccuracyUnknown, Timezone: "Asia/Shanghai"}
			return b
		}(), wantSub: "闰月"},
		{name: "place too long", profile: validProfileInput(), birth: func() BirthInput {
			b := validBirthInput()
			b.PlaceName = longPlace
			return b
		}(), wantSub: "地点"},
		{name: "latitude without longitude", profile: validProfileInput(), birth: func() BirthInput {
			b := validBirthInput()
			b.Longitude = nil
			return b
		}(), wantSub: "经纬度"},
		{name: "latitude out of range", profile: validProfileInput(), birth: func() BirthInput {
			b := validBirthInput()
			b.Latitude = float64Ptr(91)
			return b
		}(), wantSub: "纬度"},
		{name: "longitude out of range", profile: validProfileInput(), birth: func() BirthInput {
			b := validBirthInput()
			b.Longitude = float64Ptr(-181)
			return b
		}(), wantSub: "经度"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := store.CreateProfile(ctx, tc.profile, tc.birth)
			if err == nil {
				t.Fatalf("CreateProfile() accepted invalid input (%s)", tc.name)
			}
			if !strings.Contains(err.Error(), tc.wantSub) {
				t.Errorf("error = %q, want substring %q", err.Error(), tc.wantSub)
			}
		})
	}
	profiles, err := store.ListProfiles(ctx)
	if err != nil {
		t.Fatalf("ListProfiles() error = %v", err)
	}
	if len(profiles) != 0 {
		t.Errorf("invalid input persisted %d profiles, want 0", len(profiles))
	}
	var count int
	if err := store.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM local_birth_versions`).Scan(&count); err != nil {
		t.Fatalf("count birth versions: %v", err)
	}
	if count != 0 {
		t.Errorf("invalid input persisted %d birth versions, want 0", count)
	}

	// Boundary values that must be accepted.
	okProfile := ProfileInput{DisplayName: strings.Repeat("命", MaxProfileNameRunes), Relationship: "other", Gender: "other", Notes: strings.Repeat("注", MaxProfileNotesRunes)}
	if _, err := store.CreateProfile(ctx, okProfile, validBirthInput()); err != nil {
		t.Errorf("80-rune name / 1000-rune notes rejected: %v", err)
	}
}

func TestDeleteProfileCascadesAndKeepsUnrelatedData(t *testing.T) {
	store := newEncryptedTestStore(t)
	ctx := testContext(t)
	created, err := store.CreateProfile(ctx, validProfileInput(), validBirthInput())
	if err != nil {
		t.Fatalf("CreateProfile() error = %v", err)
	}
	if _, err := store.AddBirthVersion(ctx, created.ID, validBirthInput()); err != nil {
		t.Fatalf("AddBirthVersion() error = %v", err)
	}
	linked, err := store.SaveCalendarRecord(ctx, validBirthInput().Calendar, created.ID)
	if err != nil {
		t.Fatalf("SaveCalendarRecord(linked) error = %v", err)
	}
	unlinked, err := store.SaveCalendarRecord(ctx, validBirthInput().Calendar, "")
	if err != nil {
		t.Fatalf("SaveCalendarRecord(unlinked) error = %v", err)
	}
	diagnostic, err := store.RecordCheck(ctx, "删除档案前的诊断")
	if err != nil {
		t.Fatalf("RecordCheck() error = %v", err)
	}

	if err := store.DeleteProfile(ctx, created.ID); err != nil {
		t.Fatalf("DeleteProfile() error = %v", err)
	}
	if _, err := store.GetProfile(ctx, created.ID); !errors.Is(err, ErrProfileNotFound) {
		t.Errorf("GetProfile() after delete error = %v, want ErrProfileNotFound", err)
	}
	if err := store.DeleteProfile(ctx, created.ID); !errors.Is(err, ErrProfileNotFound) {
		t.Errorf("second DeleteProfile() error = %v, want ErrProfileNotFound", err)
	}
	if _, err := store.AddBirthVersion(ctx, created.ID, validBirthInput()); !errors.Is(err, ErrProfileNotFound) {
		t.Errorf("AddBirthVersion() after delete error = %v, want ErrProfileNotFound", err)
	}
	if _, err := store.SaveCalendarRecord(ctx, validBirthInput().Calendar, created.ID); !errors.Is(err, ErrProfileNotFound) {
		t.Errorf("SaveCalendarRecord() for deleted profile error = %v, want ErrProfileNotFound", err)
	}
	if _, err := store.GetCalendarRecord(ctx, linked.ID); !errors.Is(err, ErrCalendarRecordNotFound) {
		t.Errorf("linked calendar record survived profile deletion: err = %v", err)
	}
	if _, err := store.GetCalendarRecord(ctx, unlinked.ID); err != nil {
		t.Errorf("unlinked calendar record did not survive profile deletion: %v", err)
	}

	counts := map[string]int{}
	for _, table := range []string{"local_profiles", "local_birth_versions", "local_calendar_records", "local_diagnostics"} {
		var count int
		if err := store.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM `+table).Scan(&count); err != nil {
			t.Fatalf("count %s: %v", table, err)
		}
		counts[table] = count
	}
	if counts["local_profiles"] != 0 {
		t.Errorf("profiles left = %d, want 0", counts["local_profiles"])
	}
	if counts["local_birth_versions"] != 0 {
		t.Errorf("birth versions left = %d, want 0 (cascade)", counts["local_birth_versions"])
	}
	if counts["local_calendar_records"] != 1 {
		t.Errorf("calendar records left = %d, want 1 unlinked record", counts["local_calendar_records"])
	}
	if counts["local_diagnostics"] != 1 {
		t.Errorf("diagnostics left = %d, want 1 (R0 data unaffected)", counts["local_diagnostics"])
	}
	records, err := store.ListChecks(ctx, 0)
	if err != nil {
		t.Fatalf("ListChecks() error = %v", err)
	}
	if len(records) != 1 || records[0].ID != diagnostic.ID {
		t.Errorf("diagnostics after profile delete = %+v", records)
	}
}

func TestProfileNotFoundAndInvalidIDs(t *testing.T) {
	store := newEncryptedTestStore(t)
	ctx := testContext(t)

	if _, err := store.GetProfile(ctx, ""); err == nil {
		t.Error("GetProfile(\"\") succeeded, want validation error")
	}
	if _, err := store.GetProfile(ctx, "   "); err == nil {
		t.Error("GetProfile(whitespace) succeeded, want validation error")
	}
	if _, err := store.GetProfile(ctx, strings.Repeat("x", 65)); err == nil {
		t.Error("GetProfile(65 chars) succeeded, want validation error")
	}
	if _, err := store.GetProfile(ctx, "00000000-0000-4000-8000-000000000000"); !errors.Is(err, ErrProfileNotFound) {
		t.Errorf("GetProfile(missing) error = %v, want ErrProfileNotFound", err)
	}
	if err := store.DeleteProfile(ctx, ""); err == nil {
		t.Error("DeleteProfile(\"\") succeeded, want validation error")
	}
	if err := store.DeleteProfile(ctx, "00000000-0000-4000-8000-000000000000"); !errors.Is(err, ErrProfileNotFound) {
		t.Errorf("DeleteProfile(missing) error = %v, want ErrProfileNotFound", err)
	}
	if _, err := store.AddBirthVersion(ctx, "00000000-0000-4000-8000-000000000000", validBirthInput()); !errors.Is(err, ErrProfileNotFound) {
		t.Errorf("AddBirthVersion(missing) error = %v, want ErrProfileNotFound", err)
	}
	profiles, err := store.ListProfiles(ctx)
	if err != nil {
		t.Fatalf("ListProfiles() error = %v", err)
	}
	if profiles == nil {
		t.Error("ListProfiles() returned nil, want empty non-nil slice")
	}
	if len(profiles) != 0 {
		t.Errorf("ListProfiles() = %+v, want empty", profiles)
	}
}

func TestProfileListOrdersByLatestActivity(t *testing.T) {
	store := newEncryptedTestStore(t)
	ctx := testContext(t)
	base := time.Date(2026, 12, 30, 6, 0, 0, 0, time.UTC)
	clock := base
	store.now = func() time.Time { return clock }

	firstInput := validProfileInput()
	firstInput.DisplayName = "先创建"
	secondInput := validProfileInput()
	secondInput.DisplayName = "后创建"

	clock = base
	first, err := store.CreateProfile(ctx, firstInput, validBirthInput())
	if err != nil {
		t.Fatalf("CreateProfile(first) error = %v", err)
	}
	clock = base.Add(time.Minute)
	second, err := store.CreateProfile(ctx, secondInput, validBirthInput())
	if err != nil {
		t.Fatalf("CreateProfile(second) error = %v", err)
	}

	profiles, err := store.ListProfiles(ctx)
	if err != nil {
		t.Fatalf("ListProfiles() error = %v", err)
	}
	if len(profiles) != 2 || profiles[0].ID != second.ID || profiles[1].ID != first.ID {
		t.Errorf("initial order = [%+v], want newest first", profiles)
	}

	// Appending a version bumps updated_at so the profile moves to the front;
	// createdAt of the profile itself is unchanged.
	clock = base.Add(2 * time.Minute)
	if _, err := store.AddBirthVersion(ctx, first.ID, validBirthInput()); err != nil {
		t.Fatalf("AddBirthVersion() error = %v", err)
	}
	profiles, err = store.ListProfiles(ctx)
	if err != nil {
		t.Fatalf("ListProfiles() after version error = %v", err)
	}
	if profiles[0].ID != first.ID || profiles[1].ID != second.ID {
		t.Errorf("order after new version = [%s, %s], want first profile first", profiles[0].ID, profiles[1].ID)
	}
	if profiles[0].CreatedAt != base.Format(createdAtLayout) {
		t.Errorf("createdAt changed to %q, want original %q", profiles[0].CreatedAt, base.Format(createdAtLayout))
	}
	if profiles[0].UpdatedAt != base.Add(2*time.Minute).Format(createdAtLayout) {
		t.Errorf("updatedAt = %q, want latest version time", profiles[0].UpdatedAt)
	}
}

func TestProfileDetailJSONNeverLeaksCiphertext(t *testing.T) {
	store := newEncryptedTestStore(t)
	ctx := testContext(t)
	created, err := store.CreateProfile(ctx, validProfileInput(), validBirthInput())
	if err != nil {
		t.Fatalf("CreateProfile() error = %v", err)
	}
	payload, err := json.Marshal(created)
	if err != nil {
		t.Fatalf("json.Marshal(ProfileDetail) error = %v", err)
	}
	text := string(payload)
	for _, forbidden := range []string{"enc:v1:", "payloadEncrypted", "payload_encrypted"} {
		if strings.Contains(text, forbidden) {
			t.Errorf("ProfileDetail JSON leaks %q: %s", forbidden, text)
		}
	}
	for _, wanted := range []string{`"displayName"`, `"birthVersions"`, `"payload"`, `"calendar"`, `"timezoneConfirmed"`} {
		if !strings.Contains(text, wanted) {
			t.Errorf("ProfileDetail JSON is missing %s: %s", wanted, text)
		}
	}
}

func TestProfilePersistenceAcrossRestartWithAutoKey(t *testing.T) {
	t.Setenv(EncryptionKeyEnv, "")
	dir := filepath.Join(t.TempDir(), "restart-auto")
	path := filepath.Join(dir, "desktop.db")
	store, err := OpenStore(path)
	if err != nil {
		t.Fatalf("OpenStore() error = %v", err)
	}
	ctx := testContext(t)
	created, err := store.CreateProfile(ctx, validProfileInput(), validBirthInput())
	if err != nil {
		t.Fatalf("CreateProfile() error = %v", err)
	}
	if err := store.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, DesktopKeyFileName)); err != nil {
		t.Fatalf("desktop.key was not created: %v", err)
	}
	reopened, err := OpenStore(path)
	if err != nil {
		t.Fatalf("reopen OpenStore() error = %v", err)
	}
	defer reopened.Close()
	got, err := reopened.GetProfile(ctx, created.ID)
	if err != nil {
		t.Fatalf("GetProfile() after restart error = %v", err)
	}
	if got.DisplayName != validProfileInput().DisplayName || len(got.BirthVersions) != 1 {
		t.Errorf("profile after restart = %+v", got)
	}
}
