package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"mingli.local/platform/pkg/core/samplecalc"
)

func newTestService(t *testing.T) (*PlatformService, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "profile", "desktop.db")
	t.Setenv("MINGLI_DESKTOP_DB", path)
	service := NewPlatformService()
	t.Cleanup(service.shutdown)
	absPath, err := filepath.Abs(path)
	if err != nil {
		t.Fatalf("filepath.Abs(%q): %v", path, err)
	}
	return service, absPath
}

func TestServiceStatusUsesSharedCoreVersions(t *testing.T) {
	service, dbPath := newTestService(t)

	status, err := service.Status()
	if err != nil {
		t.Fatalf("Status() error = %v", err)
	}
	if status.AppVersion != AppVersion {
		t.Errorf("AppVersion = %q, want %q", status.AppVersion, AppVersion)
	}
	if status.AppVersion != "0.2.0" {
		t.Errorf("AppVersion = %q, want %q", status.AppVersion, "0.2.0")
	}
	if status.SchemaVersion != SchemaVersion {
		t.Errorf("SchemaVersion = %q, want %q", status.SchemaVersion, SchemaVersion)
	}
	if status.SchemaVersion != "2" {
		t.Errorf("SchemaVersion = %q, want %q", status.SchemaVersion, "2")
	}
	// These two MUST come from the root Go core package, not local copies.
	if status.AlgorithmVersion != samplecalc.AlgorithmVersion {
		t.Errorf("AlgorithmVersion = %q, want samplecalc.AlgorithmVersion %q", status.AlgorithmVersion, samplecalc.AlgorithmVersion)
	}
	if status.RuleVersion != samplecalc.RuleVersion {
		t.Errorf("RuleVersion = %q, want samplecalc.RuleVersion %q", status.RuleVersion, samplecalc.RuleVersion)
	}
	if status.LocalDatabasePath != dbPath {
		t.Errorf("LocalDatabasePath = %q, want %q", status.LocalDatabasePath, dbPath)
	}
	if status.DiagnosticCount != 0 {
		t.Errorf("DiagnosticCount = %d, want 0", status.DiagnosticCount)
	}
	if !status.OfflineMode {
		t.Error("OfflineMode = false, want true")
	}
	localTime, err := time.Parse(time.RFC3339, status.LocalTime)
	if err != nil {
		t.Fatalf("LocalTime %q is not RFC3339: %v", status.LocalTime, err)
	}
	if delta := time.Since(localTime); delta < -5*time.Second || delta > 5*time.Second {
		t.Errorf("LocalTime %q is not close to now (delta %v)", status.LocalTime, delta)
	}
	if _, err := os.Stat(dbPath); err != nil {
		t.Errorf("Status() did not create the database file: %v", err)
	}
}

func TestServiceRecordAndListFlow(t *testing.T) {
	service, _ := newTestService(t)

	if _, err := service.RecordCheck("   "); !errors.Is(err, ErrNoteEmpty) {
		t.Errorf("empty note error = %v, want ErrNoteEmpty", err)
	}
	if _, err := service.RecordCheck(strings.Repeat("星", 81)); !errors.Is(err, ErrNoteTooLong) {
		t.Errorf("too-long note error = %v, want ErrNoteTooLong", err)
	}

	first, err := service.RecordCheck("  R0 本地 SQLite 冒烟  ")
	if err != nil {
		t.Fatalf("RecordCheck() error = %v", err)
	}
	if first.Note != "R0 本地 SQLite 冒烟" {
		t.Errorf("Note = %q, want trimmed value", first.Note)
	}
	second, err := service.RecordCheck("第二次写入")
	if err != nil {
		t.Fatalf("second RecordCheck() error = %v", err)
	}

	records, err := service.ListChecks(0)
	if err != nil {
		t.Fatalf("ListChecks() error = %v", err)
	}
	if len(records) != 2 {
		t.Fatalf("ListChecks() returned %d records, want 2", len(records))
	}
	// Newest first. Both may share a nanosecond only in theory; with real
	// clocks the second write is strictly later.
	if records[0].ID != second.ID || records[1].ID != first.ID {
		t.Errorf("ListChecks() order = [%s, %s], want newest first", records[0].Note, records[1].Note)
	}

	status, err := service.Status()
	if err != nil {
		t.Fatalf("Status() error = %v", err)
	}
	if status.DiagnosticCount != 2 {
		t.Errorf("DiagnosticCount = %d, want 2", status.DiagnosticCount)
	}

	// A negative or oversized limit is normalized by the store layer.
	records, err = service.ListChecks(100)
	if err != nil {
		t.Fatalf("ListChecks(100) error = %v", err)
	}
	if len(records) != 2 {
		t.Errorf("ListChecks(100) returned %d records, want 2", len(records))
	}
}

func TestServiceDegradesThenRecovers(t *testing.T) {
	blocker := filepath.Join(t.TempDir(), "not-a-directory")
	if err := os.WriteFile(blocker, []byte("block"), 0o600); err != nil {
		t.Fatalf("write blocker file: %v", err)
	}
	// The parent of the DB path is a regular file, so opening must fail.
	t.Setenv("MINGLI_DESKTOP_DB", filepath.Join(blocker, "desktop.db"))
	service := NewPlatformService()
	t.Cleanup(service.shutdown)

	if err := service.prepare(); err == nil {
		t.Fatal("prepare() succeeded with an unusable database path, want error")
	}
	if _, err := service.Status(); err == nil {
		t.Fatal("Status() succeeded with an unusable database path, want error")
	}
	if _, err := service.ListChecks(0); err == nil {
		t.Fatal("ListChecks() succeeded with an unusable database path, want error")
	}
	if _, err := service.RecordCheck("不会写入"); err == nil {
		t.Fatal("RecordCheck() succeeded with an unusable database path, want error")
	}

	// Point the service at a usable location without recreating it: the lazy
	// initializer retries, so the UI can recover with a "重试" action.
	recoveredPath := filepath.Join(t.TempDir(), "recovered", "desktop.db")
	t.Setenv("MINGLI_DESKTOP_DB", recoveredPath)
	status, err := service.Status()
	if err != nil {
		t.Fatalf("Status() did not recover after fixing the path: %v", err)
	}
	if status.DiagnosticCount != 0 {
		t.Errorf("DiagnosticCount = %d, want 0 on the fresh recovered database", status.DiagnosticCount)
	}
}

func TestServiceReopensAfterShutdown(t *testing.T) {
	service, dbPath := newTestService(t)
	if _, err := service.RecordCheck("保持持久化"); err != nil {
		t.Fatalf("RecordCheck() error = %v", err)
	}
	service.shutdown()

	status, err := service.Status()
	if err != nil {
		t.Fatalf("Status() after shutdown error = %v", err)
	}
	if status.LocalDatabasePath != dbPath {
		t.Errorf("LocalDatabasePath = %q, want %q", status.LocalDatabasePath, dbPath)
	}
	if status.DiagnosticCount != 1 {
		t.Errorf("DiagnosticCount = %d, want 1 after reopening", status.DiagnosticCount)
	}
}

func TestStatusJSONFieldNames(t *testing.T) {
	// The Vue UI and generated bindings rely on these exact JSON keys. A struct
	// tag typo would silently break the dashboard, so lock them down.
	service, _ := newTestService(t)
	status, err := service.Status()
	if err != nil {
		t.Fatalf("Status() error = %v", err)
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
		"appVersion", "schemaVersion", "algorithmVersion", "ruleVersion",
		"localDatabasePath", "diagnosticCount", "offlineMode", "localTime",
	} {
		if _, ok := decoded[key]; !ok {
			t.Errorf("Status JSON is missing key %q: %s", key, payload)
		}
	}

	record, err := service.RecordCheck("JSON 字段检查")
	if err != nil {
		t.Fatalf("RecordCheck() error = %v", err)
	}
	recordPayload, err := json.Marshal(record)
	if err != nil {
		t.Fatalf("json.Marshal(CheckRecord) error = %v", err)
	}
	var recordDecoded map[string]any
	if err := json.Unmarshal(recordPayload, &recordDecoded); err != nil {
		t.Fatalf("json.Unmarshal(CheckRecord) error = %v", err)
	}
	for _, key := range []string{"id", "note", "createdAt"} {
		if _, ok := recordDecoded[key]; !ok {
			t.Errorf("CheckRecord JSON is missing key %q: %s", key, recordPayload)
		}
	}
}
