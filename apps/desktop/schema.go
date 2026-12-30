package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// schemaStatements is the complete v2 schema. Every statement is idempotent,
// which is what makes repeated startup migrations and the v1 -> v2 upgrade
// safe: existing rows are never dropped or rewritten.
//
// v1 (R0): local_meta, local_diagnostics.
// v2 (R1): encrypted local profiles / immutable birth versions / immutable
// calendar snapshots, locally validated data packages, offline verification
// runs. local_diagnostics is deliberately left untouched so R0 data survives.
var schemaStatements = []string{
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

	// Profiles: identification fields live only inside payload_encrypted. The
	// clear columns are non-sensitive ordering/version metadata.
	`CREATE TABLE IF NOT EXISTS local_profiles (
		id              TEXT PRIMARY KEY,
		payload_encrypted TEXT NOT NULL,
		current_version INTEGER NOT NULL DEFAULT 1,
		created_at      TEXT NOT NULL,
		updated_at      TEXT NOT NULL
	)`,
	`CREATE INDEX IF NOT EXISTS idx_local_profiles_updated_at
		ON local_profiles(updated_at DESC, id DESC)`,

	// Birth versions are append-only. The trigger blocks UPDATE at the SQL
	// layer, so no code path (including a future bug) can rewrite history.
	`CREATE TABLE IF NOT EXISTS local_birth_versions (
		id          TEXT PRIMARY KEY,
		profile_id  TEXT NOT NULL REFERENCES local_profiles(id) ON DELETE CASCADE,
		version_no  INTEGER NOT NULL,
		payload_encrypted TEXT NOT NULL,
		created_at  TEXT NOT NULL,
		UNIQUE(profile_id, version_no)
	)`,
	`CREATE INDEX IF NOT EXISTS idx_local_birth_versions_profile
		ON local_birth_versions(profile_id, version_no DESC)`,
	`CREATE TRIGGER IF NOT EXISTS trg_local_birth_versions_immutable
		BEFORE UPDATE ON local_birth_versions
		BEGIN
			SELECT RAISE(ABORT, 'local birth versions are append-only and cannot be updated');
		END`,

	// Calendar records are immutable snapshots: the encrypted input, the
	// encrypted result and the version provenance are all stored together.
	// profile_id is nullable so a record can be saved without a profile.
	`CREATE TABLE IF NOT EXISTS local_calendar_records (
		id                TEXT PRIMARY KEY,
		profile_id        TEXT REFERENCES local_profiles(id) ON DELETE CASCADE,
		input_encrypted   TEXT NOT NULL,
		result_encrypted  TEXT NOT NULL,
		algorithm_version TEXT NOT NULL,
		rule_version      TEXT NOT NULL,
		calendar_library  TEXT NOT NULL,
		timezone_data     TEXT NOT NULL,
		solar_term_zone   TEXT NOT NULL,
		data_version      TEXT NOT NULL,
		created_at        TEXT NOT NULL
	)`,
	`CREATE INDEX IF NOT EXISTS idx_local_calendar_records_created_at
		ON local_calendar_records(created_at DESC, id DESC)`,
	`CREATE INDEX IF NOT EXISTS idx_local_calendar_records_profile
		ON local_calendar_records(profile_id, created_at DESC, id DESC)`,
	`CREATE TRIGGER IF NOT EXISTS trg_local_calendar_records_immutable
		BEFORE UPDATE ON local_calendar_records
		BEGIN
			SELECT RAISE(ABORT, 'local calendar records are immutable and cannot be updated');
		END`,

	// Data packages: raw_content keeps the original downloaded bytes so the
	// SHA-256 can be re-verified on every cold start. is_active is unique so at
	// most one package can be served; older rows stay as an audit trail.
	`CREATE TABLE IF NOT EXISTS local_data_packages (
		id                    TEXT PRIMARY KEY,
		is_active             INTEGER NOT NULL DEFAULT 0,
		schema_version        TEXT NOT NULL,
		package_version       TEXT NOT NULL,
		package_created_at    TEXT NOT NULL,
		source_url            TEXT NOT NULL,
		downloaded_at         TEXT NOT NULL,
		expected_sha256       TEXT NOT NULL,
		original_sha256       TEXT NOT NULL,
		raw_content           BLOB NOT NULL,
		source_status         TEXT NOT NULL,
		source                TEXT NOT NULL DEFAULT '',
		license               TEXT NOT NULL DEFAULT '',
		golden_examples       TEXT NOT NULL DEFAULT '[]',
		dataset_count         INTEGER NOT NULL,
		record_count          INTEGER NOT NULL
	)`,
	`CREATE UNIQUE INDEX IF NOT EXISTS idx_local_data_packages_active
		ON local_data_packages(is_active) WHERE is_active = 1`,
	`CREATE INDEX IF NOT EXISTS idx_local_data_packages_downloaded_at
		ON local_data_packages(downloaded_at DESC, id DESC)`,
	`CREATE TABLE IF NOT EXISTS local_data_package_records (
		package_id  TEXT NOT NULL REFERENCES local_data_packages(id) ON DELETE CASCADE,
		dataset_key TEXT NOT NULL,
		record_key  TEXT NOT NULL,
		payload     TEXT NOT NULL,
		PRIMARY KEY(package_id, dataset_key, record_key)
	)`,
	`CREATE INDEX IF NOT EXISTS idx_local_data_package_records_key
		ON local_data_package_records(package_id, dataset_key, record_key)`,

	// Offline verification runs: technical evidence only, never personal data.
	`CREATE TABLE IF NOT EXISTS local_verification_runs (
		id              TEXT PRIMARY KEY,
		run_at          TEXT NOT NULL,
		passed          INTEGER NOT NULL,
		total           INTEGER NOT NULL,
		passed_count    INTEGER NOT NULL,
		failed_count    INTEGER NOT NULL,
		app_version     TEXT NOT NULL,
		schema_version  TEXT NOT NULL,
		algorithm_version TEXT NOT NULL,
		rule_version    TEXT NOT NULL,
		items_json      TEXT NOT NULL
	)`,
	`CREATE INDEX IF NOT EXISTS idx_local_verification_runs_run_at
		ON local_verification_runs(run_at DESC, id DESC)`,
}

// migrate upgrades the local SQLite schema atomically. Supported inputs:
//   - fresh database: create v2;
//   - recorded schema_version "1" (R0): create v2 tables in place and keep all
//     local_diagnostics rows;
//   - recorded schema_version "2": verify idempotently;
//   - anything else (newer, older/unknown, non-numeric): refuse to open.
func (s *Store) migrate(ctx context.Context) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("无法开始本地数据库迁移: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, schemaStatements[0]); err != nil {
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
	recorded = strings.TrimSpace(recorded)

	var userVersion int
	if err := tx.QueryRowContext(ctx, `PRAGMA user_version`).Scan(&userVersion); err != nil {
		return fmt.Errorf("无法读取本地数据库 user_version: %w", err)
	}

	switch {
	case recorded == "":
		// A fresh database (user_version 0) or a legacy database that predates
		// local_meta. A user_version newer than this build must still be refused.
		if userVersion > schemaVersionV2 {
			return fmt.Errorf("本地数据库版本 %d 高于当前程序支持的 schema 版本 %q，请升级桌面端后再打开", userVersion, SchemaVersion)
		}
	case recorded == schemaVersionV1 || recorded == SchemaVersion:
		// v1 -> v2 migration or normal v2 startup; both run the idempotent DDL
		// in this single transaction.
	default:
		if n, parseErr := strconv.Atoi(recorded); parseErr == nil && n > schemaVersionV2 {
			return fmt.Errorf("本地数据库 schema 版本 %q 高于当前程序支持的版本 %q，请升级桌面端后再打开", recorded, SchemaVersion)
		}
		return fmt.Errorf("无法识别的本地数据库 schema 版本 %q（当前程序支持 %q）", recorded, SchemaVersion)
	}

	for _, stmt := range schemaStatements {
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
	if _, err := tx.ExecContext(ctx, fmt.Sprintf(`PRAGMA user_version = %d`, schemaVersionV2)); err != nil {
		return fmt.Errorf("无法写入本地数据库 user_version: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("无法提交本地数据库迁移: %w", err)
	}
	return nil
}

// verifyRecordedSchema is used by tests and diagnostics to assert the stored
// version markers agree with the schema created by this build.
func (s *Store) recordedSchemaVersion(ctx context.Context) (meta string, userVersion int, err error) {
	if err := s.db.QueryRowContext(ctx, `SELECT value FROM local_meta WHERE key = 'schema_version'`).Scan(&meta); err != nil {
		return "", 0, err
	}
	if err := s.db.QueryRowContext(ctx, `PRAGMA user_version`).Scan(&userVersion); err != nil {
		return "", 0, err
	}
	return meta, userVersion, nil
}
