package datacenter

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jmoiron/sqlx"

	"mingli.local/platform/internal/infrastructure/database"
	"mingli.local/platform/internal/infrastructure/ids"
)

type recordRow struct {
	ID              string     `db:"id"`
	DatasetID       string     `db:"dataset_id"`
	Key             string     `db:"key"`
	PayloadJSON     string     `db:"payload_json"`
	SourceID        string     `db:"source_id"`
	Version         int        `db:"version"`
	ReviewStatus    string     `db:"review_status"`
	Active          bool       `db:"active"`
	CreatedBy       string     `db:"created_by"`
	CreatedByEmail  string     `db:"created_by_email"`
	UpdatedBy       string     `db:"updated_by"`
	UpdatedByEmail  string     `db:"updated_by_email"`
	SubmittedBy     string     `db:"submitted_by"`
	SubmittedAt     *time.Time `db:"submitted_at"`
	ReviewedBy      string     `db:"reviewed_by"`
	ReviewedByEmail string     `db:"reviewed_by_email"`
	ReviewedAt      *time.Time `db:"reviewed_at"`
	ReviewNote      string     `db:"review_note"`
	RetiredBy       string     `db:"retired_by"`
	RetiredAt       *time.Time `db:"retired_at"`
	CreatedAt       time.Time  `db:"created_at"`
	UpdatedAt       time.Time  `db:"updated_at"`
}

const recordColumns = `id, dataset_id, key, payload_json, source_id, version, review_status, active,
	COALESCE(created_by, '') AS created_by, created_by_email,
	COALESCE(updated_by, '') AS updated_by, updated_by_email,
	COALESCE(submitted_by, '') AS submitted_by, submitted_at,
	COALESCE(reviewed_by, '') AS reviewed_by, reviewed_by_email, reviewed_at, review_note,
	COALESCE(retired_by, '') AS retired_by, retired_at, created_at, updated_at`

func (r recordRow) toRecord() Record {
	return Record{
		ID: r.ID, DatasetID: r.DatasetID, Key: r.Key, Payload: json.RawMessage(r.PayloadJSON),
		SourceID: r.SourceID, Version: r.Version, ReviewStatus: r.ReviewStatus, Active: r.Active,
		CreatedBy: r.CreatedBy, CreatedByEmail: r.CreatedByEmail, UpdatedBy: r.UpdatedBy, UpdatedByEmail: r.UpdatedByEmail,
		SubmittedBy: r.SubmittedBy, SubmittedAt: r.SubmittedAt,
		ReviewedBy: r.ReviewedBy, ReviewedByEmail: r.ReviewedByEmail, ReviewedAt: r.ReviewedAt, ReviewNote: r.ReviewNote,
		RetiredBy: r.RetiredBy, RetiredAt: r.RetiredAt, CreatedAt: r.CreatedAt, UpdatedAt: r.UpdatedAt,
	}
}

type versionRow struct {
	ID                 string     `db:"id"`
	RecordID           string     `db:"record_id"`
	Version            int        `db:"version"`
	Action             string     `db:"action"`
	Key                string     `db:"key"`
	PayloadJSON        string     `db:"payload_json"`
	SourceID           string     `db:"source_id"`
	ReviewStatus       string     `db:"review_status"`
	Active             bool       `db:"active"`
	CreatedBy          string     `db:"created_by"`
	CreatedByEmail     string     `db:"created_by_email"`
	ContentAuthorID    string     `db:"content_author_id"`
	ContentAuthorEmail string     `db:"content_author_email"`
	ReviewedBy         string     `db:"reviewed_by"`
	ReviewedByEmail    string     `db:"reviewed_by_email"`
	ReviewComment      string     `db:"review_comment"`
	ReviewedAt         *time.Time `db:"reviewed_at"`
	BatchID            string     `db:"batch_id"`
	CreatedAt          time.Time  `db:"created_at"`
}

const versionColumns = `id, record_id, version, action, key, payload_json, source_id, review_status, active,
	COALESCE(created_by, '') AS created_by, created_by_email,
	COALESCE(content_author_id, '') AS content_author_id, content_author_email,
	COALESCE(reviewed_by, '') AS reviewed_by, reviewed_by_email, review_comment, reviewed_at,
	COALESCE(batch_id, '') AS batch_id, created_at`

func (r versionRow) toVersion() RecordVersion {
	return RecordVersion{
		ID: r.ID, RecordID: r.RecordID, Version: r.Version, Action: r.Action, Key: r.Key,
		Payload: json.RawMessage(r.PayloadJSON), SourceID: r.SourceID, ReviewStatus: r.ReviewStatus,
		Active: r.Active, CreatedBy: r.CreatedBy, CreatedByEmail: r.CreatedByEmail,
		ContentAuthorID: r.ContentAuthorID, ContentAuthorEmail: r.ContentAuthorEmail,
		ReviewedBy: r.ReviewedBy, ReviewedByEmail: r.ReviewedByEmail, ReviewComment: r.ReviewComment,
		ReviewedAt: r.ReviewedAt, BatchID: r.BatchID, CreatedAt: r.CreatedAt,
	}
}

// recordState is the mutable snapshot persisted on reference_records and
// copied into each immutable reference_record_versions row.
type recordState struct {
	Key                string
	PayloadJSON        string
	SourceID           string
	ReviewStatus       string
	Active             bool
	SubmittedBy        string
	SubmittedAt        *time.Time
	ReviewedBy         string
	ReviewedByEmail    string
	ReviewedAt         *time.Time
	ReviewNote         string
	RetiredBy          string
	RetiredAt          *time.Time
	ContentAuthorID    string
	ContentAuthorEmail string
}

func stateFromRow(row recordRow, contentAuthorID, contentAuthorEmail string) recordState {
	return recordState{
		Key: row.Key, PayloadJSON: row.PayloadJSON, SourceID: row.SourceID,
		ReviewStatus: row.ReviewStatus, Active: row.Active,
		SubmittedBy: row.SubmittedBy, SubmittedAt: row.SubmittedAt,
		ReviewedBy: row.ReviewedBy, ReviewedByEmail: row.ReviewedByEmail,
		ReviewedAt: row.ReviewedAt, ReviewNote: row.ReviewNote,
		RetiredBy: row.RetiredBy, RetiredAt: row.RetiredAt,
		ContentAuthorID: contentAuthorID, ContentAuthorEmail: contentAuthorEmail,
	}
}

// recordSnapshot is the before-state stored on import rows so rollback can
// restore a record without touching later versions. Content author metadata is
// preserved so a restored draft keeps its review separation.
type recordSnapshot struct {
	Key                string          `json:"key"`
	Payload            json.RawMessage `json:"payload"`
	SourceID           string          `json:"sourceId"`
	ReviewStatus       string          `json:"reviewStatus"`
	Active             bool            `json:"active"`
	SubmittedBy        string          `json:"submittedBy,omitempty"`
	SubmittedAt        *time.Time      `json:"submittedAt,omitempty"`
	ReviewedBy         string          `json:"reviewedBy,omitempty"`
	ReviewedByEmail    string          `json:"reviewedByEmail,omitempty"`
	ReviewedAt         *time.Time      `json:"reviewedAt,omitempty"`
	ReviewNote         string          `json:"reviewNote,omitempty"`
	RetiredBy          string          `json:"retiredBy,omitempty"`
	RetiredAt          *time.Time      `json:"retiredAt,omitempty"`
	ContentAuthorID    string          `json:"contentAuthorId,omitempty"`
	ContentAuthorEmail string          `json:"contentAuthorEmail,omitempty"`
	Version            int             `json:"version"`
}

func (st recordState) snapshot(version int) recordSnapshot {
	return recordSnapshot{
		Key: st.Key, Payload: json.RawMessage(st.PayloadJSON), SourceID: st.SourceID,
		ReviewStatus: st.ReviewStatus, Active: st.Active,
		SubmittedBy: st.SubmittedBy, SubmittedAt: st.SubmittedAt,
		ReviewedBy: st.ReviewedBy, ReviewedByEmail: st.ReviewedByEmail,
		ReviewedAt: st.ReviewedAt, ReviewNote: st.ReviewNote,
		RetiredBy: st.RetiredBy, RetiredAt: st.RetiredAt,
		ContentAuthorID: st.ContentAuthorID, ContentAuthorEmail: st.ContentAuthorEmail, Version: version,
	}
}

func (snap recordSnapshot) state() recordState {
	return recordState{
		Key: snap.Key, PayloadJSON: string(snap.Payload), SourceID: snap.SourceID,
		ReviewStatus: snap.ReviewStatus, Active: snap.Active,
		SubmittedBy: snap.SubmittedBy, SubmittedAt: snap.SubmittedAt,
		ReviewedBy: snap.ReviewedBy, ReviewedByEmail: snap.ReviewedByEmail,
		ReviewedAt: snap.ReviewedAt, ReviewNote: snap.ReviewNote,
		RetiredBy: snap.RetiredBy, RetiredAt: snap.RetiredAt,
		ContentAuthorID: snap.ContentAuthorID, ContentAuthorEmail: snap.ContentAuthorEmail,
	}
}

func (s *Service) loadRecord(ctx context.Context, q database.Querier, id string, forUpdate bool) (recordRow, error) {
	query := `SELECT ` + recordColumns + ` FROM reference_records WHERE id = ?`
	if forUpdate && s.driver == "postgres" {
		query += ` FOR UPDATE`
	}
	var row recordRow
	if err := q.GetContext(ctx, &row, q.Rebind(query), id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return recordRow{}, notFound("资料记录不存在")
		}
		return recordRow{}, fmt.Errorf("load reference record: %w", err)
	}
	return row, nil
}

func (s *Service) loadLatestVersion(ctx context.Context, q database.Querier, recordID string, forUpdate bool) (versionRow, error) {
	query := `SELECT ` + versionColumns + ` FROM reference_record_versions WHERE record_id = ? ORDER BY version DESC LIMIT 1`
	if forUpdate && s.driver == "postgres" {
		query += ` FOR UPDATE`
	}
	var row versionRow
	if err := q.GetContext(ctx, &row, q.Rebind(query), recordID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return versionRow{}, fmt.Errorf("record %s has no version history", recordID)
		}
		return versionRow{}, fmt.Errorf("load latest record version: %w", err)
	}
	return row, nil
}

func (s *Service) insertVersion(ctx context.Context, tx *sqlx.Tx, recordID string, version int, action string, st recordState, actor Actor, batchID string, now time.Time) error {
	insert := tx.Rebind(`INSERT INTO reference_record_versions
		(id, record_id, version, action, key, payload_json, source_id, review_status, active,
		 created_by, created_by_email, content_author_id, content_author_email,
		 reviewed_by, reviewed_by_email, review_comment, reviewed_at, batch_id, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`)
	if _, err := tx.ExecContext(ctx, insert, ids.New(), recordID, version, action, st.Key, st.PayloadJSON,
		st.SourceID, st.ReviewStatus, st.Active, nullableID(actor.UserID), actor.Email,
		nullableID(st.ContentAuthorID), st.ContentAuthorEmail, nullableID(st.ReviewedBy), st.ReviewedByEmail,
		st.ReviewNote, nullableTime(st.ReviewedAt), nullableID(batchID), now); err != nil {
		return fmt.Errorf("insert record version: %w", err)
	}
	return nil
}

// CreateRecord creates a draft record (active, version 1) and its first
// immutable version. The dataset's schema and hanzi rules are enforced before
// any write.
func (s *Service) CreateRecord(ctx context.Context, actor Actor, input RecordInput) (Record, error) {
	datasetKey := strings.TrimSpace(input.DatasetID)
	if datasetKey == "" {
		return Record{}, fieldValidationError([]FieldError{fieldError("datasetId", "missing_required", "数据集 datasetId 为必填项")})
	}
	_, fields, err := s.loadDataset(ctx, s.db, datasetKey)
	if err != nil {
		return Record{}, err
	}
	key, payload, errs := normalizeRecordInput(datasetKey, fields, input.Key, input.Payload)
	if len(errs) > 0 {
		return Record{}, fieldValidationError(errs)
	}
	sourceID := strings.TrimSpace(input.SourceID)
	if sourceID == "" {
		return Record{}, fieldValidationError([]FieldError{fieldError("sourceId", "missing_required", "记录来源 sourceId 为必填项")})
	}
	var created recordRow
	err = database.WithTx(ctx, s.db, func(tx *sqlx.Tx) error {
		if _, err := s.loadSource(ctx, tx, sourceID, false); err != nil {
			return err
		}
		var count int
		if err := tx.GetContext(ctx, &count, tx.Rebind(`SELECT COUNT(*) FROM reference_records WHERE dataset_id = ? AND key = ?`), datasetKey, key); err != nil {
			return fmt.Errorf("check duplicate record key: %w", err)
		}
		if count > 0 {
			return newError(http.StatusConflict, "record_exists", "同一数据集下已存在相同 key 的记录", map[string]any{"datasetId": datasetKey, "key": key})
		}
		now := s.now()
		recordID := ids.New()
		state := recordState{
			Key: key, PayloadJSON: string(payload), SourceID: sourceID, ReviewStatus: ReviewDraft, Active: true,
			ContentAuthorID: actor.UserID, ContentAuthorEmail: actor.Email,
		}
		insert := tx.Rebind(`INSERT INTO reference_records
			(id, dataset_id, key, payload_json, source_id, version, review_status, active,
			 created_by, created_by_email, updated_by, updated_by_email, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, 1, ?, ?, ?, ?, ?, ?, ?, ?)`)
		if _, err := tx.ExecContext(ctx, insert, recordID, datasetKey, key, state.PayloadJSON, sourceID,
			ReviewDraft, true, nullableID(actor.UserID), actor.Email, nullableID(actor.UserID), actor.Email, now, now); err != nil {
			return fmt.Errorf("insert reference record: %w", err)
		}
		if err := s.insertVersion(ctx, tx, recordID, 1, ActionCreated, state, actor, "", now); err != nil {
			return err
		}
		if err := s.recordAudit(ctx, tx, actor, "data.record.created", "reference_record", recordID, map[string]any{
			"datasetId": datasetKey, "key": key, "version": 1, "sourceId": sourceID,
		}); err != nil {
			return err
		}
		created, err = s.loadRecord(ctx, tx, recordID, false)
		return err
	})
	if err != nil {
		return Record{}, err
	}
	return created.toRecord(), nil
}

// GetRecord returns the current record state.
func (s *Service) GetRecord(ctx context.Context, id string) (Record, error) {
	row, err := s.loadRecord(ctx, s.db, id, false)
	if err != nil {
		return Record{}, err
	}
	return row.toRecord(), nil
}

// ListRecords lists current records with dataset, text, active and review
// status filters. Results are ordered by most recent update.
func (s *Service) ListRecords(ctx context.Context, filter RecordFilter) ([]Record, int, error) {
	if filter.Limit < 1 || filter.Limit > 100 || filter.Offset < 0 {
		return nil, 0, validationError("分页参数超出范围")
	}
	queryText := strings.TrimSpace(filter.Query)
	if utf8.RuneCountInString(queryText) > 200 {
		return nil, 0, fieldValidationError([]FieldError{fieldError("query", "invalid_value", "搜索关键词不能超过 200 个字符")})
	}
	reviewStatus := strings.TrimSpace(filter.ReviewStatus)
	if reviewStatus != "" && !validReviewStatuses[reviewStatus] {
		return nil, 0, fieldValidationError([]FieldError{fieldError("reviewStatus", "invalid_enum", "审核状态必须为 draft、in_review、approved 或 rejected")})
	}
	datasetKey := strings.TrimSpace(filter.Dataset)
	if datasetKey != "" {
		if _, _, err := s.loadDataset(ctx, s.db, datasetKey); err != nil {
			return nil, 0, err
		}
	}

	where := []string{"1 = 1"}
	args := make([]any, 0, 6)
	if datasetKey != "" {
		where = append(where, "dataset_id = ?")
		args = append(args, datasetKey)
	}
	if queryText != "" {
		pattern := "%" + escapeLike(strings.ToLower(queryText)) + "%"
		where = append(where, `(LOWER(key) LIKE ? ESCAPE '\' OR LOWER(payload_json) LIKE ? ESCAPE '\')`)
		args = append(args, pattern, pattern)
	}
	if filter.Active != nil {
		where = append(where, "active = ?")
		args = append(args, *filter.Active)
	}
	if reviewStatus != "" {
		where = append(where, "review_status = ?")
		args = append(args, reviewStatus)
	}
	whereSQL := strings.Join(where, " AND ")

	var total int
	if err := s.db.GetContext(ctx, &total, s.db.Rebind(`SELECT COUNT(*) FROM reference_records WHERE `+whereSQL), args...); err != nil {
		return nil, 0, fmt.Errorf("count reference records: %w", err)
	}
	listArgs := append(append([]any{}, args...), filter.Limit, filter.Offset)
	query := s.db.Rebind(`SELECT ` + recordColumns + ` FROM reference_records WHERE ` + whereSQL + ` ORDER BY updated_at DESC, id DESC LIMIT ? OFFSET ?`)
	var rows []recordRow
	if err := s.db.SelectContext(ctx, &rows, query, listArgs...); err != nil {
		return nil, 0, fmt.Errorf("list reference records: %w", err)
	}
	out := make([]Record, 0, len(rows))
	for _, row := range rows {
		out = append(out, row.toRecord())
	}
	return out, total, nil
}

func escapeLike(value string) string {
	replacer := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return replacer.Replace(value)
}

// UpdateRecord edits key, payload or source and appends an `updated` version.
// The resulting record is a draft again and must be re-submitted for review.
func (s *Service) UpdateRecord(ctx context.Context, actor Actor, id string, patch RecordPatch) (Record, error) {
	if patch.Key == nil && patch.Payload == nil && patch.SourceID == nil && patch.DatasetID == nil {
		return Record{}, validationError("至少需要提供一个可修改字段")
	}
	var result recordRow
	err := database.WithTx(ctx, s.db, func(tx *sqlx.Tx) error {
		row, err := s.loadRecord(ctx, tx, id, true)
		if err != nil {
			return err
		}
		if patch.DatasetID != nil && strings.TrimSpace(*patch.DatasetID) != row.DatasetID {
			return fieldValidationError([]FieldError{fieldError("datasetId", "invalid_value", "记录的数据集不可修改")})
		}
		if !row.Active {
			return newError(http.StatusUnprocessableEntity, "invalid_state", "记录已停用，请先启用后再编辑", map[string]any{"recordId": row.ID, "active": row.Active})
		}
		if row.ReviewStatus == ReviewInReview {
			return newError(http.StatusUnprocessableEntity, "invalid_state", "记录处于待审核状态，不能编辑；请先由审核人通过或驳回", map[string]any{"recordId": row.ID, "reviewStatus": row.ReviewStatus})
		}
		_, fields, err := s.loadDataset(ctx, tx, row.DatasetID)
		if err != nil {
			return err
		}
		nextKey := row.Key
		if patch.Key != nil {
			nextKey = *patch.Key
		}
		nextPayload := json.RawMessage(row.PayloadJSON)
		if patch.Payload != nil {
			nextPayload = *patch.Payload
		}
		nextSourceID := row.SourceID
		if patch.SourceID != nil {
			nextSourceID = strings.TrimSpace(*patch.SourceID)
		}
		keyOut, payloadOut, errs := normalizeRecordInput(row.DatasetID, fields, nextKey, nextPayload)
		if len(errs) > 0 {
			return fieldValidationError(errs)
		}
		if nextSourceID == "" {
			return fieldValidationError([]FieldError{fieldError("sourceId", "missing_required", "记录来源 sourceId 为必填项")})
		}
		if nextSourceID != row.SourceID {
			if _, err := s.loadSource(ctx, tx, nextSourceID, false); err != nil {
				return err
			}
		}
		changed := make([]string, 0, 3)
		if keyOut != row.Key {
			changed = append(changed, "key")
		}
		if string(payloadOut) != row.PayloadJSON {
			changed = append(changed, "payload")
		}
		if nextSourceID != row.SourceID {
			changed = append(changed, "sourceId")
		}
		if len(changed) == 0 {
			result = row
			return nil
		}
		if keyOut != row.Key {
			var count int
			if err := tx.GetContext(ctx, &count, tx.Rebind(`SELECT COUNT(*) FROM reference_records WHERE dataset_id = ? AND key = ? AND id <> ?`), row.DatasetID, keyOut, row.ID); err != nil {
				return fmt.Errorf("check duplicate record key: %w", err)
			}
			if count > 0 {
				return newError(http.StatusConflict, "record_exists", "同一数据集下已存在相同 key 的记录", map[string]any{"datasetId": row.DatasetID, "key": keyOut})
			}
		}
		now := s.now()
		nextVersion := row.Version + 1
		state := recordState{
			Key: keyOut, PayloadJSON: string(payloadOut), SourceID: nextSourceID,
			ReviewStatus: ReviewDraft, Active: true,
			ContentAuthorID: actor.UserID, ContentAuthorEmail: actor.Email,
		}
		update := tx.Rebind(`UPDATE reference_records SET key = ?, payload_json = ?, source_id = ?, version = ?,
			review_status = 'draft', active = ?, submitted_by = NULL, submitted_at = NULL,
			reviewed_by = NULL, reviewed_by_email = '', reviewed_at = NULL, review_note = '',
			retired_by = NULL, retired_at = NULL, updated_by = ?, updated_by_email = ?, updated_at = ? WHERE id = ?`)
		if _, err := tx.ExecContext(ctx, update, keyOut, state.PayloadJSON, nextSourceID, nextVersion, true,
			nullableID(actor.UserID), actor.Email, now, row.ID); err != nil {
			return fmt.Errorf("update reference record: %w", err)
		}
		if err := s.insertVersion(ctx, tx, row.ID, nextVersion, ActionUpdated, state, actor, "", now); err != nil {
			return err
		}
		if err := s.recordAudit(ctx, tx, actor, "data.record.updated", "reference_record", row.ID, map[string]any{
			"datasetId": row.DatasetID, "key": keyOut, "version": nextVersion, "changedFields": changed, "sourceId": nextSourceID,
		}); err != nil {
			return err
		}
		result, err = s.loadRecord(ctx, tx, row.ID, false)
		return err
	})
	if err != nil {
		return Record{}, err
	}
	return result.toRecord(), nil
}

// ListVersions returns the immutable history newest first.
func (s *Service) ListVersions(ctx context.Context, id string) ([]RecordVersion, error) {
	if _, err := s.loadRecord(ctx, s.db, id, false); err != nil {
		return nil, err
	}
	query := s.db.Rebind(`SELECT ` + versionColumns + ` FROM reference_record_versions WHERE record_id = ? ORDER BY version DESC`)
	var rows []versionRow
	if err := s.db.SelectContext(ctx, &rows, query, id); err != nil {
		return nil, fmt.Errorf("list record versions: %w", err)
	}
	out := make([]RecordVersion, 0, len(rows))
	for _, row := range rows {
		out = append(out, row.toVersion())
	}
	return out, nil
}

// SubmitRecord moves a draft or rejected record to in_review and appends a
// `submitted` version. A source with pending/restricted authorization may be
// submitted for preparation; approval is gated separately.
func (s *Service) SubmitRecord(ctx context.Context, actor Actor, id string) (Record, error) {
	return s.simpleRecordAction(ctx, actor, id, func(tx *sqlx.Tx, row recordRow, latest versionRow, now time.Time) (recordState, string, error) {
		if !row.Active {
			return recordState{}, "", newError(http.StatusUnprocessableEntity, "invalid_state", "记录已停用，请先启用后再提交审核", map[string]any{"recordId": row.ID, "active": row.Active})
		}
		if row.ReviewStatus != ReviewDraft && row.ReviewStatus != ReviewRejected {
			return recordState{}, "", newError(http.StatusUnprocessableEntity, "invalid_state", "只有草稿或已驳回记录可以提交审核", map[string]any{"recordId": row.ID, "reviewStatus": row.ReviewStatus})
		}
		state := stateFromRow(row, latest.ContentAuthorID, latest.ContentAuthorEmail)
		state.ReviewStatus = ReviewInReview
		state.SubmittedBy = actor.UserID
		state.SubmittedAt = &now
		state.ReviewedBy = ""
		state.ReviewedByEmail = ""
		state.ReviewedAt = nil
		state.ReviewNote = ""
		return state, ActionSubmitted, nil
	}, "data.record.submitted", func(row recordRow, state recordState, version int) map[string]any {
		return map[string]any{"datasetId": row.DatasetID, "key": row.Key, "version": version, "sourceId": row.SourceID}
	})
}

// ReviewRecord approves or rejects an in_review record and appends a
// `reviewed` version. Approve requires an authorized source and a reviewer who
// is neither the current version's creator nor its content author.
func (s *Service) ReviewRecord(ctx context.Context, actor Actor, id string, input ReviewInput) (Record, error) {
	decision := strings.ToLower(strings.TrimSpace(input.Decision))
	if decision == "" {
		decision = strings.ToLower(strings.TrimSpace(input.Action))
	}
	note := strings.TrimSpace(input.Note)
	if note == "" {
		note = strings.TrimSpace(input.Comment)
	}
	if decision != "approve" && decision != "reject" {
		return Record{}, fieldValidationError([]FieldError{fieldError("decision", "invalid_enum", "审核结论 decision 必须为 approve 或 reject")})
	}
	if utf8.RuneCountInString(note) > 1000 {
		return Record{}, fieldValidationError([]FieldError{fieldError("note", "invalid_value", "审核备注 note 不能超过 1000 个字符")})
	}
	var auditStatus string
	return s.simpleRecordAction(ctx, actor, id, func(tx *sqlx.Tx, row recordRow, latest versionRow, now time.Time) (recordState, string, error) {
		if !row.Active {
			return recordState{}, "", newError(http.StatusUnprocessableEntity, "invalid_state", "记录已停用，不能审核；请先启用", map[string]any{"recordId": row.ID, "active": row.Active})
		}
		if row.ReviewStatus != ReviewInReview {
			return recordState{}, "", newError(http.StatusUnprocessableEntity, "invalid_state", "只有待审核记录可以审核", map[string]any{"recordId": row.ID, "reviewStatus": row.ReviewStatus})
		}
		if latest.CreatedBy == actor.UserID || latest.ContentAuthorID == actor.UserID {
			return recordState{}, "", newError(http.StatusUnprocessableEntity, "self_review_forbidden",
				"审核人不能是当前版本的创建人或内容作者，请由另一名管理员审核",
				map[string]any{"recordId": row.ID, "version": row.Version, "contentAuthorId": latest.ContentAuthorID, "versionCreatedBy": latest.CreatedBy})
		}
		source, err := s.loadSource(ctx, tx, row.SourceID, false)
		if err != nil {
			return recordState{}, "", err
		}
		auditStatus = source.AuthorizationStatus
		if decision == "approve" && source.AuthorizationStatus != AuthorizationAuthorized {
			return recordState{}, "", newError(http.StatusUnprocessableEntity, "source_not_authorized",
				fmt.Sprintf("当前版本的来源尚未完成授权登记（authorizationStatus=%s），不能通过审核；请先在数据来源中完成授权", source.AuthorizationStatus),
				map[string]any{"recordId": row.ID, "sourceId": source.ID, "sourceCode": source.Code,
					"authorizationStatus": source.AuthorizationStatus, "requiredAuthorizationStatus": AuthorizationAuthorized,
					"hint": "请先完成来源授权登记并将 authorizationStatus 更新为 authorized，再重新审核"})
		}
		state := stateFromRow(row, latest.ContentAuthorID, latest.ContentAuthorEmail)
		if decision == "approve" {
			state.ReviewStatus = ReviewApproved
		} else {
			state.ReviewStatus = ReviewRejected
		}
		state.ReviewedBy = actor.UserID
		state.ReviewedByEmail = actor.Email
		state.ReviewedAt = &now
		state.ReviewNote = note
		return state, ActionReviewed, nil
	}, "data.record.reviewed", func(row recordRow, state recordState, version int) map[string]any {
		return map[string]any{"datasetId": row.DatasetID, "key": row.Key, "version": version, "decision": decision,
			"reviewStatus": state.ReviewStatus, "sourceId": row.SourceID, "sourceAuthorizationStatus": auditStatus}
	})
}

// RetireRecord deactivates an active record and appends a `retired` version.
// History and references are preserved.
func (s *Service) RetireRecord(ctx context.Context, actor Actor, id string) (Record, error) {
	return s.simpleRecordAction(ctx, actor, id, func(tx *sqlx.Tx, row recordRow, latest versionRow, now time.Time) (recordState, string, error) {
		if !row.Active {
			return recordState{}, "", newError(http.StatusUnprocessableEntity, "invalid_state", "记录已停用，无需重复停用", map[string]any{"recordId": row.ID, "active": row.Active})
		}
		state := stateFromRow(row, latest.ContentAuthorID, latest.ContentAuthorEmail)
		state.Active = false
		state.RetiredBy = actor.UserID
		state.RetiredAt = &now
		return state, ActionRetired, nil
	}, "data.record.retired", func(row recordRow, state recordState, version int) map[string]any {
		return map[string]any{"datasetId": row.DatasetID, "key": row.Key, "version": version}
	})
}

// ReactivateRecord enables a retired record and appends a `reactivated`
// version. The review status is preserved.
func (s *Service) ReactivateRecord(ctx context.Context, actor Actor, id string) (Record, error) {
	return s.simpleRecordAction(ctx, actor, id, func(tx *sqlx.Tx, row recordRow, latest versionRow, now time.Time) (recordState, string, error) {
		if row.Active {
			return recordState{}, "", newError(http.StatusUnprocessableEntity, "invalid_state", "记录已启用，无需重复启用", map[string]any{"recordId": row.ID, "active": row.Active})
		}
		state := stateFromRow(row, latest.ContentAuthorID, latest.ContentAuthorEmail)
		state.Active = true
		state.RetiredBy = ""
		state.RetiredAt = nil
		return state, ActionReactivated, nil
	}, "data.record.reactivated", func(row recordRow, state recordState, version int) map[string]any {
		return map[string]any{"datasetId": row.DatasetID, "key": row.Key, "version": version}
	})
}

// simpleRecordAction centralizes submit/review/retire/reactivate: load the
// record and latest version, compute the next state, append a version, update
// the current row, write audit and return the fresh record.
func (s *Service) simpleRecordAction(ctx context.Context, actor Actor, id string,
	build func(tx *sqlx.Tx, row recordRow, latest versionRow, now time.Time) (recordState, string, error),
	auditAction string, auditDetails func(row recordRow, state recordState, version int) map[string]any) (Record, error) {
	var result recordRow
	err := database.WithTx(ctx, s.db, func(tx *sqlx.Tx) error {
		row, err := s.loadRecord(ctx, tx, id, true)
		if err != nil {
			return err
		}
		latest, err := s.loadLatestVersion(ctx, tx, row.ID, true)
		if err != nil {
			return err
		}
		now := s.now()
		state, action, err := build(tx, row, latest, now)
		if err != nil {
			return err
		}
		nextVersion := row.Version + 1
		update := tx.Rebind(`UPDATE reference_records SET key = ?, payload_json = ?, source_id = ?, version = ?,
			review_status = ?, active = ?, submitted_by = ?, submitted_at = ?,
			reviewed_by = ?, reviewed_by_email = ?, reviewed_at = ?, review_note = ?,
			retired_by = ?, retired_at = ?, updated_by = ?, updated_by_email = ?, updated_at = ? WHERE id = ?`)
		if _, err := tx.ExecContext(ctx, update, state.Key, state.PayloadJSON, state.SourceID, nextVersion,
			state.ReviewStatus, state.Active, nullableID(state.SubmittedBy), nullableTime(state.SubmittedAt),
			nullableID(state.ReviewedBy), state.ReviewedByEmail, nullableTime(state.ReviewedAt), state.ReviewNote,
			nullableID(state.RetiredBy), nullableTime(state.RetiredAt), nullableID(actor.UserID), actor.Email, now, row.ID); err != nil {
			return fmt.Errorf("update reference record: %w", err)
		}
		if err := s.insertVersion(ctx, tx, row.ID, nextVersion, action, state, actor, "", now); err != nil {
			return err
		}
		details := auditDetails(row, state, nextVersion)
		if details == nil {
			details = map[string]any{}
		}
		if err := s.recordAudit(ctx, tx, actor, auditAction, "reference_record", row.ID, details); err != nil {
			return err
		}
		result, err = s.loadRecord(ctx, tx, row.ID, false)
		return err
	})
	if err != nil {
		return Record{}, err
	}
	return result.toRecord(), nil
}
