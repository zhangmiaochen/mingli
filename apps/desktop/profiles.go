package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"strings"
	"unicode/utf8"

	"mingli.local/platform/pkg/core/calendar"
)

const (
	// ProfileSchemaVersion labels the encrypted profile payload shape.
	ProfileSchemaVersion = "desktop-profile-v1"
	// BirthSchemaVersion labels the encrypted birth-version payload shape.
	BirthSchemaVersion = "desktop-birth-v1"

	MaxProfileNameRunes  = 80
	MaxProfileNotesRunes = 1000
	MaxBirthPlaceRunes   = 120
)

var (
	// ErrProfileNotFound is returned when a profile id does not exist (or was
	// already deleted). It is safe to show verbatim.
	ErrProfileNotFound = errors.New("本地档案不存在或已删除")
	// ErrBirthVersionNotFound is kept for symmetry with future read-by-id APIs.
	ErrBirthVersionNotFound = errors.New("本地出生信息版本不存在")
)

// InputError marks a user-readable validation failure. The service returns
// these messages verbatim so the UI can render them inline.
type InputError struct {
	Message string
}

func (e *InputError) Error() string { return e.Message }

func inputError(format string, args ...any) error {
	return &InputError{Message: fmt.Sprintf(format, args...)}
}

// ProfileInput carries the identification fields of a local profile. Every
// field here is personal data and is stored only inside the encrypted payload.
type ProfileInput struct {
	DisplayName  string `json:"displayName"`
	Relationship string `json:"relationship"`
	Gender       string `json:"gender"`
	Notes        string `json:"notes"`
}

// BirthInput is one immutable birth-information version. The calendar input is
// the root module's core.Input so the Go core validates time, calendar, leap
// month and DST semantics; the remaining fields describe place and confidence.
type BirthInput struct {
	Calendar          calendar.Input `json:"calendar"`
	Country           string         `json:"country"`
	Province          string         `json:"province"`
	City              string         `json:"city"`
	PlaceName         string         `json:"placeName"`
	Latitude          *float64       `json:"latitude"`
	Longitude         *float64       `json:"longitude"`
	CoordinateSource  string         `json:"coordinateSource"`
	TimezoneConfirmed bool           `json:"timezoneConfirmed"`
}

// BirthVersion is an append-only birth-information snapshot.
type BirthVersion struct {
	ID            string     `json:"id"`
	ProfileID     string     `json:"profileId"`
	Version       int        `json:"version"`
	SchemaVersion string     `json:"schemaVersion"`
	Payload       BirthInput `json:"payload"`
	CreatedAt     string     `json:"createdAt"`

	// payloadEncrypted is the raw database column; it is unexported so it can
	// never leak through JSON or Wails bindings.
	payloadEncrypted string
}

// ProfileSummary is the decrypted list item for a local profile.
type ProfileSummary struct {
	ID                string `json:"id"`
	DisplayName       string `json:"displayName"`
	Relationship      string `json:"relationship"`
	Gender            string `json:"gender"`
	Notes             string `json:"notes"`
	CurrentVersion    int    `json:"currentVersion"`
	BirthVersionCount int    `json:"birthVersionCount"`
	CreatedAt         string `json:"createdAt"`
	UpdatedAt         string `json:"updatedAt"`
}

// ProfileDetail is a profile together with every immutable birth version,
// newest first.
type ProfileDetail struct {
	ID                string         `json:"id"`
	DisplayName       string         `json:"displayName"`
	Relationship      string         `json:"relationship"`
	Gender            string         `json:"gender"`
	Notes             string         `json:"notes"`
	CurrentVersion    int            `json:"currentVersion"`
	BirthVersionCount int            `json:"birthVersionCount"`
	CreatedAt         string         `json:"createdAt"`
	UpdatedAt         string         `json:"updatedAt"`
	BirthVersions     []BirthVersion `json:"birthVersions"`
}

// profilePayload is the JSON that gets encrypted; it mirrors ProfileInput.
type profilePayload struct {
	DisplayName  string `json:"displayName"`
	Relationship string `json:"relationship"`
	Gender       string `json:"gender"`
	Notes        string `json:"notes"`
}

var (
	allowedRelationships = []string{"self", "partner", "child", "parent", "sibling", "friend", "other"}
	allowedGenders       = []string{"unspecified", "female", "male", "other"}
)

func sanitizeProfileInput(in ProfileInput) (ProfileInput, error) {
	if !utf8.ValidString(in.DisplayName) || !utf8.ValidString(in.Notes) {
		return ProfileInput{}, inputError("档案文本包含无效字符，请重新输入")
	}
	in.DisplayName = strings.TrimSpace(in.DisplayName)
	in.Relationship = strings.ToLower(strings.TrimSpace(in.Relationship))
	in.Gender = strings.ToLower(strings.TrimSpace(in.Gender))
	in.Notes = strings.TrimSpace(in.Notes)

	if in.DisplayName == "" || utf8.RuneCountInString(in.DisplayName) > MaxProfileNameRunes {
		return ProfileInput{}, inputError("档案名称长度必须在 1 到 %d 个字符之间", MaxProfileNameRunes)
	}
	if !containsString(allowedRelationships, in.Relationship) {
		return ProfileInput{}, inputError("关系类型无效，必须为 self/partner/child/parent/sibling/friend/other 之一")
	}
	if in.Gender == "" {
		in.Gender = "unspecified"
	}
	if !containsString(allowedGenders, in.Gender) {
		return ProfileInput{}, inputError("性别选项无效，必须为 unspecified/female/male/other 之一")
	}
	if utf8.RuneCountInString(in.Notes) > MaxProfileNotesRunes {
		return ProfileInput{}, inputError("备注不能超过 %d 个字符", MaxProfileNotesRunes)
	}
	return in, nil
}

// sanitizeBirthInput validates the calendar input through the shared Go core
// (so DST gaps, ambiguous local times, invalid leap months and unknown-time
// rules are enforced) and bounds the optional place fields.
func sanitizeBirthInput(in BirthInput) (BirthInput, error) {
	if !utf8.ValidString(in.Country) || !utf8.ValidString(in.Province) ||
		!utf8.ValidString(in.City) || !utf8.ValidString(in.PlaceName) || !utf8.ValidString(in.CoordinateSource) {
		return BirthInput{}, inputError("出生地点文本包含无效字符，请重新输入")
	}
	// Convert (not only Normalize) so a nonexistent DST local time or an
	// ambiguous fall-back time is rejected before anything is written.
	result, err := calendar.Convert(in.Calendar)
	if err != nil {
		return BirthInput{}, err
	}
	in.Calendar = result.Input

	in.Country = strings.TrimSpace(in.Country)
	in.Province = strings.TrimSpace(in.Province)
	in.City = strings.TrimSpace(in.City)
	in.PlaceName = strings.TrimSpace(in.PlaceName)
	in.CoordinateSource = strings.TrimSpace(in.CoordinateSource)
	for label, value := range map[string]string{
		"国家": in.Country, "省份": in.Province, "城市": in.City, "地点": in.PlaceName, "坐标来源": in.CoordinateSource,
	} {
		if utf8.RuneCountInString(value) > MaxBirthPlaceRunes {
			return BirthInput{}, inputError("%s不能超过 %d 个字符", label, MaxBirthPlaceRunes)
		}
	}
	if (in.Latitude == nil) != (in.Longitude == nil) {
		return BirthInput{}, inputError("经纬度必须同时提供或同时留空")
	}
	if in.Latitude != nil {
		lat, lon := *in.Latitude, *in.Longitude
		if math.IsNaN(lat) || math.IsInf(lat, 0) || lat < -90 || lat > 90 {
			return BirthInput{}, inputError("纬度必须在 -90 到 90 之间")
		}
		if math.IsNaN(lon) || math.IsInf(lon, 0) || lon < -180 || lon > 180 {
			return BirthInput{}, inputError("经度必须在 -180 到 180 之间")
		}
	}
	return in, nil
}

func containsString(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}

// normalizeRecordID trims and bounds an identifier supplied from the UI. UUIDs
// generated by this app are 36 characters; the 64-rune cap leaves room for
// future stable identifiers while rejecting empty or control-character input.
func normalizeRecordID(value, label string) (string, error) {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return "", inputError("%s不能为空", label)
	}
	if !utf8.ValidString(trimmed) || utf8.RuneCountInString(trimmed) > 64 {
		return "", inputError("%s格式无效", label)
	}
	for _, r := range trimmed {
		if r < 0x20 || r == 0x7f {
			return "", inputError("%s格式无效", label)
		}
	}
	return trimmed, nil
}

func (s *Store) decryptProfile(id, encrypted string) (profilePayload, error) {
	var payload profilePayload
	if err := s.open(profileAAD(id), encrypted, &payload); err != nil {
		return profilePayload{}, fmt.Errorf("读取本地档案失败：%w", err)
	}
	return payload, nil
}

func (s *Store) decryptBirthVersion(row BirthVersion) (BirthVersion, error) {
	var payload BirthInput
	if err := s.open(birthVersionAAD(row.ID), row.payloadEncrypted, &payload); err != nil {
		return BirthVersion{}, fmt.Errorf("读取本地出生信息版本失败：%w", err)
	}
	row.Payload = payload
	row.payloadEncrypted = ""
	return row, nil
}

// profileRow is the raw database shape; PayloadEncrypted is never returned to
// callers and never appears in JSON.
type profileRow struct {
	ID               string
	PayloadEncrypted string
	CurrentVersion   int
	CreatedAt        string
	UpdatedAt        string
	VersionCount     int
}

func (r profileRow) summary(payload profilePayload) ProfileSummary {
	return ProfileSummary{
		ID:                r.ID,
		DisplayName:       payload.DisplayName,
		Relationship:      payload.Relationship,
		Gender:            payload.Gender,
		Notes:             payload.Notes,
		CurrentVersion:    r.CurrentVersion,
		BirthVersionCount: r.VersionCount,
		CreatedAt:         r.CreatedAt,
		UpdatedAt:         r.UpdatedAt,
	}
}

// CreateProfile creates a profile and its first birth version atomically.
// Nothing is written unless both payloads encrypt and validate successfully.
func (s *Store) CreateProfile(ctx context.Context, input ProfileInput, birth BirthInput) (ProfileDetail, error) {
	profile, err := sanitizeProfileInput(input)
	if err != nil {
		return ProfileDetail{}, err
	}
	birth, err = sanitizeBirthInput(birth)
	if err != nil {
		return ProfileDetail{}, err
	}

	profileID, err := newRecordID()
	if err != nil {
		return ProfileDetail{}, err
	}
	birthID, err := newRecordID()
	if err != nil {
		return ProfileDetail{}, err
	}
	profileEncrypted, err := s.seal(profileAAD(profileID), profile)
	if err != nil {
		return ProfileDetail{}, err
	}
	birthEncrypted, err := s.seal(birthVersionAAD(birthID), birth)
	if err != nil {
		return ProfileDetail{}, err
	}
	now := s.timestamp()

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return ProfileDetail{}, fmt.Errorf("无法开始保存本地档案: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx,
		`INSERT INTO local_profiles(id, payload_encrypted, current_version, created_at, updated_at)
		 VALUES(?, ?, 1, ?, ?)`,
		profileID, profileEncrypted, now, now,
	); err != nil {
		return ProfileDetail{}, fmt.Errorf("保存本地档案失败: %w", err)
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO local_birth_versions(id, profile_id, version_no, payload_encrypted, created_at)
		 VALUES(?, ?, 1, ?, ?)`,
		birthID, profileID, birthEncrypted, now,
	); err != nil {
		return ProfileDetail{}, fmt.Errorf("保存出生信息版本失败: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return ProfileDetail{}, fmt.Errorf("提交本地档案失败: %w", err)
	}

	return ProfileDetail{
		ID:                profileID,
		DisplayName:       profile.DisplayName,
		Relationship:      profile.Relationship,
		Gender:            profile.Gender,
		Notes:             profile.Notes,
		CurrentVersion:    1,
		BirthVersionCount: 1,
		CreatedAt:         now,
		UpdatedAt:         now,
		BirthVersions: []BirthVersion{{
			ID:            birthID,
			ProfileID:     profileID,
			Version:       1,
			SchemaVersion: BirthSchemaVersion,
			Payload:       birth,
			CreatedAt:     now,
		}},
	}, nil
}

// ListProfiles decrypts and returns every local profile, newest activity first.
// A decryption failure aborts the whole list instead of returning partial or
// fabricated data.
func (s *Store) ListProfiles(ctx context.Context) ([]ProfileSummary, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT p.id, p.payload_encrypted, p.current_version, p.created_at, p.updated_at,
		        (SELECT COUNT(*) FROM local_birth_versions b WHERE b.profile_id = p.id)
		 FROM local_profiles p
		 ORDER BY p.updated_at DESC, p.id DESC`)
	if err != nil {
		return nil, fmt.Errorf("查询本地档案失败: %w", err)
	}
	defer rows.Close()

	profiles := make([]ProfileSummary, 0)
	for rows.Next() {
		var row profileRow
		if err := rows.Scan(&row.ID, &row.PayloadEncrypted, &row.CurrentVersion, &row.CreatedAt, &row.UpdatedAt, &row.VersionCount); err != nil {
			return nil, fmt.Errorf("读取本地档案失败: %w", err)
		}
		payload, err := s.decryptProfile(row.ID, row.PayloadEncrypted)
		if err != nil {
			return nil, err
		}
		profiles = append(profiles, row.summary(payload))
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("遍历本地档案失败: %w", err)
	}
	return profiles, nil
}

// GetProfile returns a profile and all of its immutable birth versions.
func (s *Store) GetProfile(ctx context.Context, profileID string) (ProfileDetail, error) {
	profileID, err := normalizeRecordID(profileID, "档案标识")
	if err != nil {
		return ProfileDetail{}, err
	}
	var row profileRow
	err = s.db.QueryRowContext(ctx,
		`SELECT p.id, p.payload_encrypted, p.current_version, p.created_at, p.updated_at,
		        (SELECT COUNT(*) FROM local_birth_versions b WHERE b.profile_id = p.id)
		 FROM local_profiles p WHERE p.id = ?`, profileID,
	).Scan(&row.ID, &row.PayloadEncrypted, &row.CurrentVersion, &row.CreatedAt, &row.UpdatedAt, &row.VersionCount)
	if errors.Is(err, sql.ErrNoRows) {
		return ProfileDetail{}, ErrProfileNotFound
	}
	if err != nil {
		return ProfileDetail{}, fmt.Errorf("查询本地档案失败: %w", err)
	}
	payload, err := s.decryptProfile(row.ID, row.PayloadEncrypted)
	if err != nil {
		return ProfileDetail{}, err
	}

	rows, err := s.db.QueryContext(ctx,
		`SELECT id, profile_id, version_no, payload_encrypted, created_at
		 FROM local_birth_versions WHERE profile_id = ? ORDER BY version_no DESC, id DESC`, profileID)
	if err != nil {
		return ProfileDetail{}, fmt.Errorf("查询出生信息版本失败: %w", err)
	}
	defer rows.Close()

	versions := make([]BirthVersion, 0, row.VersionCount)
	for rows.Next() {
		var version BirthVersion
		var encrypted string
		if err := rows.Scan(&version.ID, &version.ProfileID, &version.Version, &encrypted, &version.CreatedAt); err != nil {
			return ProfileDetail{}, fmt.Errorf("读取出生信息版本失败: %w", err)
		}
		version.SchemaVersion = BirthSchemaVersion
		version.payloadEncrypted = encrypted
		decrypted, err := s.decryptBirthVersion(version)
		if err != nil {
			return ProfileDetail{}, err
		}
		versions = append(versions, decrypted)
	}
	if err := rows.Err(); err != nil {
		return ProfileDetail{}, fmt.Errorf("遍历出生信息版本失败: %w", err)
	}

	return ProfileDetail{
		ID:                row.ID,
		DisplayName:       payload.DisplayName,
		Relationship:      payload.Relationship,
		Gender:            payload.Gender,
		Notes:             payload.Notes,
		CurrentVersion:    row.CurrentVersion,
		BirthVersionCount: row.VersionCount,
		CreatedAt:         row.CreatedAt,
		UpdatedAt:         row.UpdatedAt,
		BirthVersions:     versions,
	}, nil
}

// DeleteProfile hard-deletes a profile. Foreign keys cascade to every birth
// version and every calendar record attached to the profile in the same
// transaction. Verification runs and data packages are unaffected.
func (s *Store) DeleteProfile(ctx context.Context, profileID string) error {
	profileID, err := normalizeRecordID(profileID, "档案标识")
	if err != nil {
		return err
	}
	result, err := s.db.ExecContext(ctx, `DELETE FROM local_profiles WHERE id = ?`, profileID)
	if err != nil {
		return fmt.Errorf("删除本地档案失败: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("确认本地档案删除结果失败: %w", err)
	}
	if affected == 0 {
		return ErrProfileNotFound
	}
	return nil
}

// AddBirthVersion appends the next birth-information version. Existing versions
// are never updated; a database trigger rejects any UPDATE on the table.
func (s *Store) AddBirthVersion(ctx context.Context, profileID string, birth BirthInput) (BirthVersion, error) {
	profileID, err := normalizeRecordID(profileID, "档案标识")
	if err != nil {
		return BirthVersion{}, err
	}
	birth, err = sanitizeBirthInput(birth)
	if err != nil {
		return BirthVersion{}, err
	}
	birthID, err := newRecordID()
	if err != nil {
		return BirthVersion{}, err
	}
	birthEncrypted, err := s.seal(birthVersionAAD(birthID), birth)
	if err != nil {
		return BirthVersion{}, err
	}
	now := s.timestamp()

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return BirthVersion{}, fmt.Errorf("无法开始新增出生信息版本: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var exists int
	err = tx.QueryRowContext(ctx, `SELECT 1 FROM local_profiles WHERE id = ?`, profileID).Scan(&exists)
	if errors.Is(err, sql.ErrNoRows) {
		return BirthVersion{}, ErrProfileNotFound
	}
	if err != nil {
		return BirthVersion{}, fmt.Errorf("查询本地档案失败: %w", err)
	}
	var maxVersion int
	if err := tx.QueryRowContext(ctx,
		`SELECT COALESCE(MAX(version_no), 0) FROM local_birth_versions WHERE profile_id = ?`, profileID,
	).Scan(&maxVersion); err != nil {
		return BirthVersion{}, fmt.Errorf("读取当前出生信息版本失败: %w", err)
	}
	nextVersion := maxVersion + 1
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO local_birth_versions(id, profile_id, version_no, payload_encrypted, created_at)
		 VALUES(?, ?, ?, ?, ?)`,
		birthID, profileID, nextVersion, birthEncrypted, now,
	); err != nil {
		return BirthVersion{}, fmt.Errorf("保存出生信息版本失败: %w", err)
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE local_profiles SET current_version = ?, updated_at = ? WHERE id = ?`,
		nextVersion, now, profileID,
	); err != nil {
		return BirthVersion{}, fmt.Errorf("更新档案版本号失败: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return BirthVersion{}, fmt.Errorf("提交出生信息版本失败: %w", err)
	}
	return BirthVersion{
		ID:            birthID,
		ProfileID:     profileID,
		Version:       nextVersion,
		SchemaVersion: BirthSchemaVersion,
		Payload:       birth,
		CreatedAt:     now,
	}, nil
}
