package main

import (
	"bytes"
	"database/sql"
	"encoding/base64"
	"os"
	"path/filepath"
	"testing"

	"mingli.local/platform/pkg/core/calendar"
)

// testEncryptionKey is base64 of 32 synthetic bytes, used only by tests.
const testEncryptionKey = "MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY="

func useTestEncryptionKey(t *testing.T) {
	t.Helper()
	t.Setenv(EncryptionKeyEnv, testEncryptionKey)
}

func float64Ptr(value float64) *float64 { return &value }

func validBirthInput() BirthInput {
	return BirthInput{
		Calendar: calendar.Input{
			CalendarType: calendar.CalendarGregorian,
			Year:         2024, Month: 2, Day: 10,
			TimeAccuracy: calendar.AccuracyExact, Time: "08:30", Timezone: "Asia/Shanghai",
		},
		Country:           "中国",
		Province:          "上海",
		City:              "上海",
		PlaceName:         "合成测试地点",
		Latitude:          float64Ptr(31.2304),
		Longitude:         float64Ptr(121.4737),
		CoordinateSource:  "合成测试坐标来源",
		TimezoneConfirmed: true,
	}
}

func validProfileInput() ProfileInput {
	return ProfileInput{
		DisplayName:  "合成档案甲",
		Relationship: "self",
		Gender:       "unspecified",
		Notes:        "这是合成测试备注，不含真实个人信息。",
	}
}

// openTestStore opens a store at path with the current environment key state.
func openTestStore(t *testing.T, path string) *Store {
	t.Helper()
	store, err := OpenStore(path)
	if err != nil {
		t.Fatalf("OpenStore(%q) error = %v", path, err)
	}
	t.Cleanup(func() { _ = store.Close() })
	return store
}

func newEncryptedTestStore(t *testing.T) *Store {
	t.Helper()
	useTestEncryptionKey(t)
	return openTestStore(t, filepath.Join(t.TempDir(), "desktop.db"))
}

// rawSQLiteHandle opens the SQLite file directly, bypassing Store, so tests can
// build legacy v1 fixtures or tamper with stored rows.
func rawSQLiteHandle(t *testing.T, path string) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", sqliteDSN(path))
	if err != nil {
		t.Fatalf("sql.Open(%q) error = %v", path, err)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = db.Close() })
	if err := db.Ping(); err != nil {
		t.Fatalf("raw sqlite ping error = %v", err)
	}
	return db
}

// assertNoPlaintextInDirectory scans the SQLite database plus its WAL/SHM and
// key files for the supplied personal-data markers. Encrypted payloads are
// base64 ciphertext, so none of these markers may appear anywhere on disk.
func assertNoPlaintextInDirectory(t *testing.T, dir string, markers []string) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("ReadDir(%q) error = %v", dir, err)
	}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			t.Fatalf("ReadFile(%q) error = %v", entry.Name(), err)
		}
		for _, marker := range markers {
			if bytes.Contains(data, []byte(marker)) {
				t.Errorf("plaintext marker %q was found in %s; personal data must be encrypted at rest", marker, entry.Name())
			}
		}
	}
}

// mustBase64Key builds a valid 32-byte key for wrong-key tests.
func mustBase64Key(t *testing.T, raw string) string {
	t.Helper()
	if len(raw) != 32 {
		t.Fatalf("test key must be 32 bytes, got %d", len(raw))
	}
	return base64.StdEncoding.EncodeToString([]byte(raw))
}
