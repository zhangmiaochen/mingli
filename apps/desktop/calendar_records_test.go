package main

import (
	"encoding/json"
	"errors"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"mingli.local/platform/pkg/core/calendar"
)

func exactCalendarInput(year, month, day int, clock, timezone string) calendar.Input {
	return calendar.Input{
		CalendarType: calendar.CalendarGregorian, Year: year, Month: month, Day: day,
		TimeAccuracy: calendar.AccuracyExact, Time: clock, Timezone: timezone,
	}
}

func unknownCalendarInput(year, month, day int, timezone string) calendar.Input {
	return calendar.Input{
		CalendarType: calendar.CalendarGregorian, Year: year, Month: month, Day: day,
		TimeAccuracy: calendar.AccuracyUnknown, Timezone: timezone,
	}
}

func TestConvertCalendarUsesRootCore(t *testing.T) {
	result, err := ConvertCalendar(exactCalendarInput(2024, 2, 10, "08:30", "Asia/Shanghai"))
	if err != nil {
		t.Fatalf("ConvertCalendar() error = %v", err)
	}
	if result.Instant == nil || result.Instant.UTC != "2024-02-10T00:30:00Z" || result.Instant.OffsetSeconds != 28800 || result.Instant.DST {
		t.Errorf("instant = %+v", result.Instant)
	}
	if result.LunarDate != (calendar.LunarDate{Year: 2024, Month: 1, Day: 1}) {
		t.Errorf("lunar date = %+v", result.LunarDate)
	}
	if result.GanZhi.Year != "甲辰" || result.GanZhi.Month != "丙寅" || result.GanZhi.Day != "甲辰" || result.GanZhi.Time == "" {
		t.Errorf("ganzhi = %+v", result.GanZhi)
	}
	if result.Provenance.AlgorithmVersion != calendar.AlgorithmVersion ||
		result.Provenance.RuleVersion != calendar.RuleVersion ||
		result.Provenance.CalendarLibrary != calendar.LibraryVersion ||
		result.Provenance.TimezoneData != calendar.TimezoneSource {
		t.Errorf("provenance = %+v", result.Provenance)
	}

	unknown, err := ConvertCalendar(unknownCalendarInput(2024, 2, 4, "Asia/Shanghai"))
	if err != nil {
		t.Fatalf("ConvertCalendar(unknown) error = %v", err)
	}
	if unknown.Instant != nil || unknown.GanZhi.Time != "" || len(unknown.Warnings) == 0 {
		t.Errorf("unknown time result = %+v", unknown)
	}
	if !strings.Contains(unknown.Warnings[0], "12:00") {
		t.Errorf("unknown time warning = %q", unknown.Warnings[0])
	}

	if _, err := ConvertCalendar(exactCalendarInput(2024, 3, 10, "02:30", "America/New_York")); err == nil {
		t.Error("DST gap was accepted")
	} else if !strings.Contains(err.Error(), "不存在") {
		t.Errorf("DST gap error = %q", err.Error())
	}
	if _, err := ConvertCalendar(exactCalendarInput(2024, 11, 3, "01:30", "America/New_York")); err == nil {
		t.Error("DST overlap was accepted")
	} else if !strings.Contains(err.Error(), "两个可能时刻") {
		t.Errorf("DST overlap error = %q", err.Error())
	}
}

func TestSaveCalendarRecordStoresImmutableSnapshot(t *testing.T) {
	store := newEncryptedTestStore(t)
	ctx := testContext(t)
	profile, err := store.CreateProfile(ctx, validProfileInput(), validBirthInput())
	if err != nil {
		t.Fatalf("CreateProfile() error = %v", err)
	}
	input := exactCalendarInput(2024, 2, 10, "08:30", "Asia/Shanghai")
	preview, err := ConvertCalendar(input)
	if err != nil {
		t.Fatalf("ConvertCalendar() error = %v", err)
	}

	saved, err := store.SaveCalendarRecord(ctx, input, profile.ID)
	if err != nil {
		t.Fatalf("SaveCalendarRecord() error = %v", err)
	}
	if !saved.Immutable {
		t.Error("saved record Immutable = false, want true")
	}
	if saved.ProfileID != profile.ID || saved.Input.Time != "08:30:00" {
		t.Errorf("saved record identity = %+v", saved)
	}
	if !reflect.DeepEqual(saved.Result, preview) {
		t.Errorf("saved result differs from preview:\n saved = %+v\n preview = %+v", saved.Result, preview)
	}
	expectedProvenance := CalendarRecordProvenance{
		AlgorithmVersion: calendar.AlgorithmVersion,
		RuleVersion:      calendar.RuleVersion,
		CalendarLibrary:  calendar.LibraryVersion,
		TimezoneData:     calendar.TimezoneSource,
		SolarTermZone:    "UTC+08:00",
		DataVersion:      CalendarDataVersion,
	}
	if saved.Provenance != expectedProvenance {
		t.Errorf("provenance = %+v, want %+v", saved.Provenance, expectedProvenance)
	}
	if _, err := time.Parse(time.RFC3339Nano, saved.CreatedAt); err != nil {
		t.Errorf("createdAt %q is not RFC3339: %v", saved.CreatedAt, err)
	}

	// The clear provenance columns mirror the encrypted snapshot.
	var algorithm, rule, library, tz, termZone, dataVersion string
	if err := store.db.QueryRowContext(ctx,
		`SELECT algorithm_version, rule_version, calendar_library, timezone_data, solar_term_zone, data_version
		 FROM local_calendar_records WHERE id = ?`, saved.ID,
	).Scan(&algorithm, &rule, &library, &tz, &termZone, &dataVersion); err != nil {
		t.Fatalf("read provenance columns: %v", err)
	}
	if algorithm != expectedProvenance.AlgorithmVersion || rule != expectedProvenance.RuleVersion ||
		library != expectedProvenance.CalendarLibrary || tz != expectedProvenance.TimezoneData ||
		termZone != expectedProvenance.SolarTermZone || dataVersion != expectedProvenance.DataVersion {
		t.Errorf("stored provenance columns = %q/%q/%q/%q/%q/%q", algorithm, rule, library, tz, termZone, dataVersion)
	}

	// Read-only: the detail is returned from the snapshot, not recomputed.
	got, err := store.GetCalendarRecord(ctx, saved.ID)
	if err != nil {
		t.Fatalf("GetCalendarRecord() error = %v", err)
	}
	if !reflect.DeepEqual(got.Result, saved.Result) || !reflect.DeepEqual(got.Input, saved.Input) ||
		got.ProfileID != profile.ID || got.Provenance != saved.Provenance || !got.Immutable {
		t.Errorf("GetCalendarRecord() = %+v, want stored snapshot %+v", got, saved)
	}

	// The SQL layer rejects any UPDATE of an immutable record.
	if _, err := store.db.ExecContext(ctx,
		`UPDATE local_calendar_records SET algorithm_version = '9.9.9' WHERE id = ?`, saved.ID); err == nil {
		t.Fatal("direct UPDATE of a calendar record succeeded, want immutability trigger to abort")
	} else if !strings.Contains(strings.ToLower(err.Error()), "immutable") {
		t.Errorf("immutability error = %q, want an immutable message", err.Error())
	}
	if _, err := store.db.ExecContext(ctx,
		`UPDATE local_calendar_records SET result_encrypted = 'tampered' WHERE id = ?`, saved.ID); err == nil {
		t.Fatal("direct UPDATE of result_encrypted succeeded")
	}

	// If the trigger is dropped and provenance columns are tampered with, the
	// read path must detect the mismatch with the authenticated snapshot.
	if _, err := store.db.ExecContext(ctx, `DROP TRIGGER trg_local_calendar_records_immutable`); err != nil {
		t.Fatalf("drop trigger: %v", err)
	}
	if _, err := store.db.ExecContext(ctx,
		`UPDATE local_calendar_records SET algorithm_version = '9.9.9' WHERE id = ?`, saved.ID); err != nil {
		t.Fatalf("tamper provenance column: %v", err)
	}
	if _, err := store.GetCalendarRecord(ctx, saved.ID); err == nil {
		t.Error("GetCalendarRecord() served a record whose provenance columns disagree with its authenticated snapshot")
	} else if !strings.Contains(err.Error(), "版本信息") {
		t.Errorf("tampered provenance error = %q, want a version mismatch error", err.Error())
	}
}

func TestSaveCalendarRecordRejectsInvalidInputWithoutWriting(t *testing.T) {
	store := newEncryptedTestStore(t)
	ctx := testContext(t)

	invalidInputs := []calendar.Input{
		exactCalendarInput(2024, 3, 10, "02:30", "America/New_York"),
		exactCalendarInput(2024, 11, 3, "01:30", "America/New_York"),
		{CalendarType: calendar.CalendarGregorian, Year: 2024, Month: 2, Day: 30, TimeAccuracy: calendar.AccuracyUnknown, Timezone: "Asia/Shanghai"},
		{CalendarType: calendar.CalendarGregorian, Year: 2024, Month: 2, Day: 4, TimeAccuracy: calendar.AccuracyUnknown, Time: "12:00", Timezone: "Asia/Shanghai"},
		{CalendarType: calendar.CalendarLunar, Year: 2023, Month: 3, Day: 1, IsLeapMonth: true, TimeAccuracy: calendar.AccuracyUnknown, Timezone: "Asia/Shanghai"},
	}
	for _, input := range invalidInputs {
		if _, err := store.SaveCalendarRecord(ctx, input, ""); err == nil {
			t.Errorf("SaveCalendarRecord(%+v) succeeded, want validation error", input)
		}
	}
	var count int
	if err := store.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM local_calendar_records`).Scan(&count); err != nil {
		t.Fatalf("count records: %v", err)
	}
	if count != 0 {
		t.Errorf("invalid inputs persisted %d calendar records, want 0", count)
	}

	// A nonexistent profile id must not leave an orphan record.
	if _, err := store.SaveCalendarRecord(ctx, exactCalendarInput(2024, 2, 10, "08:30", "Asia/Shanghai"),
		"00000000-0000-4000-8000-000000000000"); !errors.Is(err, ErrProfileNotFound) {
		t.Errorf("SaveCalendarRecord(missing profile) error = %v, want ErrProfileNotFound", err)
	}
	if err := store.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM local_calendar_records`).Scan(&count); err != nil {
		t.Fatalf("count records after missing profile: %v", err)
	}
	if count != 0 {
		t.Errorf("missing profile persisted %d calendar records, want 0", count)
	}
}

func TestCalendarRecordQueriesByProfileTimeAndLocalDate(t *testing.T) {
	store := newEncryptedTestStore(t)
	ctx := testContext(t)
	base := time.Date(2026, 12, 30, 6, 0, 0, 0, time.UTC)
	clock := base
	store.now = func() time.Time { return clock }

	firstProfile, err := store.CreateProfile(ctx, validProfileInput(), validBirthInput())
	if err != nil {
		t.Fatalf("CreateProfile(first) error = %v", err)
	}
	secondProfileInput := validProfileInput()
	secondProfileInput.DisplayName = "合成档案乙"
	secondProfile, err := store.CreateProfile(ctx, secondProfileInput, validBirthInput())
	if err != nil {
		t.Fatalf("CreateProfile(second) error = %v", err)
	}

	clock = base.Add(time.Minute)
	recordA, err := store.SaveCalendarRecord(ctx, exactCalendarInput(2024, 2, 10, "08:30", "Asia/Shanghai"), firstProfile.ID)
	if err != nil {
		t.Fatalf("SaveCalendarRecord(A) error = %v", err)
	}
	clock = base.Add(2 * time.Minute)
	recordB, err := store.SaveCalendarRecord(ctx, unknownCalendarInput(2024, 2, 4, "Asia/Shanghai"), secondProfile.ID)
	if err != nil {
		t.Fatalf("SaveCalendarRecord(B) error = %v", err)
	}
	clock = base.Add(3 * time.Minute)
	recordC, err := store.SaveCalendarRecord(ctx, exactCalendarInput(2023, 3, 22, "09:15", "Asia/Shanghai"), "")
	if err != nil {
		t.Fatalf("SaveCalendarRecord(C) error = %v", err)
	}
	clock = base.Add(4 * time.Minute)
	recordD, err := store.SaveCalendarRecord(ctx, calendar.Input{
		CalendarType: calendar.CalendarLunar, Year: 2023, Month: 2, Day: 1, IsLeapMonth: true,
		TimeAccuracy: calendar.AccuracyExact, Time: "09:15:30", Timezone: "Asia/Shanghai",
	}, firstProfile.ID)
	if err != nil {
		t.Fatalf("SaveCalendarRecord(D) error = %v", err)
	}

	all, err := store.ListCalendarRecords(ctx, CalendarRecordQuery{})
	if err != nil {
		t.Fatalf("ListCalendarRecords(all) error = %v", err)
	}
	if len(all) != 4 {
		t.Fatalf("ListCalendarRecords(all) returned %d, want 4", len(all))
	}
	wantOrder := []string{recordD.ID, recordC.ID, recordB.ID, recordA.ID}
	for i, want := range wantOrder {
		if all[i].ID != want {
			t.Errorf("all[%d].ID = %s, want %s (newest first)", i, all[i].ID, want)
		}
	}
	if !all[0].HasInstant || all[0].InstantUTC != "2023-03-22T01:15:30Z" {
		t.Errorf("record D instant summary = (%t, %q)", all[0].HasInstant, all[0].InstantUTC)
	}
	if !all[1].HasInstant || all[1].InstantUTC != "2023-03-22T01:15:00Z" {
		t.Errorf("record C instant summary = (%t, %q)", all[1].HasInstant, all[1].InstantUTC)
	}
	if all[2].HasInstant || all[2].InstantUTC != "" {
		t.Errorf("record B unknown-time record has instant: %+v", all[2])
	}
	if len(all[2].Warnings) == 0 {
		t.Errorf("record B warnings missing: %+v", all[2])
	}

	byProfile, err := store.ListCalendarRecords(ctx, CalendarRecordQuery{ProfileID: firstProfile.ID})
	if err != nil {
		t.Fatalf("ListCalendarRecords(profile) error = %v", err)
	}
	if len(byProfile) != 2 || byProfile[0].ID != recordD.ID || byProfile[1].ID != recordA.ID {
		t.Errorf("byProfile = %+v", byProfile)
	}

	byDate, err := store.ListCalendarRecords(ctx, CalendarRecordQuery{LocalDate: "2024-02-10"})
	if err != nil {
		t.Fatalf("ListCalendarRecords(localDate 2024-02-10) error = %v", err)
	}
	if len(byDate) != 1 || byDate[0].ID != recordA.ID || byDate[0].Input.CalendarType != calendar.CalendarGregorian {
		t.Errorf("byDate 2024-02-10 = %+v", byDate)
	}

	// The lunar leap-month input (record D) resolves to Gregorian 2023-03-22,
	// so a local-date query matches both record C and record D.
	byLunarSolarDate, err := store.ListCalendarRecords(ctx, CalendarRecordQuery{LocalDate: "2023-03-22"})
	if err != nil {
		t.Fatalf("ListCalendarRecords(localDate 2023-03-22) error = %v", err)
	}
	if len(byLunarSolarDate) != 2 || byLunarSolarDate[0].ID != recordD.ID || byLunarSolarDate[1].ID != recordC.ID {
		t.Errorf("byDate 2023-03-22 = %+v", byLunarSolarDate)
	}

	// Inclusive creation-time range: base+2m .. base+3m yields B and C.
	from := base.Add(2 * time.Minute).Format(time.RFC3339)
	to := base.Add(3 * time.Minute).Format(time.RFC3339)
	byTime, err := store.ListCalendarRecords(ctx, CalendarRecordQuery{From: from, To: to})
	if err != nil {
		t.Fatalf("ListCalendarRecords(time range) error = %v", err)
	}
	if len(byTime) != 2 || byTime[0].ID != recordC.ID || byTime[1].ID != recordB.ID {
		t.Errorf("byTime = %+v", byTime)
	}

	combined, err := store.ListCalendarRecords(ctx, CalendarRecordQuery{ProfileID: firstProfile.ID, LocalDate: "2023-03-22"})
	if err != nil {
		t.Fatalf("ListCalendarRecords(combined) error = %v", err)
	}
	if len(combined) != 1 || combined[0].ID != recordD.ID {
		t.Errorf("combined = %+v", combined)
	}

	limited, err := store.ListCalendarRecords(ctx, CalendarRecordQuery{Limit: 2})
	if err != nil {
		t.Fatalf("ListCalendarRecords(limit) error = %v", err)
	}
	if len(limited) != 2 || limited[0].ID != recordD.ID || limited[1].ID != recordC.ID {
		t.Errorf("limited = %+v", limited)
	}
	limitedByDate, err := store.ListCalendarRecords(ctx, CalendarRecordQuery{LocalDate: "2023-03-22", Limit: 1})
	if err != nil {
		t.Fatalf("ListCalendarRecords(localDate+limit) error = %v", err)
	}
	if len(limitedByDate) != 1 || limitedByDate[0].ID != recordD.ID {
		t.Errorf("limitedByDate = %+v", limitedByDate)
	}

	none, err := store.ListCalendarRecords(ctx, CalendarRecordQuery{ProfileID: secondProfile.ID, LocalDate: "2024-02-10"})
	if err != nil {
		t.Fatalf("ListCalendarRecords(none) error = %v", err)
	}
	if none == nil || len(none) != 0 {
		t.Errorf("none = %#v, want empty non-nil slice", none)
	}
	unknownProfile, err := store.ListCalendarRecords(ctx, CalendarRecordQuery{ProfileID: "00000000-0000-4000-8000-000000000000"})
	if err != nil {
		t.Fatalf("ListCalendarRecords(unknown profile) error = %v", err)
	}
	if len(unknownProfile) != 0 {
		t.Errorf("unknown profile filter returned %d records, want 0", len(unknownProfile))
	}

	// Saving another record in the same clock tick as record D must still put
	// the newest insertion first; the old id DESC tie-break used a random UUID.
	clock = base.Add(4 * time.Minute)
	sameTick, err := store.SaveCalendarRecord(ctx, exactCalendarInput(2022, 1, 1, "10:00", "Asia/Shanghai"), "")
	if err != nil {
		t.Fatalf("SaveCalendarRecord(same tick) error = %v", err)
	}
	all, err = store.ListCalendarRecords(ctx, CalendarRecordQuery{})
	if err != nil {
		t.Fatalf("ListCalendarRecords(same tick) error = %v", err)
	}
	if len(all) != 5 || all[0].ID != sameTick.ID || all[1].ID != recordD.ID {
		t.Errorf("same-tick order = %+v, want newest-inserted first before record D", all)
	}
}

func TestCalendarRecordQueryValidation(t *testing.T) {
	store := newEncryptedTestStore(t)
	ctx := testContext(t)
	cases := []struct {
		name  string
		query CalendarRecordQuery
	}{
		{name: "bad local date", query: CalendarRecordQuery{LocalDate: "2024/02/10"}},
		{name: "bad local date day", query: CalendarRecordQuery{LocalDate: "2024-02-30"}},
		{name: "bad from", query: CalendarRecordQuery{From: "yesterday"}},
		{name: "bad to", query: CalendarRecordQuery{To: "2024-02-10"}},
		{name: "reversed range", query: CalendarRecordQuery{From: "2026-12-30T09:00:00Z", To: "2026-12-30T08:00:00Z"}},
		{name: "too long profile id", query: CalendarRecordQuery{ProfileID: strings.Repeat("x", 65)}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := store.ListCalendarRecords(ctx, tc.query); err == nil {
				t.Errorf("ListCalendarRecords(%+v) accepted invalid query", tc.query)
			}
		})
	}
}

func TestCalendarRecordEncryptionAtRest(t *testing.T) {
	useTestEncryptionKey(t)
	dir := filepath.Join(t.TempDir(), "calendar-encryption")
	path := filepath.Join(dir, "desktop.db")
	store, err := OpenStore(path)
	if err != nil {
		t.Fatalf("OpenStore() error = %v", err)
	}
	ctx := testContext(t)
	saved, err := store.SaveCalendarRecord(ctx, exactCalendarInput(2024, 2, 10, "08:30", "Asia/Shanghai"), "")
	if err != nil {
		t.Fatalf("SaveCalendarRecord() error = %v", err)
	}
	var inputCipher, resultCipher string
	if err := store.db.QueryRowContext(ctx,
		`SELECT input_encrypted, result_encrypted FROM local_calendar_records WHERE id = ?`, saved.ID,
	).Scan(&inputCipher, &resultCipher); err != nil {
		t.Fatalf("read ciphertext columns: %v", err)
	}
	if !strings.HasPrefix(inputCipher, "enc:v1:") || !strings.HasPrefix(resultCipher, "enc:v1:") {
		t.Errorf("calendar payloads are not encrypted: %q / %q", inputCipher, resultCipher)
	}
	for _, cipher := range []string{inputCipher, resultCipher} {
		for _, marker := range []string{"Asia/Shanghai", "2024-02-10", "甲辰", "丙寅"} {
			if strings.Contains(cipher, marker) {
				t.Errorf("ciphertext contains plaintext marker %q", marker)
			}
		}
	}
	// The provenance columns themselves are not personal data and are stored
	// in clear text by design (they are the version stamp).
	var algorithm string
	if err := store.db.QueryRowContext(ctx, `SELECT algorithm_version FROM local_calendar_records WHERE id = ?`, saved.ID).Scan(&algorithm); err != nil {
		t.Fatalf("read algorithm column: %v", err)
	}
	if algorithm != calendar.AlgorithmVersion {
		t.Errorf("algorithm_version = %q, want %q", algorithm, calendar.AlgorithmVersion)
	}
	if err := store.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}
	assertNoPlaintextInDirectory(t, dir, []string{"Asia/Shanghai", "2024-02-10", "甲辰", "丙寅"})

	reopened, err := OpenStore(path)
	if err != nil {
		t.Fatalf("reopen OpenStore() error = %v", err)
	}
	defer reopened.Close()
	got, err := reopened.GetCalendarRecord(ctx, saved.ID)
	if err != nil {
		t.Fatalf("GetCalendarRecord() after restart error = %v", err)
	}
	if got.Result.Instant == nil || got.Result.Instant.UTC != "2024-02-10T00:30:00Z" || got.Result.LunarDate.Day != 1 {
		t.Errorf("decrypted record after restart = %+v", got.Result)
	}
}

func TestGetCalendarRecordNotFoundAndJSONShape(t *testing.T) {
	store := newEncryptedTestStore(t)
	ctx := testContext(t)
	if _, err := store.GetCalendarRecord(ctx, ""); err == nil {
		t.Error("GetCalendarRecord(\"\") succeeded, want validation error")
	}
	if _, err := store.GetCalendarRecord(ctx, "00000000-0000-4000-8000-000000000000"); !errors.Is(err, ErrCalendarRecordNotFound) {
		t.Errorf("GetCalendarRecord(missing) error = %v, want ErrCalendarRecordNotFound", err)
	}
	saved, err := store.SaveCalendarRecord(ctx, exactCalendarInput(2024, 2, 10, "08:30", "Asia/Shanghai"), "")
	if err != nil {
		t.Fatalf("SaveCalendarRecord() error = %v", err)
	}
	payload, err := json.Marshal(saved)
	if err != nil {
		t.Fatalf("json.Marshal(CalendarRecord) error = %v", err)
	}
	text := string(payload)
	for _, forbidden := range []string{"enc:v1:", "input_encrypted", "result_encrypted"} {
		if strings.Contains(text, forbidden) {
			t.Errorf("CalendarRecord JSON leaks %q", forbidden)
		}
	}
	for _, wanted := range []string{`"immutable":true`, `"provenance"`, `"algorithmVersion"`, `"dataVersion"`, `"result"`, `"instant"`} {
		if !strings.Contains(text, wanted) {
			t.Errorf("CalendarRecord JSON is missing %s: %s", wanted, text)
		}
	}
}
