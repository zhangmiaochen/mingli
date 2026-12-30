package main

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	_ "modernc.org/sqlite"
)

const (
	// AppVersion is the R0 desktop application version. Keep it in sync with
	// build/config.yml (info.version) and frontend/package.json.
	AppVersion = "0.1.0"
	// SchemaVersion identifies the local SQLite schema described by
	// migrationStatements. Bump it whenever the schema changes.
	SchemaVersion = "1"
	// MaxNoteRunes bounds a diagnostic note. Runes (not bytes) are counted so a
	// Chinese note gets the same 80-character allowance as an ASCII one.
	MaxNoteRunes = 80
	// DefaultListLimit and MaxListLimit bound ListChecks.
	DefaultListLimit = 50
	MaxListLimit     = 50

	// createdAtLayout is RFC3339 with a fixed nanosecond width in UTC. The
	// fixed width keeps SQLite's lexicographic ordering identical to
	// chronological ordering, unlike time.RFC3339Nano which trims zeros.
	createdAtLayout = "2006-01-02T15:04:05.000000000Z07:00"

	defaultBusyTimeoutMS = 5000
)

var (
	// ErrNoteEmpty / ErrNoteTooLong are validation failures that are safe to
	// show to the user verbatim; the service returns them unwrapped.
	ErrNoteEmpty   = errors.New("诊断备注不能为空")
	ErrNoteTooLong = fmt.Errorf("诊断备注不能超过 %d 个字符", MaxNoteRunes)
)

// CheckRecord is one diagnostic entry stored in local SQLite. It is a
// technical smoke-test record, not a 命理/占星 result.
type CheckRecord struct {
	ID        string `json:"id"`
	Note      string `json:"note"`
	CreatedAt string `json:"createdAt"`
}

// Store owns the local SQLite database. All access is serialized through a
// single pooled connection: writes are tiny, and this removes in-process lock
// contention while busy_timeout + WAL still protect against other processes
// (for example a second app instance) touching the same file.
type Store struct {
	db   *sql.DB
	path string

	// now is injectable so ordering tests do not depend on wall-clock time.
	now func() time.Time

	closeOnce sync.Once
	closeErr  error
}

// DefaultDatabasePath resolves the database location. MINGLI_DESKTOP_DB wins
// when set (used by tests and local verification); otherwise the database
// lives under the per-user config directory so no privileged path is touched.
func DefaultDatabasePath() (string, error) {
	if override := strings.TrimSpace(os.Getenv("MINGLI_DESKTOP_DB")); override != "" {
		return filepath.Abs(override)
	}
	configDir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("无法定位当前用户的配置目录: %w", err)
	}
	return filepath.Join(configDir, "mingli-platform", "desktop.db"), nil
}

// sqliteDSN builds a file: URI with per-connection pragmas. Because every
// pooled connection is opened through this DSN, foreign_keys, busy_timeout
// and WAL stay in effect even if database/sql replaces the underlying conn.
func sqliteDSN(path string) string {
	// file: URIs need a rooted path ("/C:/..." on Windows) so the drive letter
	// is parsed as part of the path rather than as a URL authority.
	uriPath := filepath.ToSlash(path)
	if !strings.HasPrefix(uriPath, "/") {
		uriPath = "/" + uriPath
	}
	u := url.URL{Scheme: "file", Path: uriPath}
	q := u.Query()
	q.Add("_pragma", fmt.Sprintf("busy_timeout(%d)", defaultBusyTimeoutMS))
	q.Add("_pragma", "foreign_keys(1)")
	q.Add("_pragma", "journal_mode(WAL)")
	q.Add("_pragma", "synchronous(NORMAL)")
	q.Add("_txlock", "immediate")
	u.RawQuery = q.Encode()
	return u.String()
}

// OpenStore creates the database directory, opens SQLite and applies the
// idempotent local schema migration. Calling it repeatedly on the same path is
// safe and leaves existing rows untouched.
func OpenStore(path string) (*Store, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		return nil, errors.New("本地数据库路径为空")
	}
	absPath, err := filepath.Abs(path)
	if err != nil {
		return nil, fmt.Errorf("无法解析本地数据库路径: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(absPath), 0o700); err != nil {
		return nil, fmt.Errorf("无法创建本地数据库目录: %w", err)
	}

	db, err := sql.Open("sqlite", sqliteDSN(absPath))
	if err != nil {
		return nil, fmt.Errorf("无法打开本地数据库: %w", err)
	}
	// One connection serializes writers without relying on SQLITE_BUSY retries
	// inside this process; busy_timeout covers other processes.
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	db.SetConnMaxLifetime(0)
	db.SetConnMaxIdleTime(0)

	store := &Store{db: db, path: absPath, now: time.Now}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("无法连接本地数据库: %w", err)
	}
	if err := store.migrate(ctx); err != nil {
		_ = db.Close()
		return nil, err
	}
	return store, nil
}

// migrationStatements is the complete v1 schema. Every statement is
// idempotent, which is what makes repeated startup migrations safe.
var migrationStatements = []string{
	`CREATE TABLE IF NOT EXISTS local_meta (
		key   TEXT PRIMARY KEY,
		value TEXT NOT NULL
	)`,
	`CREATE TABLE IF NOT EXISTS local_diagnostics (
		id         TEXT PRIMARY KEY,
		note       TEXT NOT NULL,
		created_at TEXT NOT NULL
	)`,
	`CREATE INDEX IF NOT EXISTS idx_local_diagnostics_created_at
		ON local_diagnostics(created_at DESC, id DESC)`,
}

func (s *Store) migrate(ctx context.Context) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("无法开始本地数据库迁移: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	// Read the recorded schema version first so a database created by a newer
	// build is refused instead of being silently rewritten.
	if _, err := tx.ExecContext(ctx, migrationStatements[0]); err != nil {
		return fmt.Errorf("无法初始化本地元数据表: %w", err)
	}
	var recorded string
	err = tx.QueryRowContext(ctx, `SELECT value FROM local_meta WHERE key = 'schema_version'`).Scan(&recorded)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		recorded = ""
	case err != nil:
		return fmt.Errorf("无法读取本地 schema 版本: %w", err)
	}
	if recorded != "" && recorded != SchemaVersion {
		return fmt.Errorf("本地数据库 schema 版本 %q 与当前程序支持的版本 %q 不一致", recorded, SchemaVersion)
	}

	for _, stmt := range migrationStatements[1:] {
		if _, err := tx.ExecContext(ctx, stmt); err != nil {
			return fmt.Errorf("无法执行本地数据库迁移: %w", err)
		}
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO local_meta(key, value) VALUES('schema_version', ?)
		 ON CONFLICT(key) DO UPDATE SET value = excluded.value`,
		SchemaVersion,
	); err != nil {
		return fmt.Errorf("无法写入本地 schema 版本: %w", err)
	}
	// Mirror the version into SQLite's user_version header for tooling.
	if _, err := tx.ExecContext(ctx, `PRAGMA user_version = 1`); err != nil {
		return fmt.Errorf("无法写入本地数据库 user_version: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("无法提交本地数据库迁移: %w", err)
	}
	return nil
}

// Path returns the absolute database file path.
func (s *Store) Path() string { return s.path }

// Close releases the database handle. It is safe to call more than once.
func (s *Store) Close() error {
	s.closeOnce.Do(func() {
		s.closeErr = s.db.Close()
	})
	return s.closeErr
}

// NormalizeNote trims surrounding whitespace (including the ideographic space
// U+3000) and enforces the 1..80 rune bound shared by the UI and the service.
func NormalizeNote(note string) (string, error) {
	if !utf8.ValidString(note) {
		return "", ErrNoteEmpty
	}
	trimmed := strings.TrimSpace(note)
	if trimmed == "" {
		return "", ErrNoteEmpty
	}
	if utf8.RuneCountInString(trimmed) > MaxNoteRunes {
		return "", ErrNoteTooLong
	}
	return trimmed, nil
}

// NormalizeListLimit applies the default and hard upper bound of 50.
func NormalizeListLimit(limit int) int {
	if limit <= 0 {
		return DefaultListLimit
	}
	if limit > MaxListLimit {
		return MaxListLimit
	}
	return limit
}

// newRecordID returns a random RFC 4122 version-4 UUID using crypto/rand, so
// no extra dependency is needed for identifiers.
func newRecordID() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", fmt.Errorf("无法生成记录标识: %w", err)
	}
	b[6] = (b[6] & 0x0f) | 0x40 // version 4
	b[8] = (b[8] & 0x3f) | 0x80 // RFC 4122 variant
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16]), nil
}

// RecordCheck validates, trims and inserts one diagnostic note.
func (s *Store) RecordCheck(ctx context.Context, note string) (CheckRecord, error) {
	normalized, err := NormalizeNote(note)
	if err != nil {
		return CheckRecord{}, err
	}
	id, err := newRecordID()
	if err != nil {
		return CheckRecord{}, err
	}
	now := s.now
	if now == nil {
		now = time.Now
	}
	record := CheckRecord{
		ID:        id,
		Note:      normalized,
		CreatedAt: now().UTC().Format(createdAtLayout),
	}
	if _, err := s.db.ExecContext(ctx,
		`INSERT INTO local_diagnostics(id, note, created_at) VALUES(?, ?, ?)`,
		record.ID, record.Note, record.CreatedAt,
	); err != nil {
		return CheckRecord{}, fmt.Errorf("写入诊断记录失败: %w", err)
	}
	return record, nil
}

// ListChecks returns up to limit records, newest first. limit <= 0 means 50
// and values above 50 are capped.
func (s *Store) ListChecks(ctx context.Context, limit int) ([]CheckRecord, error) {
	limit = NormalizeListLimit(limit)
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, note, created_at
		 FROM local_diagnostics
		 ORDER BY created_at DESC, rowid DESC
		 LIMIT ?`,
		limit,
	)
	if err != nil {
		return nil, fmt.Errorf("查询诊断记录失败: %w", err)
	}
	defer rows.Close()

	records := make([]CheckRecord, 0, limit)
	for rows.Next() {
		var record CheckRecord
		if err := rows.Scan(&record.ID, &record.Note, &record.CreatedAt); err != nil {
			return nil, fmt.Errorf("读取诊断记录失败: %w", err)
		}
		records = append(records, record)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("遍历诊断记录失败: %w", err)
	}
	return records, nil
}

// CountChecks returns the number of stored diagnostic records.
func (s *Store) CountChecks(ctx context.Context) (int, error) {
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM local_diagnostics`).Scan(&count); err != nil {
		return 0, fmt.Errorf("统计诊断记录失败: %w", err)
	}
	return count, nil
}
