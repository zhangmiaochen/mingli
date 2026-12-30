package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"
)

const uuidV4Pattern = `^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`

func testContext(t *testing.T) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	t.Cleanup(cancel)
	return ctx
}

func newTestStore(t *testing.T) *Store {
	t.Helper()
	path := filepath.Join(t.TempDir(), "nested", "config", "desktop.db")
	store, err := OpenStore(path)
	if err != nil {
		t.Fatalf("OpenStore(%q) failed: %v", path, err)
	}
	t.Cleanup(func() { _ = store.Close() })
	return store
}

func TestNormalizeNote(t *testing.T) {
	tests := []struct {
		name    string
		in      string
		want    string
		wantErr error
	}{
		{name: "trims ascii whitespace", in: "  hello  ", want: "hello"},
		{name: "trims ideographic space and tabs", in: "\u3000\t本地诊断\n", want: "本地诊断"},
		{name: "empty", in: "", wantErr: ErrNoteEmpty},
		{name: "whitespace only", in: " \t\n\u3000 ", wantErr: ErrNoteEmpty},
		{name: "exactly 80 ascii runes", in: strings.Repeat("a", 80), want: strings.Repeat("a", 80)},
		{name: "exactly 80 chinese runes", in: strings.Repeat("命", 80), want: strings.Repeat("命", 80)},
		{name: "81 ascii runes", in: strings.Repeat("a", 81), wantErr: ErrNoteTooLong},
		{name: "81 chinese runes", in: strings.Repeat("命", 81), wantErr: ErrNoteTooLong},
		{name: "padded 80 runes still allowed", in: "  " + strings.Repeat("命", 80) + "  ", want: strings.Repeat("命", 80)},
		{name: "invalid utf8", in: string([]byte{0xff, 0xfe}), wantErr: ErrNoteEmpty},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NormalizeNote(tt.in)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("NormalizeNote() error = %v, want %v", err, tt.wantErr)
			}
			if err == nil && got != tt.want {
				t.Fatalf("NormalizeNote() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestNormalizeListLimit(t *testing.T) {
	cases := map[int]int{-5: 50, 0: 50, 1: 1, 17: 17, 50: 50, 51: 50, 1000: 50}
	for in, want := range cases {
		if got := NormalizeListLimit(in); got != want {
			t.Errorf("NormalizeListLimit(%d) = %d, want %d", in, got, want)
		}
	}
}

func TestDefaultDatabasePath(t *testing.T) {
	t.Run("env override", func(t *testing.T) {
		override := filepath.Join(t.TempDir(), "custom", "checks.db")
		t.Setenv("MINGLI_DESKTOP_DB", "  "+override+"  ")
		got, err := DefaultDatabasePath()
		if err != nil {
			t.Fatalf("DefaultDatabasePath() error = %v", err)
		}
		want, _ := filepath.Abs(override)
		if got != want {
			t.Fatalf("DefaultDatabasePath() = %q, want %q", got, want)
		}
	})
	t.Run("falls back to user config dir", func(t *testing.T) {
		t.Setenv("MINGLI_DESKTOP_DB", "   ")
		configDir, err := os.UserConfigDir()
		if err != nil {
			t.Skipf("os.UserConfigDir unavailable: %v", err)
		}
		got, err := DefaultDatabasePath()
		if err != nil {
			t.Fatalf("DefaultDatabasePath() error = %v", err)
		}
		want := filepath.Join(configDir, "mingli-platform", "desktop.db")
		if got != want {
			t.Fatalf("DefaultDatabasePath() = %q, want %q", got, want)
		}
	})
}

func TestOpenStoreCreatesDirectoryAndSchema(t *testing.T) {
	// Include spaces and non-ASCII characters so the file: URI path handling
	// is exercised the same way a real user profile path would be.
	dir := filepath.Join(t.TempDir(), "命理 平台", "nested")
	path := filepath.Join(dir, "desktop.db")
	store, err := OpenStore(path)
	if err != nil {
		t.Fatalf("OpenStore() error = %v", err)
	}
	defer store.Close()

	absPath, _ := filepath.Abs(path)
	if store.Path() != absPath {
		t.Fatalf("Path() = %q, want %q", store.Path(), absPath)
	}
	if _, err := os.Stat(absPath); err != nil {
		t.Fatalf("database file was not created: %v", err)
	}

	ctx := testContext(t)
	var foreignKeys, busyTimeout int
	var journalMode string
	if err := store.db.QueryRowContext(ctx, `PRAGMA foreign_keys`).Scan(&foreignKeys); err != nil {
		t.Fatalf("PRAGMA foreign_keys: %v", err)
	}
	if err := store.db.QueryRowContext(ctx, `PRAGMA busy_timeout`).Scan(&busyTimeout); err != nil {
		t.Fatalf("PRAGMA busy_timeout: %v", err)
	}
	if err := store.db.QueryRowContext(ctx, `PRAGMA journal_mode`).Scan(&journalMode); err != nil {
		t.Fatalf("PRAGMA journal_mode: %v", err)
	}
	if foreignKeys != 1 {
		t.Errorf("foreign_keys = %d, want 1", foreignKeys)
	}
	if busyTimeout != defaultBusyTimeoutMS {
		t.Errorf("busy_timeout = %d, want %d", busyTimeout, defaultBusyTimeoutMS)
	}
	if !strings.EqualFold(journalMode, "wal") {
		t.Errorf("journal_mode = %q, want wal", journalMode)
	}

	var schemaValue string
	if err := store.db.QueryRowContext(ctx, `SELECT value FROM local_meta WHERE key = 'schema_version'`).Scan(&schemaValue); err != nil {
		t.Fatalf("schema_version missing: %v", err)
	}
	if schemaValue != SchemaVersion {
		t.Errorf("schema_version = %q, want %q", schemaValue, SchemaVersion)
	}
	var userVersion int
	if err := store.db.QueryRowContext(ctx, `PRAGMA user_version`).Scan(&userVersion); err != nil {
		t.Fatalf("PRAGMA user_version: %v", err)
	}
	if userVersion != 2 {
		t.Errorf("user_version = %d, want 2", userVersion)
	}

	for _, table := range []string{"local_diagnostics", "local_meta"} {
		var name string
		err := store.db.QueryRowContext(ctx,
			`SELECT name FROM sqlite_master WHERE type = 'table' AND name = ?`, table).Scan(&name)
		if err != nil {
			t.Errorf("table %q missing: %v", table, err)
		}
	}
}

func TestOpenStoreRejectsEmptyPath(t *testing.T) {
	if _, err := OpenStore("   "); err == nil {
		t.Fatal("OpenStore(\"\") succeeded, want error")
	}
}

func TestRecordCheckTrimsAndStores(t *testing.T) {
	store := newTestStore(t)
	ctx := testContext(t)

	record, err := store.RecordCheck(ctx, "  本地 SQLite 诊断  ")
	if err != nil {
		t.Fatalf("RecordCheck() error = %v", err)
	}
	if record.Note != "本地 SQLite 诊断" {
		t.Errorf("stored note = %q, want trimmed note", record.Note)
	}
	if !regexp.MustCompile(uuidV4Pattern).MatchString(record.ID) {
		t.Errorf("id %q is not a v4 UUID", record.ID)
	}
	parsed, err := time.Parse(time.RFC3339Nano, record.CreatedAt)
	if err != nil {
		t.Fatalf("createdAt %q is not RFC3339: %v", record.CreatedAt, err)
	}
	if parsed.Location() != time.UTC {
		t.Errorf("createdAt is not UTC: %v", parsed.Location())
	}

	records, err := store.ListChecks(ctx, 0)
	if err != nil {
		t.Fatalf("ListChecks() error = %v", err)
	}
	if len(records) != 1 {
		t.Fatalf("ListChecks() returned %d records, want 1", len(records))
	}
	if records[0] != record {
		t.Errorf("ListChecks()[0] = %+v, want %+v", records[0], record)
	}
	count, err := store.CountChecks(ctx)
	if err != nil {
		t.Fatalf("CountChecks() error = %v", err)
	}
	if count != 1 {
		t.Errorf("CountChecks() = %d, want 1", count)
	}
}

func TestRecordCheckValidation(t *testing.T) {
	store := newTestStore(t)
	ctx := testContext(t)

	if _, err := store.RecordCheck(ctx, " \t\u3000 "); !errors.Is(err, ErrNoteEmpty) {
		t.Errorf("empty note error = %v, want ErrNoteEmpty", err)
	}
	if _, err := store.RecordCheck(ctx, strings.Repeat("命", 81)); !errors.Is(err, ErrNoteTooLong) {
		t.Errorf("long note error = %v, want ErrNoteTooLong", err)
	}
	// 80 runes is the inclusive upper bound and must be accepted.
	if _, err := store.RecordCheck(ctx, strings.Repeat("命", 80)); err != nil {
		t.Errorf("80-rune note rejected: %v", err)
	}
	count, err := store.CountChecks(ctx)
	if err != nil {
		t.Fatalf("CountChecks() error = %v", err)
	}
	if count != 1 {
		t.Errorf("invalid notes were persisted: count = %d, want 1", count)
	}
}

func TestListChecksOrderingAndLimits(t *testing.T) {
	store := newTestStore(t)
	ctx := testContext(t)

	base := time.Date(2026, 12, 30, 5, 30, 0, 0, time.UTC)
	clock := base
	store.now = func() time.Time { return clock }
	// Fixed-width UTC timestamps must order chronologically even when
	// fractional digits differ in length.
	offsets := []time.Duration{0, 100 * time.Millisecond, 90 * time.Millisecond, 2 * time.Second}
	for i, off := range offsets {
		clock = base.Add(off)
		if _, err := store.RecordCheck(ctx, fmt.Sprintf("note-%d", i)); err != nil {
			t.Fatalf("RecordCheck(%d) error = %v", i, err)
		}
	}

	records, err := store.ListChecks(ctx, 50)
	if err != nil {
		t.Fatalf("ListChecks() error = %v", err)
	}
	wantOrder := []string{"note-3", "note-1", "note-2", "note-0"}
	if len(records) != len(wantOrder) {
		t.Fatalf("ListChecks() returned %d records, want %d", len(records), len(wantOrder))
	}
	for i, want := range wantOrder {
		if records[i].Note != want {
			t.Errorf("records[%d].Note = %q, want %q", i, records[i].Note, want)
		}
	}

	limited, err := store.ListChecks(ctx, 2)
	if err != nil {
		t.Fatalf("ListChecks(2) error = %v", err)
	}
	if len(limited) != 2 || limited[0].Note != "note-3" || limited[1].Note != "note-1" {
		t.Errorf("ListChecks(2) = %+v, want newest two", limited)
	}

	for i := 0; i < 55; i++ {
		clock = base.Add(time.Duration(10+i) * time.Second)
		if _, err := store.RecordCheck(ctx, fmt.Sprintf("bulk-%d", i)); err != nil {
			t.Fatalf("bulk RecordCheck(%d) error = %v", i, err)
		}
	}
	for _, limit := range []int{0, -1, 100, 50} {
		got, err := store.ListChecks(ctx, limit)
		if err != nil {
			t.Fatalf("ListChecks(%d) error = %v", limit, err)
		}
		if len(got) != MaxListLimit {
			t.Errorf("ListChecks(%d) returned %d records, want cap %d", limit, len(got), MaxListLimit)
		}
		if got[0].Note != "bulk-54" {
			t.Errorf("ListChecks(%d) newest note = %q, want bulk-54", limit, got[0].Note)
		}
	}
}

func TestListChecksEmptyReturnsEmptySlice(t *testing.T) {
	store := newTestStore(t)
	records, err := store.ListChecks(testContext(t), 0)
	if err != nil {
		t.Fatalf("ListChecks() error = %v", err)
	}
	if records == nil {
		t.Fatal("ListChecks() returned nil, want empty non-nil slice")
	}
	if len(records) != 0 {
		t.Fatalf("ListChecks() returned %d records, want 0", len(records))
	}
}

func TestOpenStoreIsIdempotent(t *testing.T) {
	path := filepath.Join(t.TempDir(), "idempotent", "desktop.db")
	ctx := testContext(t)

	first, err := OpenStore(path)
	if err != nil {
		t.Fatalf("first OpenStore() error = %v", err)
	}
	if _, err := first.RecordCheck(ctx, "persist me"); err != nil {
		t.Fatalf("RecordCheck() error = %v", err)
	}
	if err := first.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}

	second, err := OpenStore(path)
	if err != nil {
		t.Fatalf("second OpenStore() error = %v", err)
	}
	defer second.Close()
	records, err := second.ListChecks(ctx, 0)
	if err != nil {
		t.Fatalf("ListChecks() after reopen error = %v", err)
	}
	if len(records) != 1 || records[0].Note != "persist me" {
		t.Fatalf("records after reopen = %+v, want the persisted record", records)
	}
	var metaCount int
	if err := second.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM local_meta WHERE key = 'schema_version'`).Scan(&metaCount); err != nil {
		t.Fatalf("count schema_version: %v", err)
	}
	if metaCount != 1 {
		t.Errorf("schema_version rows = %d, want 1", metaCount)
	}
}

func TestOpenStoreRefusesNewerSchemaVersion(t *testing.T) {
	path := filepath.Join(t.TempDir(), "future.db")
	store, err := OpenStore(path)
	if err != nil {
		t.Fatalf("OpenStore() error = %v", err)
	}
	ctx := testContext(t)
	if _, err := store.db.ExecContext(ctx, `UPDATE local_meta SET value = '999' WHERE key = 'schema_version'`); err != nil {
		t.Fatalf("update schema_version: %v", err)
	}
	if err := store.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}

	future, err := OpenStore(path)
	if err == nil {
		_ = future.Close()
		t.Fatal("OpenStore() accepted a newer schema version")
	}
	if !strings.Contains(err.Error(), "999") {
		t.Errorf("error %q does not mention the recorded schema version", err)
	}
}

func TestRecordCheckConcurrentWrites(t *testing.T) {
	store := newTestStore(t)
	ctx := testContext(t)

	const writers = 20
	const perWriter = 3
	var wg sync.WaitGroup
	errCh := make(chan error, writers*perWriter)
	for w := 0; w < writers; w++ {
		wg.Add(1)
		go func(w int) {
			defer wg.Done()
			for i := 0; i < perWriter; i++ {
				if _, err := store.RecordCheck(ctx, fmt.Sprintf("并发-%d-%d", w, i)); err != nil {
					errCh <- err
				}
			}
		}(w)
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Errorf("concurrent RecordCheck failed: %v", err)
	}
	count, err := store.CountChecks(ctx)
	if err != nil {
		t.Fatalf("CountChecks() error = %v", err)
	}
	if want := writers * perWriter; count != want {
		t.Errorf("CountChecks() = %d, want %d", count, want)
	}
	records, err := store.ListChecks(ctx, 50)
	if err != nil {
		t.Fatalf("ListChecks() error = %v", err)
	}
	if len(records) != 50 {
		t.Errorf("ListChecks(50) returned %d records, want 50", len(records))
	}
	seen := make(map[string]struct{}, len(records))
	for _, rec := range records {
		if _, dup := seen[rec.ID]; dup {
			t.Errorf("duplicate id %q returned", rec.ID)
		}
		seen[rec.ID] = struct{}{}
	}
}

func TestNewRecordIDIsUniqueV4(t *testing.T) {
	pattern := regexp.MustCompile(uuidV4Pattern)
	seen := make(map[string]struct{}, 256)
	for i := 0; i < 256; i++ {
		id, err := newRecordID()
		if err != nil {
			t.Fatalf("newRecordID() error = %v", err)
		}
		if !pattern.MatchString(id) {
			t.Fatalf("newRecordID() = %q, not a v4 UUID", id)
		}
		if _, dup := seen[id]; dup {
			t.Fatalf("newRecordID() returned duplicate %q", id)
		}
		seen[id] = struct{}{}
	}
}

func TestStoreDoubleCloseIsSafe(t *testing.T) {
	store := newTestStore(t)
	if err := store.Close(); err != nil {
		t.Fatalf("first Close() error = %v", err)
	}
	if err := store.Close(); err != nil {
		t.Fatalf("second Close() error = %v", err)
	}
	// After closing, operations fail rather than silently succeeding.
	if _, err := store.CountChecks(testContext(t)); err == nil {
		t.Fatal("CountChecks() on closed store succeeded, want error")
	}
}
