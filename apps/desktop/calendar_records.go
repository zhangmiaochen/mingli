package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"mingli.local/platform/pkg/core/calendar"
)

const (
	// CalendarRecordSchemaVersion labels the encrypted calendar snapshot shape.
	CalendarRecordSchemaVersion = "desktop-calendar-record-v1"
	// CalendarDataVersion names the reference-data baseline bundled with R1.
	// R1 calendar math is computed from the embedded lunar-go tables, not from
	// any downloaded data package, so this deliberately records the builtin
	// baseline instead of pretending a data package changed the result.
	CalendarDataVersion = "builtin:" + calendar.LibraryVersion

	DefaultCalendarRecordLimit = 50
	MaxCalendarRecordLimit     = 200
)

var (
	// ErrCalendarRecordNotFound is returned for an unknown/deleted record id.
	ErrCalendarRecordNotFound = errors.New("本地历法记录不存在或已删除")
)

// CalendarRecordProvenance is the complete version stamp of a saved snapshot.
// It is copied into the encrypted snapshot and mirrored into clear columns; on
// read both copies must agree or the record is rejected as tampered.
type CalendarRecordProvenance struct {
	AlgorithmVersion string `json:"algorithmVersion"`
	RuleVersion      string `json:"ruleVersion"`
	CalendarLibrary  string `json:"calendarLibrary"`
	TimezoneData     string `json:"timezoneData"`
	SolarTermZone    string `json:"solarTermZone"`
	DataVersion      string `json:"dataVersion"`
}

// CalendarRecordSummary is the decrypted list item. It intentionally carries
// the resolved result summary (not the raw ciphertext).
type CalendarRecordSummary struct {
	ID         string                   `json:"id"`
	ProfileID  string                   `json:"profileId"`
	CreatedAt  string                   `json:"createdAt"`
	Input      calendar.Input           `json:"input"`
	SolarDate  calendar.Date            `json:"solarDate"`
	LunarDate  calendar.LunarDate       `json:"lunarDate"`
	GanZhi     calendar.GanZhi          `json:"ganZhi"`
	InstantUTC string                   `json:"instantUtc"`
	HasInstant bool                     `json:"hasInstant"`
	Warnings   []string                 `json:"warnings"`
	Provenance CalendarRecordProvenance `json:"provenance"`
}

// CalendarRecord is the read-only detail of a saved calendar snapshot. It is
// always returned from the stored snapshot; nothing here is recomputed.
type CalendarRecord struct {
	ID         string                   `json:"id"`
	ProfileID  string                   `json:"profileId"`
	CreatedAt  string                   `json:"createdAt"`
	Input      calendar.Input           `json:"input"`
	Result     calendar.Result          `json:"result"`
	Provenance CalendarRecordProvenance `json:"provenance"`
	Immutable  bool                     `json:"immutable"`
}

// CalendarRecordQuery filters local calendar records. ProfileID and the
// createdAt From/To range are applied in SQL; LocalDate ("YYYY-MM-DD") is
// matched against the resolved Gregorian date of each decrypted snapshot.
type CalendarRecordQuery struct {
	ProfileID string `json:"profileId"`
	From      string `json:"from"`
	To        string `json:"to"`
	LocalDate string `json:"localDate"`
	Limit     int    `json:"limit"`
}

// calendarSnapshot is the encrypted result payload. SchemaVersion and
// Provenance are inside the AEAD envelope so version metadata cannot be
// rewritten without detection.
type calendarSnapshot struct {
	SchemaVersion string                   `json:"schemaVersion"`
	Result        calendar.Result          `json:"result"`
	Provenance    CalendarRecordProvenance `json:"provenance"`
}

type calendarRecordRow struct {
	ID               string
	ProfileID        string
	InputEncrypted   string
	ResultEncrypted  string
	AlgorithmVersion string
	RuleVersion      string
	CalendarLibrary  string
	TimezoneData     string
	SolarTermZone    string
	DataVersion      string
	CreatedAt        string
}

func provenanceFromResult(result calendar.Result) CalendarRecordProvenance {
	return CalendarRecordProvenance{
		AlgorithmVersion: result.Provenance.AlgorithmVersion,
		RuleVersion:      result.Provenance.RuleVersion,
		CalendarLibrary:  result.Provenance.CalendarLibrary,
		TimezoneData:     result.Provenance.TimezoneData,
		SolarTermZone:    result.Provenance.SolarTermZone,
		DataVersion:      CalendarDataVersion,
	}
}

func (r calendarRecordRow) matchesProvenance(p CalendarRecordProvenance) bool {
	return r.AlgorithmVersion == p.AlgorithmVersion &&
		r.RuleVersion == p.RuleVersion &&
		r.CalendarLibrary == p.CalendarLibrary &&
		r.TimezoneData == p.TimezoneData &&
		r.SolarTermZone == p.SolarTermZone &&
		r.DataVersion == p.DataVersion
}

// decryptCalendarRecord opens both AEAD envelopes and cross-checks every
// mirrored field. Errors never include decrypted personal data.
func (s *Store) decryptCalendarRecord(row calendarRecordRow) (CalendarRecord, error) {
	var input calendar.Input
	if err := s.open(calendarInputAAD(row.ID), row.InputEncrypted, &input); err != nil {
		return CalendarRecord{}, fmt.Errorf("读取本地历法记录失败：%w", err)
	}
	var snapshot calendarSnapshot
	if err := s.open(calendarResultAAD(row.ID), row.ResultEncrypted, &snapshot); err != nil {
		return CalendarRecord{}, fmt.Errorf("读取本地历法记录失败：%w", err)
	}
	if snapshot.SchemaVersion != CalendarRecordSchemaVersion {
		return CalendarRecord{}, fmt.Errorf("读取本地历法记录失败：不支持的快照格式 %q", snapshot.SchemaVersion)
	}
	if snapshot.Result.Input != input {
		return CalendarRecord{}, errors.New("读取本地历法记录失败：输入快照与结果不一致")
	}
	if !row.matchesProvenance(snapshot.Provenance) {
		return CalendarRecord{}, errors.New("读取本地历法记录失败：版本信息与加密快照不一致，记录可能已被篡改")
	}
	return CalendarRecord{
		ID:         row.ID,
		ProfileID:  row.ProfileID,
		CreatedAt:  row.CreatedAt,
		Input:      input,
		Result:     snapshot.Result,
		Provenance: snapshot.Provenance,
		Immutable:  true,
	}, nil
}

// ConvertCalendar is a pure offline conversion through the shared Go core.
// It performs no I/O and never fills an unknown time with a default clock.
func ConvertCalendar(input calendar.Input) (calendar.Result, error) {
	return calendar.Convert(input)
}

// SaveCalendarRecord converts the input through the shared Go core and stores
// the normalized input snapshot plus the complete result snapshot as one
// immutable, encrypted record. The snapshot is never recomputed on read, so a
// later rule or library upgrade cannot change what a saved record says.
func (s *Store) SaveCalendarRecord(ctx context.Context, input calendar.Input, profileID string) (CalendarRecord, error) {
	profileID = strings.TrimSpace(profileID)
	if profileID != "" {
		normalized, err := normalizeRecordID(profileID, "档案标识")
		if err != nil {
			return CalendarRecord{}, err
		}
		profileID = normalized
	}
	result, err := calendar.Convert(input)
	if err != nil {
		return CalendarRecord{}, err
	}
	id, err := newRecordID()
	if err != nil {
		return CalendarRecord{}, err
	}
	provenance := provenanceFromResult(result)
	snapshot := calendarSnapshot{
		SchemaVersion: CalendarRecordSchemaVersion,
		Result:        result,
		Provenance:    provenance,
	}
	inputEncrypted, err := s.seal(calendarInputAAD(id), result.Input)
	if err != nil {
		return CalendarRecord{}, err
	}
	resultEncrypted, err := s.seal(calendarResultAAD(id), snapshot)
	if err != nil {
		return CalendarRecord{}, err
	}
	createdAt := s.timestamp()

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return CalendarRecord{}, fmt.Errorf("无法开始保存本地历法记录: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if profileID != "" {
		var exists int
		err := tx.QueryRowContext(ctx, `SELECT 1 FROM local_profiles WHERE id = ?`, profileID).Scan(&exists)
		if errors.Is(err, sql.ErrNoRows) {
			return CalendarRecord{}, ErrProfileNotFound
		}
		if err != nil {
			return CalendarRecord{}, fmt.Errorf("查询本地档案失败: %w", err)
		}
	}
	var profileValue any
	if profileID != "" {
		profileValue = profileID
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO local_calendar_records(
			id, profile_id, input_encrypted, result_encrypted,
			algorithm_version, rule_version, calendar_library, timezone_data, solar_term_zone, data_version, created_at
		) VALUES(?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		id, profileValue, inputEncrypted, resultEncrypted,
		provenance.AlgorithmVersion, provenance.RuleVersion, provenance.CalendarLibrary,
		provenance.TimezoneData, provenance.SolarTermZone, provenance.DataVersion, createdAt,
	); err != nil {
		return CalendarRecord{}, fmt.Errorf("保存本地历法记录失败: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return CalendarRecord{}, fmt.Errorf("提交本地历法记录失败: %w", err)
	}

	return CalendarRecord{
		ID:         id,
		ProfileID:  profileID,
		CreatedAt:  createdAt,
		Input:      result.Input,
		Result:     result,
		Provenance: provenance,
		Immutable:  true,
	}, nil
}

// normalizeCalendarRecordQuery validates the filter and applies list bounds.
func normalizeCalendarRecordQuery(query CalendarRecordQuery) (CalendarRecordQuery, error) {
	query.ProfileID = strings.TrimSpace(query.ProfileID)
	if query.ProfileID != "" {
		normalized, err := normalizeRecordID(query.ProfileID, "档案标识")
		if err != nil {
			return CalendarRecordQuery{}, err
		}
		query.ProfileID = normalized
	}
	query.LocalDate = strings.TrimSpace(query.LocalDate)
	if query.LocalDate != "" {
		if _, err := time.Parse("2006-01-02", query.LocalDate); err != nil {
			return CalendarRecordQuery{}, inputError("查询日期格式必须为 YYYY-MM-DD")
		}
	}
	normalizeTime := func(value, label string) (string, error) {
		value = strings.TrimSpace(value)
		if value == "" {
			return "", nil
		}
		parsed, err := time.Parse(time.RFC3339, value)
		if err != nil {
			return "", inputError("%s格式必须为 RFC3339（例如 2026-12-30T08:00:00Z）", label)
		}
		return parsed.UTC().Format(createdAtLayout), nil
	}
	from, err := normalizeTime(query.From, "查询开始时间")
	if err != nil {
		return CalendarRecordQuery{}, err
	}
	to, err := normalizeTime(query.To, "查询结束时间")
	if err != nil {
		return CalendarRecordQuery{}, err
	}
	if from != "" && to != "" && from > to {
		return CalendarRecordQuery{}, inputError("查询结束时间必须晚于开始时间")
	}
	query.From, query.To = from, to
	if query.Limit <= 0 {
		query.Limit = DefaultCalendarRecordLimit
	}
	if query.Limit > MaxCalendarRecordLimit {
		query.Limit = MaxCalendarRecordLimit
	}
	return query, nil
}

// ListCalendarRecords returns decrypted summaries newest first. When LocalDate
// is supplied, records are filtered in Go after decryption because the civil
// date is personal data and is never stored in clear text.
func (s *Store) ListCalendarRecords(ctx context.Context, query CalendarRecordQuery) ([]CalendarRecordSummary, error) {
	query, err := normalizeCalendarRecordQuery(query)
	if err != nil {
		return nil, err
	}

	var builder strings.Builder
	builder.WriteString(`SELECT id, COALESCE(profile_id, ''), input_encrypted, result_encrypted,
		algorithm_version, rule_version, calendar_library, timezone_data, solar_term_zone, data_version, created_at
		FROM local_calendar_records WHERE 1 = 1`)
	args := make([]any, 0, 4)
	if query.ProfileID != "" {
		builder.WriteString(` AND profile_id = ?`)
		args = append(args, query.ProfileID)
	}
	if query.From != "" {
		builder.WriteString(` AND created_at >= ?`)
		args = append(args, query.From)
	}
	if query.To != "" {
		builder.WriteString(` AND created_at <= ?`)
		args = append(args, query.To)
	}
	// Calendar records are insert-only; rowid keeps equal-timestamp records in
	// newest-insert-first order instead of falling back to a random UUID.
	builder.WriteString(` ORDER BY created_at DESC, rowid DESC`)
	if query.LocalDate == "" {
		builder.WriteString(` LIMIT ?`)
		args = append(args, query.Limit)
	}

	rows, err := s.db.QueryContext(ctx, builder.String(), args...)
	if err != nil {
		return nil, fmt.Errorf("查询本地历法记录失败: %w", err)
	}
	defer rows.Close()

	summaries := make([]CalendarRecordSummary, 0, query.Limit)
	for rows.Next() {
		var row calendarRecordRow
		if err := rows.Scan(
			&row.ID, &row.ProfileID, &row.InputEncrypted, &row.ResultEncrypted,
			&row.AlgorithmVersion, &row.RuleVersion, &row.CalendarLibrary,
			&row.TimezoneData, &row.SolarTermZone, &row.DataVersion, &row.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("读取本地历法记录失败: %w", err)
		}
		record, err := s.decryptCalendarRecord(row)
		if err != nil {
			return nil, err
		}
		if query.LocalDate != "" {
			solar := record.Result.SolarDate
			if fmt.Sprintf("%04d-%02d-%02d", solar.Year, solar.Month, solar.Day) != query.LocalDate {
				continue
			}
		}
		summaries = append(summaries, calendarSummary(record))
		if len(summaries) >= query.Limit {
			break
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("遍历本地历法记录失败: %w", err)
	}
	return summaries, nil
}

func calendarSummary(record CalendarRecord) CalendarRecordSummary {
	summary := CalendarRecordSummary{
		ID:         record.ID,
		ProfileID:  record.ProfileID,
		CreatedAt:  record.CreatedAt,
		Input:      record.Input,
		SolarDate:  record.Result.SolarDate,
		LunarDate:  record.Result.LunarDate,
		GanZhi:     record.Result.GanZhi,
		Warnings:   record.Result.Warnings,
		Provenance: record.Provenance,
	}
	if summary.Warnings == nil {
		summary.Warnings = []string{}
	}
	if record.Result.Instant != nil {
		summary.HasInstant = true
		summary.InstantUTC = record.Result.Instant.UTC
	}
	return summary
}

// GetCalendarRecord returns a stored immutable snapshot without recomputing it.
func (s *Store) GetCalendarRecord(ctx context.Context, id string) (CalendarRecord, error) {
	id, err := normalizeRecordID(id, "历法记录标识")
	if err != nil {
		return CalendarRecord{}, err
	}
	var row calendarRecordRow
	err = s.db.QueryRowContext(ctx,
		`SELECT id, COALESCE(profile_id, ''), input_encrypted, result_encrypted,
		        algorithm_version, rule_version, calendar_library, timezone_data, solar_term_zone, data_version, created_at
		 FROM local_calendar_records WHERE id = ?`, id,
	).Scan(
		&row.ID, &row.ProfileID, &row.InputEncrypted, &row.ResultEncrypted,
		&row.AlgorithmVersion, &row.RuleVersion, &row.CalendarLibrary,
		&row.TimezoneData, &row.SolarTermZone, &row.DataVersion, &row.CreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return CalendarRecord{}, ErrCalendarRecordNotFound
	}
	if err != nil {
		return CalendarRecord{}, fmt.Errorf("查询本地历法记录失败: %w", err)
	}
	return s.decryptCalendarRecord(row)
}
