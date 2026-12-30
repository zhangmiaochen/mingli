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

	"mingli.local/platform/internal/infrastructure/cryptox"

	_ "modernc.org/sqlite"
)

const (
	// AppVersion is the R1 desktop application version. Keep it in sync with
	// build/config.yml (info.version), frontend/package.json and README.
	AppVersion = "0.2.0"
	// SchemaVersion identifies the local SQLite schema described by
	// schemaStatements. Bump it whenever the schema changes.
	SchemaVersion = "2"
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

	schemaVersionV1 = "1"
	schemaVersionV2 = 2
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

// openPackageCheck is the result of the cold-start integrity check performed
// when the store opens. DataPackageStatus always re-hashes the active package
// as well, so tampering after startup is detected too.
type openPackageCheck struct {
	Checked   bool
	PackageID string
	OK        bool
	Reason    string
}

// Store owns the local SQLite database. All access is serialized through a
// single pooled connection: writes are tiny, and this removes in-process lock
// contention while busy_timeout + WAL still protect against other processes
// (for example a second app instance) touching the same file.
type Store struct {
	db   *sql.DB
	path string

	// box is the AES-256-GCM key used for personal payloads. It is resolved
	// once when the store opens; a missing or unreadable key fails closed.
	box       *cryptox.Box
	keySource string // "environment" or "file"
	keyPath   string // empty when the key comes from the environment

	// now is injectable so ordering tests do not depend on wall-clock time.
	now func() time.Time

	openPackage openPackageCheck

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

// OpenStore creates the database directory, resolves the device encryption key,
// opens SQLite and applies the idempotent local schema migration. Calling it
// repeatedly on the same path is safe and leaves existing rows untouched.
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

	// Resolve the AES-256-GCM key before touching the database: when the key
	// is invalid or unreadable the store fails closed with a clear error
	// instead of opening a database it could not decrypt later.
	box, keySource, keyPath, err := loadDesktopKey(absPath)
	if err != nil {
		return nil, err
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

	store := &Store{
		db:        db,
		path:      absPath,
		box:       box,
		keySource: keySource,
		keyPath:   keyPath,
		now:       time.Now,
	}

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
	// Cold-start integrity check for the installed local data package. An
	// invalid package never prevents the database from opening, but Status
	// surfaces the failure and record queries refuse to serve it.
	store.openPackage = store.checkActivePackageAtOpen(ctx)
	return store, nil
}

// Path returns the absolute database file path.
func (s *Store) Path() string { return s.path }

// EncryptionKeySource reports where the device key came from ("environment"
// or "file"). The key material itself is never returned or logged.
func (s *Store) EncryptionKeySource() string { return s.keySource }

// EncryptionKeyPath returns the desktop.key path when auto-generated, or "".
func (s *Store) EncryptionKeyPath() string { return s.keyPath }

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

// timestamp returns the store clock in the fixed-width UTC layout.
func (s *Store) timestamp() string {
	now := s.now
	if now == nil {
		now = time.Now
	}
	return now().UTC().Format(createdAtLayout)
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
	record := CheckRecord{
		ID:        id,
		Note:      normalized,
		CreatedAt: s.timestamp(),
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

// countLocalProfiles and countCalendarRecords feed Status. They are separate
// from the list methods so Status stays a single cheap snapshot.
func (s *Store) countLocalProfiles(ctx context.Context) (int, error) {
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM local_profiles`).Scan(&count); err != nil {
		return 0, fmt.Errorf("统计本地档案失败: %w", err)
	}
	return count, nil
}

func (s *Store) countCalendarRecords(ctx context.Context) (int, error) {
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM local_calendar_records`).Scan(&count); err != nil {
		return 0, fmt.Errorf("统计本地历法记录失败: %w", err)
	}
	return count, nil
}

func (s *Store) countVerificationRuns(ctx context.Context) (int, error) {
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM local_verification_runs`).Scan(&count); err != nil {
		return 0, fmt.Errorf("统计离线验证记录失败: %w", err)
	}
	return count, nil
}
