// Package profiles owns unified person profiles, birth-information history and
// family sharing. Personal payloads are encrypted at rest and always decrypted
// only after an ownership/share check.
package profiles

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"reflect"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jmoiron/sqlx"

	"mingli.local/platform/internal/infrastructure/cryptox"
	"mingli.local/platform/internal/infrastructure/database"
	"mingli.local/platform/internal/infrastructure/ids"
	"mingli.local/platform/internal/modules/audit"
	core "mingli.local/platform/pkg/core/calendar"
)

const (
	AccessOwner = "owner"
	AccessEdit  = "edit"
	AccessView  = "view"

	// CalendarSnapshotSchema versions the encrypted calendar result snapshot
	// that is stored alongside each immutable birth-information version.
	CalendarSnapshotSchema = "birth-calendar-snapshot-v1"
)

var (
	ErrNotFound              = errors.New("profile not found")
	ErrForbidden             = errors.New("profile access denied")
	ErrEncryptionUnavailable = errors.New("profile encryption is not configured")
	ErrUserNotFound          = errors.New("share recipient not found")
	ErrCannotShareOwner      = errors.New("cannot share a profile with its owner")
)

type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string { return e.Message }

func validation(format string, args ...any) error {
	return &ValidationError{Message: fmt.Sprintf(format, args...)}
}

type Actor struct {
	UserID    string
	Email     string
	RequestID string
	IP        string
}

type ProfilePrivate struct {
	DisplayName  string `json:"displayName"`
	Relationship string `json:"relationship"`
	Gender       string `json:"gender"`
	Notes        string `json:"notes"`
}

type BirthInfoPayload struct {
	Calendar          core.Input `json:"calendar"`
	Country           string     `json:"country"`
	Province          string     `json:"province"`
	City              string     `json:"city"`
	PlaceName         string     `json:"placeName"`
	Latitude          *float64   `json:"latitude"`
	Longitude         *float64   `json:"longitude"`
	CoordinateSource  string     `json:"coordinateSource"`
	TimezoneConfirmed bool       `json:"timezoneConfirmed"`
}

type BirthInfo struct {
	ID                       string           `json:"id"`
	ProfileID                string           `json:"profileId"`
	Version                  int              `json:"version"`
	Schema                   string           `json:"schemaVersion"`
	Payload                  BirthInfoPayload `json:"payload"`
	Calendar                 *core.Result     `json:"calendar,omitempty"`
	CalendarAlgorithmVersion string           `json:"calendarAlgorithmVersion,omitempty"`
	CalendarRuleKey          string           `json:"calendarRuleKey,omitempty"`
	CalendarRuleVersion      string           `json:"calendarRuleVersion,omitempty"`
	CalendarDataVersion      string           `json:"calendarDataVersion,omitempty"`
	CreatedBy                string           `json:"createdBy"`
	CreatedAt                time.Time        `json:"createdAt"`
}

// CalendarSnapshot is the immutable calculation result sealed with a birth
// version. It captures the result, algorithm/rule/data versions and the rule
// key so reads never silently recompute an old version with newer rules.
type CalendarSnapshot struct {
	SchemaVersion string      `json:"schemaVersion"`
	RuleKey       string      `json:"ruleKey"`
	DataVersion   string      `json:"dataVersion"`
	CapturedAt    time.Time   `json:"capturedAt"`
	Result        core.Result `json:"result"`
}

type Profile struct {
	ID             string    `json:"id"`
	OwnerUserID    string    `json:"ownerUserId"`
	DisplayName    string    `json:"displayName"`
	Relationship   string    `json:"relationship"`
	Gender         string    `json:"gender"`
	Notes          string    `json:"notes"`
	CurrentVersion int       `json:"currentVersion"`
	Access         string    `json:"access"`
	CreatedAt      time.Time `json:"createdAt"`
	UpdatedAt      time.Time `json:"updatedAt"`
	CurrentBirth   BirthInfo `json:"currentBirth"`
}

// ProfileExport is the owner-scoped, decrypted export view of one profile:
// every immutable birth version (including calendar snapshots) and the shares
// the owner has granted. Profiles merely shared *with* the exporting user are
// never included.
type ProfileExport struct {
	Profile    Profile     `json:"profile"`
	BirthInfos []BirthInfo `json:"birthInfos"`
	Shares     []Share     `json:"shares"`
}

type Share struct {
	GranteeUserID string    `db:"grantee_user_id" json:"granteeUserId"`
	Email         string    `db:"email" json:"email"`
	DisplayName   string    `db:"display_name" json:"displayName"`
	Access        string    `db:"access_level" json:"access"`
	CreatedAt     time.Time `db:"created_at" json:"createdAt"`
}

type ProfilePatch struct {
	DisplayName  *string `json:"displayName"`
	Relationship *string `json:"relationship"`
	Gender       *string `json:"gender"`
	Notes        *string `json:"notes"`
}

type Service struct {
	db     *sqlx.DB
	box    *cryptox.Box
	driver string
}

func NewService(db *sqlx.DB, box *cryptox.Box, driver string) *Service {
	return &Service{db: db, box: box, driver: driver}
}

type profileRow struct {
	ID               string    `db:"id"`
	OwnerUserID      string    `db:"owner_user_id"`
	PayloadEncrypted string    `db:"payload_encrypted"`
	CurrentVersion   int       `db:"current_version"`
	CreatedAt        time.Time `db:"created_at"`
	UpdatedAt        time.Time `db:"updated_at"`
	Access           string    `db:"access_level"`
}

type birthRow struct {
	ID                        string    `db:"id"`
	ProfileID                 string    `db:"profile_id"`
	Version                   int       `db:"version"`
	SchemaVersion             string    `db:"schema_version"`
	PayloadEncrypted          string    `db:"payload_encrypted"`
	CalendarSnapshotEncrypted string    `db:"calendar_snapshot_encrypted"`
	CalendarAlgorithmVersion  string    `db:"calendar_algorithm_version"`
	CalendarRuleKey           string    `db:"calendar_rule_key"`
	CalendarRuleVersion       string    `db:"calendar_rule_version"`
	CalendarDataVersion       string    `db:"calendar_data_version"`
	CreatedBy                 string    `db:"created_by"`
	CreatedAt                 time.Time `db:"created_at"`
}

func (s *Service) requireBox() error {
	if s.box == nil {
		return ErrEncryptionUnavailable
	}
	return nil
}

func (s *Service) Create(ctx context.Context, actor Actor, displayName, relationship, gender, notes string, birth BirthInfoPayload) (Profile, error) {
	if err := s.requireBox(); err != nil {
		return Profile{}, err
	}
	private, err := sanitizeProfile(ProfilePrivate{DisplayName: displayName, Relationship: relationship, Gender: gender, Notes: notes})
	if err != nil {
		return Profile{}, err
	}
	birth, calendarResult, err := sanitizeBirth(birth)
	if err != nil {
		return Profile{}, err
	}
	now := time.Now().UTC()
	profileID, birthID := ids.New(), ids.New()
	profileEncrypted, err := s.box.SealJSON("profile:"+profileID, private)
	if err != nil {
		return Profile{}, fmt.Errorf("encrypt profile: %w", err)
	}
	birthEncrypted, err := s.box.SealJSON("birth_info:"+birthID, birth)
	if err != nil {
		return Profile{}, fmt.Errorf("encrypt birth info: %w", err)
	}
	calendarEncrypted, err := s.sealCalendarSnapshot(birthID, now, calendarResult)
	if err != nil {
		return Profile{}, err
	}
	err = database.WithTx(ctx, s.db, func(tx *sqlx.Tx) error {
		insertProfile := tx.Rebind(`INSERT INTO profiles
			(id, owner_user_id, payload_encrypted, current_version, created_at, updated_at)
			VALUES (?, ?, ?, 1, ?, ?)`)
		if _, err := tx.ExecContext(ctx, insertProfile, profileID, actor.UserID, profileEncrypted, now, now); err != nil {
			return err
		}
		insertBirth := tx.Rebind(`INSERT INTO birth_infos
			(id, profile_id, version, schema_version, payload_encrypted, calendar_snapshot_encrypted,
			 calendar_algorithm_version, calendar_rule_key, calendar_rule_version, calendar_data_version,
			 created_by, created_at)
			VALUES (?, ?, 1, 'birth-info-v1', ?, ?, ?, ?, ?, ?, ?, ?)`)
		if _, err := tx.ExecContext(ctx, insertBirth, birthID, profileID, birthEncrypted, calendarEncrypted,
			calendarResult.Provenance.AlgorithmVersion, core.RuleKey, calendarResult.Provenance.RuleVersion,
			core.DataVersion, actor.UserID, now); err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Entry{
			ActorUserID: actor.UserID, ActorEmail: actor.Email, Action: "profile.created",
			ResourceType: "profile", ResourceID: profileID, RequestID: actor.RequestID, IP: actor.IP,
			Details: map[string]any{
				"birthVersion": 1, "timeAccuracy": birth.Calendar.TimeAccuracy,
				"calendarAlgorithmVersion": calendarResult.Provenance.AlgorithmVersion,
				"calendarRuleVersion":      calendarResult.Provenance.RuleVersion,
			},
		})
	})
	if err != nil {
		return Profile{}, err
	}
	return s.Get(ctx, actor.UserID, profileID)
}

func (s *Service) List(ctx context.Context, userID string) ([]Profile, error) {
	if err := s.requireBox(); err != nil {
		return nil, err
	}
	query := s.db.Rebind(`SELECT p.id, p.owner_user_id, p.payload_encrypted, p.current_version,
			p.created_at, p.updated_at,
			CASE WHEN p.owner_user_id = ? THEN 'owner' ELSE COALESCE(ps.access_level, '') END AS access_level
		FROM profiles p
		LEFT JOIN profile_shares ps ON ps.profile_id = p.id AND ps.grantee_user_id = ?
		WHERE p.owner_user_id = ? OR ps.grantee_user_id = ?
		ORDER BY p.updated_at DESC, p.id DESC`)
	var rows []profileRow
	if err := s.db.SelectContext(ctx, &rows, query, userID, userID, userID, userID); err != nil {
		return nil, fmt.Errorf("list profiles: %w", err)
	}
	result := make([]Profile, 0, len(rows))
	for _, row := range rows {
		item, err := s.buildProfile(ctx, s.db, row)
		if err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, nil
}

// ExportOwned returns the complete exportable data for profiles owned by
// userID. Shared-in profiles are filtered out even though List can see them,
// and every nested read is re-authorized through the normal service methods.
func (s *Service) ExportOwned(ctx context.Context, userID string) ([]ProfileExport, error) {
	if err := s.requireBox(); err != nil {
		return nil, err
	}
	profiles, err := s.List(ctx, userID)
	if err != nil {
		return nil, err
	}
	exports := make([]ProfileExport, 0, len(profiles))
	for _, profile := range profiles {
		if profile.Access != AccessOwner {
			continue
		}
		births, err := s.ListBirthInfos(ctx, userID, profile.ID)
		if err != nil {
			return nil, err
		}
		shares, err := s.ListShares(ctx, userID, profile.ID)
		if err != nil {
			return nil, err
		}
		if shares == nil {
			shares = []Share{}
		}
		exports = append(exports, ProfileExport{Profile: profile, BirthInfos: births, Shares: shares})
	}
	return exports, nil
}

func (s *Service) Get(ctx context.Context, userID, profileID string) (Profile, error) {
	if err := s.requireBox(); err != nil {
		return Profile{}, err
	}
	row, _, err := s.access(ctx, s.db, userID, profileID, false)
	if err != nil {
		return Profile{}, err
	}
	return s.buildProfile(ctx, s.db, row)
}

func (s *Service) Update(ctx context.Context, actor Actor, profileID string, patch ProfilePatch) (Profile, error) {
	if err := s.requireBox(); err != nil {
		return Profile{}, err
	}
	if patch.DisplayName == nil && patch.Relationship == nil && patch.Gender == nil && patch.Notes == nil {
		return Profile{}, validation("至少需要提供一个可修改字段")
	}
	var changed []string
	err := database.WithTx(ctx, s.db, func(tx *sqlx.Tx) error {
		row, access, err := s.access(ctx, tx, actor.UserID, profileID, true)
		if err != nil {
			return err
		}
		if access == AccessView {
			return ErrForbidden
		}
		private, err := s.decryptProfile(row)
		if err != nil {
			return err
		}
		if patch.DisplayName != nil {
			private.DisplayName = *patch.DisplayName
			changed = append(changed, "displayName")
		}
		if patch.Relationship != nil {
			private.Relationship = *patch.Relationship
			changed = append(changed, "relationship")
		}
		if patch.Gender != nil {
			private.Gender = *patch.Gender
			changed = append(changed, "gender")
		}
		if patch.Notes != nil {
			private.Notes = *patch.Notes
			changed = append(changed, "notes")
		}
		private, err = sanitizeProfile(private)
		if err != nil {
			return err
		}
		encrypted, err := s.box.SealJSON("profile:"+profileID, private)
		if err != nil {
			return err
		}
		now := time.Now().UTC()
		query := tx.Rebind(`UPDATE profiles SET payload_encrypted = ?, updated_at = ? WHERE id = ?`)
		if _, err := tx.ExecContext(ctx, query, encrypted, now, profileID); err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Entry{
			ActorUserID: actor.UserID, ActorEmail: actor.Email, Action: "profile.updated",
			ResourceType: "profile", ResourceID: profileID, RequestID: actor.RequestID, IP: actor.IP,
			Details: map[string]any{"changedFields": changed},
		})
	})
	if err != nil {
		return Profile{}, err
	}
	return s.Get(ctx, actor.UserID, profileID)
}

func (s *Service) AddBirthInfo(ctx context.Context, actor Actor, profileID string, birth BirthInfoPayload) (Profile, error) {
	if err := s.requireBox(); err != nil {
		return Profile{}, err
	}
	birth, calendarResult, err := sanitizeBirth(birth)
	if err != nil {
		return Profile{}, err
	}
	err = database.WithTx(ctx, s.db, func(tx *sqlx.Tx) error {
		row, access, err := s.access(ctx, tx, actor.UserID, profileID, true)
		if err != nil {
			return err
		}
		if access == AccessView {
			return ErrForbidden
		}
		nextVersion := row.CurrentVersion + 1
		birthID := ids.New()
		encrypted, err := s.box.SealJSON("birth_info:"+birthID, birth)
		if err != nil {
			return err
		}
		now := time.Now().UTC()
		calendarEncrypted, err := s.sealCalendarSnapshot(birthID, now, calendarResult)
		if err != nil {
			return err
		}
		insert := tx.Rebind(`INSERT INTO birth_infos
			(id, profile_id, version, schema_version, payload_encrypted, calendar_snapshot_encrypted,
			 calendar_algorithm_version, calendar_rule_key, calendar_rule_version, calendar_data_version,
			 created_by, created_at)
			VALUES (?, ?, ?, 'birth-info-v1', ?, ?, ?, ?, ?, ?, ?, ?)`)
		if _, err := tx.ExecContext(ctx, insert, birthID, profileID, nextVersion, encrypted, calendarEncrypted,
			calendarResult.Provenance.AlgorithmVersion, core.RuleKey, calendarResult.Provenance.RuleVersion,
			core.DataVersion, actor.UserID, now); err != nil {
			return err
		}
		update := tx.Rebind(`UPDATE profiles SET current_version = ?, updated_at = ? WHERE id = ?`)
		if _, err := tx.ExecContext(ctx, update, nextVersion, now, profileID); err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Entry{
			ActorUserID: actor.UserID, ActorEmail: actor.Email, Action: "profile.birth_info_created",
			ResourceType: "profile", ResourceID: profileID, RequestID: actor.RequestID, IP: actor.IP,
			Details: map[string]any{
				"birthVersion": nextVersion, "timeAccuracy": birth.Calendar.TimeAccuracy,
				"calendarAlgorithmVersion": calendarResult.Provenance.AlgorithmVersion,
				"calendarRuleVersion":      calendarResult.Provenance.RuleVersion,
			},
		})
	})
	if err != nil {
		return Profile{}, err
	}
	return s.Get(ctx, actor.UserID, profileID)
}

func (s *Service) ListBirthInfos(ctx context.Context, userID, profileID string) ([]BirthInfo, error) {
	if err := s.requireBox(); err != nil {
		return nil, err
	}
	if _, _, err := s.access(ctx, s.db, userID, profileID, false); err != nil {
		return nil, err
	}
	query := s.db.Rebind(`SELECT id, profile_id, version, schema_version, payload_encrypted,
			calendar_snapshot_encrypted, calendar_algorithm_version, calendar_rule_key,
			calendar_rule_version, calendar_data_version,
			COALESCE(created_by, '') AS created_by, created_at
		FROM birth_infos WHERE profile_id = ? ORDER BY version DESC`)
	var rows []birthRow
	if err := s.db.SelectContext(ctx, &rows, query, profileID); err != nil {
		return nil, fmt.Errorf("list birth info: %w", err)
	}
	items := make([]BirthInfo, 0, len(rows))
	for _, row := range rows {
		item, err := s.decryptBirth(row)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

func (s *Service) Delete(ctx context.Context, actor Actor, profileID string) error {
	if err := s.requireBox(); err != nil {
		return err
	}
	return database.WithTx(ctx, s.db, func(tx *sqlx.Tx) error {
		row, access, err := s.access(ctx, tx, actor.UserID, profileID, true)
		if err != nil {
			return err
		}
		if access != AccessOwner {
			return ErrForbidden
		}
		_ = row
		query := tx.Rebind(`DELETE FROM profiles WHERE id = ?`)
		if _, err := tx.ExecContext(ctx, query, profileID); err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Entry{
			ActorUserID: actor.UserID, ActorEmail: actor.Email, Action: "profile.deleted",
			ResourceType: "profile", ResourceID: profileID, RequestID: actor.RequestID, IP: actor.IP,
		})
	})
}

func (s *Service) Share(ctx context.Context, actor Actor, profileID, email, access string) (Share, error) {
	if err := s.requireBox(); err != nil {
		return Share{}, err
	}
	email = strings.ToLower(strings.TrimSpace(email))
	access = strings.ToLower(strings.TrimSpace(access))
	if access != AccessView && access != AccessEdit {
		return Share{}, validation("分享权限必须为 view 或 edit")
	}
	if email == "" {
		return Share{}, validation("必须填写被分享用户的邮箱")
	}
	var recipient struct {
		ID          string `db:"id"`
		Email       string `db:"email"`
		DisplayName string `db:"display_name"`
	}
	err := database.WithTx(ctx, s.db, func(tx *sqlx.Tx) error {
		row, role, err := s.access(ctx, tx, actor.UserID, profileID, true)
		if err != nil {
			return err
		}
		if role != AccessOwner {
			return ErrForbidden
		}
		if row.OwnerUserID == "" {
			return ErrNotFound
		}
		lookup := tx.Rebind(`SELECT id, email, display_name FROM users WHERE email = ? AND status = 'active'`)
		if err := tx.GetContext(ctx, &recipient, lookup, email); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrUserNotFound
			}
			return err
		}
		if recipient.ID == row.OwnerUserID {
			return ErrCannotShareOwner
		}
		now := time.Now().UTC()
		upsert := tx.Rebind(`INSERT INTO profile_shares
			(profile_id, grantee_user_id, access_level, granted_by, created_at)
			VALUES (?, ?, ?, ?, ?)
			ON CONFLICT(profile_id, grantee_user_id) DO UPDATE SET
				access_level = excluded.access_level, granted_by = excluded.granted_by, created_at = excluded.created_at`)
		if _, err := tx.ExecContext(ctx, upsert, profileID, recipient.ID, access, actor.UserID, now); err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Entry{
			ActorUserID: actor.UserID, ActorEmail: actor.Email, Action: "profile.shared",
			ResourceType: "profile", ResourceID: profileID, RequestID: actor.RequestID, IP: actor.IP,
			Details: map[string]any{"granteeUserId": recipient.ID, "access": access},
		})
	})
	if err != nil {
		return Share{}, err
	}
	return Share{GranteeUserID: recipient.ID, Email: recipient.Email, DisplayName: recipient.DisplayName, Access: access, CreatedAt: time.Now().UTC()}, nil
}

func (s *Service) RevokeShare(ctx context.Context, actor Actor, profileID, granteeUserID string) error {
	if err := s.requireBox(); err != nil {
		return err
	}
	return database.WithTx(ctx, s.db, func(tx *sqlx.Tx) error {
		_, role, err := s.access(ctx, tx, actor.UserID, profileID, true)
		if err != nil {
			return err
		}
		if role != AccessOwner {
			return ErrForbidden
		}
		query := tx.Rebind(`DELETE FROM profile_shares WHERE profile_id = ? AND grantee_user_id = ?`)
		result, err := tx.ExecContext(ctx, query, profileID, granteeUserID)
		if err != nil {
			return err
		}
		n, _ := result.RowsAffected()
		if n == 0 {
			return ErrNotFound
		}
		return audit.Record(ctx, tx, audit.Entry{
			ActorUserID: actor.UserID, ActorEmail: actor.Email, Action: "profile.share_revoked",
			ResourceType: "profile", ResourceID: profileID, RequestID: actor.RequestID, IP: actor.IP,
			Details: map[string]any{"granteeUserId": granteeUserID},
		})
	})
}

func (s *Service) ListShares(ctx context.Context, userID, profileID string) ([]Share, error) {
	if err := s.requireBox(); err != nil {
		return nil, err
	}
	row, access, err := s.access(ctx, s.db, userID, profileID, false)
	if err != nil {
		return nil, err
	}
	if row.OwnerUserID != userID && access != AccessOwner {
		return nil, ErrForbidden
	}
	query := s.db.Rebind(`SELECT ps.grantee_user_id, u.email, u.display_name, ps.access_level, ps.created_at
		FROM profile_shares ps JOIN users u ON u.id = ps.grantee_user_id
		WHERE ps.profile_id = ? ORDER BY ps.created_at DESC`)
	var shares []Share
	if err := s.db.SelectContext(ctx, &shares, query, profileID); err != nil {
		return nil, fmt.Errorf("list profile shares: %w", err)
	}
	return shares, nil
}

func (s *Service) access(ctx context.Context, q database.Querier, userID, profileID string, forUpdate bool) (profileRow, string, error) {
	query := `SELECT p.id, p.owner_user_id, p.payload_encrypted, p.current_version, p.created_at, p.updated_at,
			CASE WHEN p.owner_user_id = ? THEN 'owner' ELSE COALESCE(ps.access_level, '') END AS access_level
		FROM profiles p
		LEFT JOIN profile_shares ps ON ps.profile_id = p.id AND ps.grantee_user_id = ?
		WHERE p.id = ?`
	if forUpdate && s.driver == "postgres" {
		query += ` FOR UPDATE OF p`
	}
	query = q.Rebind(query)
	var row profileRow
	if err := q.GetContext(ctx, &row, query, userID, userID, profileID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return profileRow{}, "", ErrNotFound
		}
		return profileRow{}, "", fmt.Errorf("resolve profile access: %w", err)
	}
	if row.Access != AccessOwner && row.Access != AccessEdit && row.Access != AccessView {
		return profileRow{}, "", ErrNotFound
	}
	return row, row.Access, nil
}

func (s *Service) buildProfile(ctx context.Context, q database.Querier, row profileRow) (Profile, error) {
	private, err := s.decryptProfile(row)
	if err != nil {
		return Profile{}, err
	}
	birthQuery := q.Rebind(`SELECT id, profile_id, version, schema_version, payload_encrypted,
			calendar_snapshot_encrypted, calendar_algorithm_version, calendar_rule_key,
			calendar_rule_version, calendar_data_version,
			COALESCE(created_by, '') AS created_by, created_at
		FROM birth_infos WHERE profile_id = ? AND version = ?`)
	var current birthRow
	if err := q.GetContext(ctx, &current, birthQuery, row.ID, row.CurrentVersion); err != nil {
		return Profile{}, fmt.Errorf("load current birth info: %w", err)
	}
	birth, err := s.decryptBirth(current)
	if err != nil {
		return Profile{}, err
	}
	return Profile{
		ID: row.ID, OwnerUserID: row.OwnerUserID, DisplayName: private.DisplayName,
		Relationship: private.Relationship, Gender: private.Gender, Notes: private.Notes,
		CurrentVersion: row.CurrentVersion, Access: row.Access, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
		CurrentBirth: birth,
	}, nil
}

func (s *Service) decryptProfile(row profileRow) (ProfilePrivate, error) {
	var private ProfilePrivate
	if err := s.box.OpenJSON("profile:"+row.ID, row.PayloadEncrypted, &private); err != nil {
		return ProfilePrivate{}, fmt.Errorf("decrypt profile: %w", err)
	}
	return private, nil
}

func (s *Service) decryptBirth(row birthRow) (BirthInfo, error) {
	var payload BirthInfoPayload
	if err := s.box.OpenJSON("birth_info:"+row.ID, row.PayloadEncrypted, &payload); err != nil {
		return BirthInfo{}, fmt.Errorf("decrypt birth info: %w", err)
	}
	item := BirthInfo{
		ID: row.ID, ProfileID: row.ProfileID, Version: row.Version, Schema: row.SchemaVersion,
		Payload:                  payload,
		CalendarAlgorithmVersion: row.CalendarAlgorithmVersion,
		CalendarRuleKey:          row.CalendarRuleKey,
		CalendarRuleVersion:      row.CalendarRuleVersion,
		CalendarDataVersion:      row.CalendarDataVersion,
		CreatedBy:                row.CreatedBy, CreatedAt: row.CreatedAt,
	}
	hasSnapshot := strings.TrimSpace(row.CalendarSnapshotEncrypted) != ""
	hasVersionColumns := row.CalendarAlgorithmVersion != "" || row.CalendarRuleKey != "" ||
		row.CalendarRuleVersion != "" || row.CalendarDataVersion != ""
	if !hasSnapshot {
		// Rows written before migration 0005 have no snapshot or version
		// columns. They remain readable; handlers may compute a legacy preview,
		// but they are never attributed to a rule version in impact analysis.
		if hasVersionColumns {
			return BirthInfo{}, fmt.Errorf("birth calendar snapshot missing for versioned birth row %s", row.ID)
		}
		return item, nil
	}
	if !hasVersionColumns {
		return BirthInfo{}, fmt.Errorf("birth calendar snapshot has no version columns for %s", row.ID)
	}
	var snapshot CalendarSnapshot
	if err := s.box.OpenJSON("birth_calendar:"+row.ID, row.CalendarSnapshotEncrypted, &snapshot); err != nil {
		return BirthInfo{}, fmt.Errorf("decrypt birth calendar snapshot: %w", err)
	}
	if snapshot.SchemaVersion != CalendarSnapshotSchema {
		return BirthInfo{}, fmt.Errorf("unsupported birth calendar snapshot schema %q", snapshot.SchemaVersion)
	}
	if snapshot.RuleKey != row.CalendarRuleKey ||
		snapshot.Result.Provenance.AlgorithmVersion != row.CalendarAlgorithmVersion ||
		snapshot.Result.Provenance.RuleVersion != row.CalendarRuleVersion ||
		snapshot.DataVersion != row.CalendarDataVersion {
		return BirthInfo{}, fmt.Errorf("birth calendar snapshot metadata mismatch for %s", row.ID)
	}
	if !reflect.DeepEqual(snapshot.Result.Input, payload.Calendar) {
		return BirthInfo{}, fmt.Errorf("birth calendar snapshot input mismatch for %s", row.ID)
	}
	item.Calendar = &snapshot.Result
	return item, nil
}

// sealCalendarSnapshot encrypts the result for one birth version with AAD bound
// to that birth id. The version columns are stored separately for indexed
// impact analysis and are cross-checked against this authenticated snapshot on
// every read.
func (s *Service) sealCalendarSnapshot(birthID string, capturedAt time.Time, result core.Result) (string, error) {
	snapshot := CalendarSnapshot{
		SchemaVersion: CalendarSnapshotSchema,
		RuleKey:       core.RuleKey,
		DataVersion:   core.DataVersion,
		CapturedAt:    capturedAt,
		Result:        result,
	}
	encrypted, err := s.box.SealJSON("birth_calendar:"+birthID, snapshot)
	if err != nil {
		return "", fmt.Errorf("encrypt birth calendar snapshot: %w", err)
	}
	return encrypted, nil
}

func sanitizeProfile(private ProfilePrivate) (ProfilePrivate, error) {
	private.DisplayName = strings.TrimSpace(private.DisplayName)
	private.Relationship = strings.ToLower(strings.TrimSpace(private.Relationship))
	private.Gender = strings.ToLower(strings.TrimSpace(private.Gender))
	private.Notes = strings.TrimSpace(private.Notes)
	if private.DisplayName == "" || utf8.RuneCountInString(private.DisplayName) > 80 {
		return ProfilePrivate{}, validation("档案名称长度必须在 1 到 80 个字符之间")
	}
	if !contains([]string{"self", "partner", "child", "parent", "sibling", "friend", "other"}, private.Relationship) {
		return ProfilePrivate{}, validation("关系类型无效")
	}
	if private.Gender == "" {
		private.Gender = "unspecified"
	}
	if !contains([]string{"unspecified", "female", "male", "other"}, private.Gender) {
		return ProfilePrivate{}, validation("性别选项无效")
	}
	if utf8.RuneCountInString(private.Notes) > 1000 {
		return ProfilePrivate{}, validation("备注不能超过 1000 个字符")
	}
	return private, nil
}

func sanitizeBirth(payload BirthInfoPayload) (BirthInfoPayload, core.Result, error) {
	calendarInput, err := core.Normalize(payload.Calendar)
	if err != nil {
		return BirthInfoPayload{}, core.Result{}, err
	}
	result, err := core.Convert(calendarInput)
	if err != nil {
		return BirthInfoPayload{}, core.Result{}, err
	}
	payload.Calendar = calendarInput
	payload.Country = strings.TrimSpace(payload.Country)
	payload.Province = strings.TrimSpace(payload.Province)
	payload.City = strings.TrimSpace(payload.City)
	payload.PlaceName = strings.TrimSpace(payload.PlaceName)
	payload.CoordinateSource = strings.TrimSpace(payload.CoordinateSource)
	for field, value := range map[string]string{
		"国家": payload.Country, "省份": payload.Province, "城市": payload.City, "地点": payload.PlaceName, "坐标来源": payload.CoordinateSource,
	} {
		if utf8.RuneCountInString(value) > 120 {
			return BirthInfoPayload{}, core.Result{}, validation("%s不能超过 120 个字符", field)
		}
	}
	if (payload.Latitude == nil) != (payload.Longitude == nil) {
		return BirthInfoPayload{}, core.Result{}, validation("经纬度必须同时提供或同时留空")
	}
	if payload.Latitude != nil {
		lat, lon := *payload.Latitude, *payload.Longitude
		if math.IsNaN(lat) || math.IsInf(lat, 0) || lat < -90 || lat > 90 {
			return BirthInfoPayload{}, core.Result{}, validation("纬度必须在 -90 到 90 之间")
		}
		if math.IsNaN(lon) || math.IsInf(lon, 0) || lon < -180 || lon > 180 {
			return BirthInfoPayload{}, core.Result{}, validation("经度必须在 -180 到 180 之间")
		}
	}
	return payload, result, nil
}

func contains(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}
