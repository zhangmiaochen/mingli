package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"mingli.local/platform/pkg/core/calendar"
)

func TestServiceR1StatusAndJSONShape(t *testing.T) {
	service, dbPath := newR1TestService(t)

	initial, err := service.Status()
	if err != nil {
		t.Fatalf("Status() error = %v", err)
	}
	if initial.AppVersion != AppVersion || initial.SchemaVersion != "2" {
		t.Errorf("version fields = %q/%q", initial.AppVersion, initial.SchemaVersion)
	}
	if initial.CalendarAlgorithmVersion != calendar.AlgorithmVersion ||
		initial.CalendarRuleVersion != calendar.RuleVersion ||
		initial.CalendarLibrary != calendar.LibraryVersion ||
		initial.CalendarTimezoneData != calendar.TimezoneSource {
		t.Errorf("calendar version fields = %+v", initial)
	}
	if initial.LocalDatabasePath != dbPath {
		t.Errorf("LocalDatabasePath = %q, want %q", initial.LocalDatabasePath, dbPath)
	}
	if initial.EncryptionKeySource != keySourceEnvironment {
		t.Errorf("EncryptionKeySource = %q, want %q", initial.EncryptionKeySource, keySourceEnvironment)
	}
	if !initial.OfflineMode {
		t.Error("OfflineMode = false, want true")
	}
	if initial.ProfileCount != 0 || initial.CalendarRecordCount != 0 || initial.VerificationRunCount != 0 || initial.DiagnosticCount != 0 {
		t.Errorf("initial counts = %+v", initial)
	}
	if initial.DataPackage.Installed || initial.DataPackage.Integrity != "none" {
		t.Errorf("initial data package = %+v", initial.DataPackage)
	}

	profile, err := service.CreateProfile(validProfileInput(), validBirthInput())
	if err != nil {
		t.Fatalf("CreateProfile() error = %v", err)
	}
	if _, err := service.SaveCalendarRecord(exactCalendarInput(2024, 2, 10, "08:30", "Asia/Shanghai"), profile.ID); err != nil {
		t.Fatalf("SaveCalendarRecord() error = %v", err)
	}
	if _, err := service.RunOfflineVerification(); err != nil {
		t.Fatalf("RunOfflineVerification() error = %v", err)
	}

	status, err := service.Status()
	if err != nil {
		t.Fatalf("Status() after data error = %v", err)
	}
	if status.ProfileCount != 1 || status.CalendarRecordCount != 1 || status.VerificationRunCount != 1 {
		t.Errorf("counts = profiles %d / records %d / runs %d, want 1/1/1",
			status.ProfileCount, status.CalendarRecordCount, status.VerificationRunCount)
	}

	payload, err := json.Marshal(status)
	if err != nil {
		t.Fatalf("json.Marshal(Status) error = %v", err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(payload, &decoded); err != nil {
		t.Fatalf("json.Unmarshal(Status) error = %v", err)
	}
	for _, key := range []string{
		// R0 keys preserved.
		"appVersion", "schemaVersion", "algorithmVersion", "ruleVersion",
		"localDatabasePath", "diagnosticCount", "offlineMode", "localTime",
		// R1 additions.
		"calendarAlgorithmVersion", "calendarRuleVersion", "calendarLibrary", "calendarTimezoneData",
		"profileCount", "calendarRecordCount", "verificationRunCount", "encryptionKeySource", "dataPackage",
	} {
		if _, ok := decoded[key]; !ok {
			t.Errorf("Status JSON is missing key %q: %s", key, payload)
		}
	}
	packageMap, ok := decoded["dataPackage"].(map[string]any)
	if !ok {
		t.Fatalf("Status JSON dataPackage is not an object: %T", decoded["dataPackage"])
	}
	for _, key := range []string{
		"installed", "packageVersion", "integrity", "integrityMessage", "sourceStatus", "sourceLabel",
		"sourceUrl", "downloadedAt", "expectedSha256", "storedSha256", "recomputedSha256",
		"recordCount", "datasetCount", "datasets",
	} {
		if _, ok := packageMap[key]; !ok {
			t.Errorf("Status JSON dataPackage is missing key %q: %s", key, payload)
		}
	}
	// Key material and encrypted payloads must never appear in Status JSON.
	for _, forbidden := range []string{testEncryptionKey, "enc:v1:", "desktop.key"} {
		if strings.Contains(string(payload), forbidden) {
			t.Errorf("Status JSON leaks secret material %q", forbidden)
		}
	}
}

func TestServiceR1ProfileCalendarFlow(t *testing.T) {
	service, _ := newR1TestService(t)

	created, err := service.CreateProfile(validProfileInput(), validBirthInput())
	if err != nil {
		t.Fatalf("CreateProfile() error = %v", err)
	}
	unknownBirth := validBirthInput()
	unknownBirth.Calendar = calendar.Input{
		CalendarType: calendar.CalendarGregorian, Year: 2024, Month: 2, Day: 4,
		TimeAccuracy: calendar.AccuracyUnknown, Timezone: "Asia/Shanghai",
	}
	version, err := service.AddBirthVersion(created.ID, unknownBirth)
	if err != nil {
		t.Fatalf("AddBirthVersion() error = %v", err)
	}
	if version.Version != 2 || version.Payload.Calendar.Time != "" {
		t.Errorf("version 2 = %+v", version)
	}
	detail, err := service.GetProfile(created.ID)
	if err != nil {
		t.Fatalf("GetProfile() error = %v", err)
	}
	if detail.CurrentVersion != 2 || len(detail.BirthVersions) != 2 || detail.BirthVersions[0].Version != 2 {
		t.Errorf("detail = %+v", detail)
	}
	profiles, err := service.ListProfiles()
	if err != nil {
		t.Fatalf("ListProfiles() error = %v", err)
	}
	if len(profiles) != 1 || profiles[0].ID != created.ID {
		t.Errorf("profiles = %+v", profiles)
	}

	saved, err := service.SaveCalendarRecord(exactCalendarInput(2024, 2, 10, "08:30", "Asia/Shanghai"), created.ID)
	if err != nil {
		t.Fatalf("SaveCalendarRecord() error = %v", err)
	}
	if saved.Result.Instant == nil || saved.Result.Instant.UTC != "2024-02-10T00:30:00Z" || !saved.Immutable {
		t.Errorf("saved record = %+v", saved)
	}
	summaries, err := service.ListCalendarRecords(CalendarRecordQuery{ProfileID: created.ID, LocalDate: "2024-02-10"})
	if err != nil {
		t.Fatalf("ListCalendarRecords() error = %v", err)
	}
	if len(summaries) != 1 || summaries[0].ID != saved.ID || !summaries[0].HasInstant || summaries[0].InstantUTC != "2024-02-10T00:30:00Z" {
		t.Errorf("summaries = %+v", summaries)
	}
	full, err := service.GetCalendarRecord(saved.ID)
	if err != nil {
		t.Fatalf("GetCalendarRecord() error = %v", err)
	}
	if full.CreatedAt != saved.CreatedAt || full.Result.GanZhi.Year != "甲辰" {
		t.Errorf("full record = %+v", full)
	}

	if err := service.DeleteProfile(created.ID); err != nil {
		t.Fatalf("DeleteProfile() error = %v", err)
	}
	if _, err := service.GetProfile(created.ID); !errors.Is(err, ErrProfileNotFound) {
		t.Errorf("GetProfile() after delete error = %v", err)
	}
	remaining, err := service.ListCalendarRecords(CalendarRecordQuery{})
	if err != nil {
		t.Fatalf("ListCalendarRecords() after delete error = %v", err)
	}
	if len(remaining) != 0 {
		t.Errorf("calendar records after profile delete = %+v, want none", remaining)
	}
	status, err := service.Status()
	if err != nil {
		t.Fatalf("Status() error = %v", err)
	}
	if status.ProfileCount != 0 || status.CalendarRecordCount != 0 {
		t.Errorf("counts after delete = %d/%d, want 0/0", status.ProfileCount, status.CalendarRecordCount)
	}
}

func TestServiceFailsClosedOnInvalidEncryptionKeyAndRecovers(t *testing.T) {
	path := filepath.Join(t.TempDir(), "svc-key", "desktop.db")
	t.Setenv("MINGLI_DESKTOP_DB", path)
	t.Setenv(EncryptionKeyEnv, "not-a-valid-key")
	service := NewPlatformService()
	t.Cleanup(service.shutdown)

	if err := service.prepare(); err == nil {
		t.Fatal("prepare() succeeded with an invalid encryption key, want fail-closed error")
	}
	if _, err := service.Status(); err == nil {
		t.Fatal("Status() succeeded with an invalid encryption key")
	} else if !strings.Contains(err.Error(), "加密密钥") && !strings.Contains(err.Error(), EncryptionKeyEnv) {
		t.Errorf("Status() error = %q, want an encryption-key failure", err.Error())
	}
	if _, err := service.ListProfiles(); err == nil {
		t.Fatal("ListProfiles() succeeded with an invalid encryption key")
	}
	if _, err := service.CreateProfile(validProfileInput(), validBirthInput()); err == nil {
		t.Fatal("CreateProfile() succeeded with an invalid encryption key")
	}
	// Pure calendar conversion must still work: it does not read or write
	// personal data.
	if _, err := service.ConvertCalendar(exactCalendarInput(2024, 2, 10, "08:30", "Asia/Shanghai")); err != nil {
		t.Errorf("ConvertCalendar() failed without a usable encryption key: %v", err)
	}

	// Supplying a valid key lets the same service recover on the next call.
	t.Setenv(EncryptionKeyEnv, testEncryptionKey)
	status, err := service.Status()
	if err != nil {
		t.Fatalf("Status() after supplying a valid key error = %v", err)
	}
	if status.EncryptionKeySource != keySourceEnvironment {
		t.Errorf("EncryptionKeySource = %q", status.EncryptionKeySource)
	}
	if _, err := service.CreateProfile(validProfileInput(), validBirthInput()); err != nil {
		t.Errorf("CreateProfile() after supplying a valid key error = %v", err)
	}
}

func TestServiceR1DegradesThenRecovers(t *testing.T) {
	blocker := filepath.Join(t.TempDir(), "not-a-directory")
	if err := os.WriteFile(blocker, []byte("block"), 0o600); err != nil {
		t.Fatalf("write blocker file: %v", err)
	}
	t.Setenv("MINGLI_DESKTOP_DB", filepath.Join(blocker, "desktop.db"))
	t.Setenv(EncryptionKeyEnv, testEncryptionKey)
	service := NewPlatformService()
	t.Cleanup(service.shutdown)

	if err := service.prepare(); err == nil {
		t.Fatal("prepare() succeeded with an unusable database path")
	}
	if _, err := service.Status(); err == nil {
		t.Error("Status() succeeded with an unusable database path")
	}
	if _, err := service.ListProfiles(); err == nil {
		t.Error("ListProfiles() succeeded with an unusable database path")
	}
	if _, err := service.CreateProfile(validProfileInput(), validBirthInput()); err == nil {
		t.Error("CreateProfile() succeeded with an unusable database path")
	}
	if _, err := service.GetDataPackageStatus(); err == nil {
		t.Error("GetDataPackageStatus() succeeded with an unusable database path")
	}
	if _, err := service.RunOfflineVerification(); err == nil {
		t.Error("RunOfflineVerification() succeeded with an unusable database path")
	}
	if _, err := service.DownloadDataPackage("https://example.invalid/package.json", strings.Repeat("0", 64)); err == nil {
		t.Error("DownloadDataPackage() succeeded with an unusable database path")
	}
	// Pure conversion does not need SQLite and keeps working offline.
	if _, err := service.ConvertCalendar(exactCalendarInput(2024, 2, 10, "08:30", "Asia/Shanghai")); err != nil {
		t.Errorf("ConvertCalendar() error = %v", err)
	}

	recoveredPath := filepath.Join(t.TempDir(), "recovered-r1", "desktop.db")
	t.Setenv("MINGLI_DESKTOP_DB", recoveredPath)
	status, err := service.Status()
	if err != nil {
		t.Fatalf("Status() did not recover after fixing the path: %v", err)
	}
	if status.ProfileCount != 0 || status.CalendarRecordCount != 0 || status.VerificationRunCount != 0 {
		t.Errorf("recovered status counts = %+v", status)
	}
	if _, err := service.CreateProfile(validProfileInput(), validBirthInput()); err != nil {
		t.Errorf("CreateProfile() after recovery error = %v", err)
	}
}

func TestServiceColdStartShowsTamperedPackageInStatus(t *testing.T) {
	service, dbPath := newR1TestService(t)
	raw := testPackageBytes(t, "cold-start-service")
	expected := sha256Hex(raw)
	server := packageServer(t, raw)
	status, err := service.DownloadDataPackage(server.URL+"/package.json", expected)
	if err != nil {
		t.Fatalf("DownloadDataPackage() error = %v", err)
	}
	if status.Integrity != "verified" || status.PackageVersion != "cold-start-service" {
		t.Fatalf("download status = %+v", status)
	}
	service.shutdown()

	// Tamper the stored bytes while the app is closed.
	db := rawSQLiteHandle(t, dbPath)
	var stored []byte
	if err := db.QueryRow(`SELECT raw_content FROM local_data_packages WHERE is_active = 1`).Scan(&stored); err != nil {
		t.Fatalf("read raw_content: %v", err)
	}
	if _, err := db.Exec(`UPDATE local_data_packages SET raw_content = ? WHERE is_active = 1`, append(stored, 'Z')); err != nil {
		t.Fatalf("tamper raw_content: %v", err)
	}
	_ = db.Close()

	// Cold start reopens the same database with a fresh service instance.
	cold := NewPlatformService()
	t.Cleanup(cold.shutdown)
	reopened, err := cold.Status()
	if err != nil {
		t.Fatalf("Status() after cold start error = %v", err)
	}
	if !reopened.DataPackage.Installed || reopened.DataPackage.Integrity != "invalid" ||
		reopened.DataPackage.PackageVersion != "cold-start-service" ||
		!strings.Contains(reopened.DataPackage.IntegrityMessage, "SHA-256") {
		t.Errorf("cold-start Status dataPackage = %+v", reopened.DataPackage)
	}
	if _, err := cold.ListDataPackageRecords(DataPackageQuery{}); !errors.Is(err, ErrDataPackageIntegrity) {
		t.Errorf("ListDataPackageRecords() on tampered cold-start package error = %v, want ErrDataPackageIntegrity", err)
	}
	history, err := cold.ListDataPackageHistory(0)
	if err != nil {
		t.Fatalf("ListDataPackageHistory() error = %v", err)
	}
	if len(history) != 1 || history[0].Integrity != "invalid" {
		t.Errorf("cold-start history = %+v", history)
	}
}
