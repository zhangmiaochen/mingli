package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// createV1Database builds the exact R0 schema (local_meta + local_diagnostics)
// and inserts two diagnostic rows. It is the fixture for v1 -> v2 migration.
func createV1Database(t *testing.T, path string) {
	t.Helper()
	db := rawSQLiteHandle(t, path)
	statements := []string{
		`CREATE TABLE local_meta (key TEXT PRIMARY KEY, value TEXT NOT NULL)`,
		`CREATE TABLE local_diagnostics (id TEXT PRIMARY KEY, note TEXT NOT NULL, created_at TEXT NOT NULL)`,
		`CREATE INDEX idx_local_diagnostics_created_at ON local_diagnostics(created_at DESC, id DESC)`,
		`INSERT INTO local_meta(key, value) VALUES('schema_version', '1')`,
		`INSERT INTO local_diagnostics(id, note, created_at) VALUES('r0-diag-1', 'R0 旧诊断记录一', '2026-12-29T01:02:03.000000000Z')`,
		`INSERT INTO local_diagnostics(id, note, created_at) VALUES('r0-diag-2', 'R0 旧诊断记录二', '2026-12-29T01:02:04.000000000Z')`,
		`PRAGMA user_version = 1`,
	}
	for _, statement := range statements {
		if _, err := db.Exec(statement); err != nil {
			t.Fatalf("create v1 fixture: %s: %v", statement, err)
		}
	}
}

func TestMigrationV1ToV2PreservesR0Data(t *testing.T) {
	useTestEncryptionKey(t)
	path := filepath.Join(t.TempDir(), "legacy", "desktop.db")
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	createV1Database(t, path)

	store, err := OpenStore(path)
	if err != nil {
		t.Fatalf("OpenStore() on v1 database error = %v", err)
	}
	defer store.Close()
	ctx := testContext(t)

	meta, userVersion, err := store.recordedSchemaVersion(ctx)
	if err != nil {
		t.Fatalf("recordedSchemaVersion() error = %v", err)
	}
	if meta != "2" || userVersion != 2 {
		t.Errorf("schema markers = (%q, %d), want (\"2\", 2)", meta, userVersion)
	}
	records, err := store.ListChecks(ctx, 0)
	if err != nil {
		t.Fatalf("ListChecks() error = %v", err)
	}
	if len(records) != 2 {
		t.Fatalf("ListChecks() returned %d records, want the 2 preserved R0 rows", len(records))
	}
	seen := map[string]string{}
	for _, record := range records {
		seen[record.ID] = record.Note
	}
	if seen["r0-diag-1"] != "R0 旧诊断记录一" || seen["r0-diag-2"] != "R0 旧诊断记录二" {
		t.Errorf("preserved diagnostics = %+v", seen)
	}

	// Every v2 table exists after the upgrade and the old tables are intact.
	for _, table := range []string{
		"local_meta", "local_diagnostics", "local_profiles", "local_birth_versions",
		"local_calendar_records", "local_data_packages", "local_data_package_records", "local_verification_runs",
	} {
		var name string
		if err := store.db.QueryRowContext(ctx,
			`SELECT name FROM sqlite_master WHERE type = 'table' AND name = ?`, table).Scan(&name); err != nil {
			t.Errorf("table %q missing after migration: %v", table, err)
		}
	}
	for _, trigger := range []string{
		"trg_local_birth_versions_immutable", "trg_local_calendar_records_immutable",
	} {
		var name string
		if err := store.db.QueryRowContext(ctx,
			`SELECT name FROM sqlite_master WHERE type = 'trigger' AND name = ?`, trigger).Scan(&name); err != nil {
			t.Errorf("trigger %q missing after migration: %v", trigger, err)
		}
	}

	// v2 features work after the migration and new R0-style writes continue.
	if _, err := store.RecordCheck(ctx, "迁移后新诊断"); err != nil {
		t.Fatalf("RecordCheck() after migration error = %v", err)
	}
	if _, err := store.CreateProfile(ctx, validProfileInput(), validBirthInput()); err != nil {
		t.Fatalf("CreateProfile() after migration error = %v", err)
	}
}

func TestMigrationIsIdempotentAcrossReopen(t *testing.T) {
	useTestEncryptionKey(t)
	path := filepath.Join(t.TempDir(), "idempotent-r1.db")
	first, err := OpenStore(path)
	if err != nil {
		t.Fatalf("first OpenStore() error = %v", err)
	}
	ctx := testContext(t)
	profile, err := first.CreateProfile(ctx, validProfileInput(), validBirthInput())
	if err != nil {
		t.Fatalf("CreateProfile() error = %v", err)
	}
	if err := first.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}

	second, err := OpenStore(path)
	if err != nil {
		t.Fatalf("second OpenStore() error = %v", err)
	}
	defer second.Close()
	meta, userVersion, err := second.recordedSchemaVersion(ctx)
	if err != nil {
		t.Fatalf("recordedSchemaVersion() error = %v", err)
	}
	if meta != "2" || userVersion != 2 {
		t.Errorf("schema markers = (%q, %d), want (\"2\", 2)", meta, userVersion)
	}
	got, err := second.GetProfile(ctx, profile.ID)
	if err != nil {
		t.Fatalf("GetProfile() after reopen error = %v", err)
	}
	if got.DisplayName != validProfileInput().DisplayName || len(got.BirthVersions) != 1 {
		t.Errorf("profile after reopen = %+v", got)
	}
	var metaRows int
	if err := second.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM local_meta WHERE key = 'schema_version'`).Scan(&metaRows); err != nil {
		t.Fatalf("count schema_version: %v", err)
	}
	if metaRows != 1 {
		t.Errorf("schema_version rows = %d, want 1", metaRows)
	}
}

func TestOpenStoreRefusesUnknownOrNewerRecordedSchema(t *testing.T) {
	useTestEncryptionKey(t)
	cases := []struct {
		name       string
		recorded   string
		wantSubstr []string
	}{
		{name: "newer 3", recorded: "3", wantSubstr: []string{"3", "高于"}},
		{name: "newer 999", recorded: "999", wantSubstr: []string{"999", "高于"}},
		{name: "unknown text", recorded: "banana", wantSubstr: []string{"无法识别", "banana"}},
		{name: "zero", recorded: "0", wantSubstr: []string{"无法识别", "0"}},
		{name: "negative", recorded: "-1", wantSubstr: []string{"无法识别", "-1"}},
		{name: "future build", recorded: "2.1", wantSubstr: []string{"无法识别", "2.1"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "unknown.db")
			createV1Database(t, path)
			db := rawSQLiteHandle(t, path)
			if _, err := db.Exec(`UPDATE local_meta SET value = ? WHERE key = 'schema_version'`, tc.recorded); err != nil {
				t.Fatalf("update schema_version: %v", err)
			}
			_ = db.Close()

			store, err := OpenStore(path)
			if err == nil {
				_ = store.Close()
				t.Fatalf("OpenStore() accepted recorded schema %q", tc.recorded)
			}
			for _, substr := range tc.wantSubstr {
				if !strings.Contains(err.Error(), substr) {
					t.Errorf("error %q does not contain %q", err.Error(), substr)
				}
			}

			// The refused open must not rewrite the recorded version.
			verifyDB := rawSQLiteHandle(t, path)
			var recorded string
			if err := verifyDB.QueryRow(`SELECT value FROM local_meta WHERE key = 'schema_version'`).Scan(&recorded); err != nil {
				t.Fatalf("read schema_version after refused open: %v", err)
			}
			if recorded != tc.recorded {
				t.Errorf("recorded schema_version changed to %q after refused open, want %q", recorded, tc.recorded)
			}
			var count int
			if err := verifyDB.QueryRow(`SELECT COUNT(*) FROM local_diagnostics`).Scan(&count); err != nil {
				t.Fatalf("count diagnostics after refused open: %v", err)
			}
			if count != 2 {
				t.Errorf("diagnostics count = %d after refused open, want 2", count)
			}
		})
	}
}

func TestOpenStoreRefusesNewerUserVersionWithoutMeta(t *testing.T) {
	useTestEncryptionKey(t)
	path := filepath.Join(t.TempDir(), "future-header.db")
	db := rawSQLiteHandle(t, path)
	if _, err := db.Exec(`PRAGMA user_version = 3`); err != nil {
		t.Fatalf("set user_version: %v", err)
	}
	_ = db.Close()
	store, err := OpenStore(path)
	if err == nil {
		_ = store.Close()
		t.Fatal("OpenStore() accepted user_version 3 without a recorded schema version")
	}
	if !strings.Contains(err.Error(), "3") {
		t.Errorf("error %q does not mention the future version", err.Error())
	}
}

func TestOpenStoreAcceptsRecordedV2(t *testing.T) {
	useTestEncryptionKey(t)
	path := filepath.Join(t.TempDir(), "v2.db")
	seed, err := OpenStore(path)
	if err != nil {
		t.Fatalf("seed OpenStore() error = %v", err)
	}
	ctx := testContext(t)
	if _, err := seed.RecordCheck(ctx, "v2 数据保留"); err != nil {
		t.Fatalf("RecordCheck() error = %v", err)
	}
	if err := seed.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}

	// Force user_version back to 1 as well; the recorded local_meta value is
	// authoritative and must be rewritten to 2 on the next open.
	db := rawSQLiteHandle(t, path)
	if _, err := db.Exec(`PRAGMA user_version = 1`); err != nil {
		t.Fatalf("reset user_version: %v", err)
	}
	_ = db.Close()

	reopened, err := OpenStore(path)
	if err != nil {
		t.Fatalf("OpenStore() on v2 database error = %v", err)
	}
	defer reopened.Close()
	meta, userVersion, err := reopened.recordedSchemaVersion(ctx)
	if err != nil {
		t.Fatalf("recordedSchemaVersion() error = %v", err)
	}
	if meta != "2" || userVersion != 2 {
		t.Errorf("schema markers = (%q, %d), want (\"2\", 2)", meta, userVersion)
	}
	records, err := reopened.ListChecks(ctx, 0)
	if err != nil {
		t.Fatalf("ListChecks() error = %v", err)
	}
	if len(records) != 1 || records[0].Note != "v2 数据保留" {
		t.Errorf("records after reopen = %+v", records)
	}
}
