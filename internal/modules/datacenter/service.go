package datacenter

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jmoiron/sqlx"

	"mingli.local/platform/internal/infrastructure/database"
	"mingli.local/platform/internal/infrastructure/ids"
	"mingli.local/platform/internal/modules/audit"
)

// Service implements the reference data center on top of SQLite or PostgreSQL.
type Service struct {
	db     *sqlx.DB
	driver string
}

// NewService builds the reference data center service. driver must be the
// same driver string used by database.Open ("sqlite" or "postgres").
func NewService(db *sqlx.DB, driver string) *Service {
	return &Service{db: db, driver: driver}
}

var sourceCodePattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)

var validSourceKinds = map[string]bool{
	SourceKindDictionary: true, SourceKindClassic: true, SourceKindCalendar: true,
	SourceKindAstronomy: true, SourceKindAstrology: true, SourceKindLibrary: true,
	SourceKindKnowledge: true, SourceKindOther: true,
}

var validAuthorizationStatuses = map[string]bool{
	AuthorizationPending: true, AuthorizationAuthorized: true, AuthorizationRestricted: true,
}

var validReviewStatuses = map[string]bool{
	ReviewDraft: true, ReviewInReview: true, ReviewApproved: true, ReviewRejected: true,
}

var validFieldTypes = map[string]bool{
	"text": true, "textarea": true, "number": true, "select": true, "json": true,
}

func newError(status int, code, message string, details any) *Error {
	return &Error{Status: status, Code: code, Message: message, Details: details}
}

func notFound(message string) *Error {
	return newError(http.StatusNotFound, "not_found", message, nil)
}

func validationError(message string) *Error {
	return newError(http.StatusUnprocessableEntity, "validation_failed", message, nil)
}

func fieldValidationError(errs []FieldError) *Error {
	if len(errs) == 0 {
		return validationError("请求内容不符合校验规则")
	}
	messages := make([]string, 0, len(errs))
	for _, item := range errs {
		message := strings.TrimSpace(item.Message)
		if message == "" {
			message = item.Code
		}
		messages = append(messages, message)
	}
	return newError(http.StatusUnprocessableEntity, "validation_failed",
		strings.Join(messages, "；"), map[string]any{"fieldErrors": errs})
}

func fieldError(field, code, message string) FieldError {
	return FieldError{Field: field, Code: code, Message: message}
}

func validationFailedField(field, code, message string) *Error {
	return fieldValidationError([]FieldError{fieldError(field, code, message)})
}

func (s *Service) now() time.Time { return time.Now().UTC() }

func (s *Service) rebind(q database.Querier, query string) string { return q.Rebind(query) }

func nullableID(value string) any {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	return value
}

func nullableTime(value *time.Time) any {
	if value == nil {
		return nil
	}
	return value.UTC()
}

func (s *Service) recordAudit(ctx context.Context, tx *sqlx.Tx, actor Actor, action, resourceType, resourceID string, details map[string]any) error {
	return audit.Record(ctx, tx, audit.Entry{
		ActorUserID: actor.UserID, ActorEmail: actor.Email, Action: action,
		ResourceType: resourceType, ResourceID: resourceID,
		RequestID: actor.RequestID, IP: actor.IP, Details: details,
	})
}

// ---------------------------------------------------------------- sources

type sourceRow struct {
	ID                  string    `db:"id"`
	Code                string    `db:"code"`
	Name                string    `db:"name"`
	Kind                string    `db:"kind"`
	Publisher           string    `db:"publisher"`
	LicenseName         string    `db:"license_name"`
	LicenseURL          string    `db:"license_url"`
	AuthorizationStatus string    `db:"authorization_status"`
	SourceVersion       string    `db:"source_version"`
	Notes               string    `db:"notes"`
	RecordCount         int       `db:"record_count"`
	CreatedBy           string    `db:"created_by"`
	CreatedByEmail      string    `db:"created_by_email"`
	UpdatedBy           string    `db:"updated_by"`
	UpdatedByEmail      string    `db:"updated_by_email"`
	CreatedAt           time.Time `db:"created_at"`
	UpdatedAt           time.Time `db:"updated_at"`
}

const sourceColumns = `s.id, s.code, s.name, s.kind, s.publisher, s.license_name, s.license_url,
	s.authorization_status, s.source_version, s.notes,
	COALESCE(s.created_by, '') AS created_by, s.created_by_email,
	COALESCE(s.updated_by, '') AS updated_by, s.updated_by_email, s.created_at, s.updated_at,
	(SELECT COUNT(*) FROM reference_records r WHERE r.source_id = s.id) AS record_count`

func (r sourceRow) toSource() Source {
	return Source{
		ID: r.ID, Code: r.Code, Name: r.Name, Kind: r.Kind, Publisher: r.Publisher,
		LicenseName: r.LicenseName, LicenseURL: r.LicenseURL, AuthorizationStatus: r.AuthorizationStatus,
		SourceVersion: r.SourceVersion, Notes: r.Notes, RecordCount: r.RecordCount,
		CreatedBy: r.CreatedBy, CreatedByEmail: r.CreatedByEmail, UpdatedBy: r.UpdatedBy,
		UpdatedByEmail: r.UpdatedByEmail, CreatedAt: r.CreatedAt, UpdatedAt: r.UpdatedAt,
	}
}

type sourceValidation struct {
	Code                string
	Name                string
	Kind                string
	Publisher           string
	LicenseName         string
	LicenseURL          string
	AuthorizationStatus string
	SourceVersion       string
	Notes               string
}

func validateSource(input sourceValidation) (sourceValidation, []FieldError) {
	var errs []FieldError
	input.Code = strings.TrimSpace(input.Code)
	input.Name = strings.TrimSpace(input.Name)
	input.Kind = strings.ToLower(strings.TrimSpace(input.Kind))
	input.Publisher = strings.TrimSpace(input.Publisher)
	input.LicenseName = strings.TrimSpace(input.LicenseName)
	input.LicenseURL = strings.TrimSpace(input.LicenseURL)
	input.AuthorizationStatus = strings.ToLower(strings.TrimSpace(input.AuthorizationStatus))
	input.SourceVersion = strings.TrimSpace(input.SourceVersion)
	input.Notes = strings.TrimSpace(input.Notes)

	if input.Code == "" {
		errs = append(errs, fieldError("code", "missing_required", "来源编码 code 为必填项"))
	} else if len(input.Code) > 64 || !sourceCodePattern.MatchString(input.Code) {
		errs = append(errs, fieldError("code", "invalid_value", "来源编码 code 只能由字母、数字、点、下划线和连字符组成，长度不超过 64，且以字母或数字开头"))
	}
	if input.Name == "" {
		errs = append(errs, fieldError("name", "missing_required", "来源名称 name 为必填项"))
	} else if utf8.RuneCountInString(input.Name) > 120 {
		errs = append(errs, fieldError("name", "invalid_value", "来源名称 name 不能超过 120 个字符"))
	}
	if input.Kind == "" {
		errs = append(errs, fieldError("kind", "missing_required", "来源类型 kind 为必填项"))
	} else if !validSourceKinds[input.Kind] {
		errs = append(errs, fieldError("kind", "invalid_enum", "来源类型 kind 必须为 dictionary、classic、calendar、astronomy、astrology、library、knowledge 或 other"))
	}
	if input.AuthorizationStatus == "" {
		input.AuthorizationStatus = AuthorizationPending
	} else if !validAuthorizationStatuses[input.AuthorizationStatus] {
		errs = append(errs, fieldError("authorizationStatus", "invalid_enum", "授权状态 authorizationStatus 必须为 pending、authorized 或 restricted"))
	}
	// An authorized source must carry at least a named licence and either a
	// licence URL or a written authorization basis in notes. A bare status bit
	// is not enough to unlock record approval.
	if input.AuthorizationStatus == AuthorizationAuthorized {
		if input.LicenseName == "" {
			errs = append(errs, fieldError("licenseName", "missing_required", "授权状态为 authorized 时必须填写许可名称 licenseName"))
		}
		if input.LicenseURL == "" && input.Notes == "" {
			errs = append(errs, fieldError("licenseUrl", "missing_required", "授权状态为 authorized 时必须填写许可链接 licenseUrl，或在 notes 中写明授权依据"))
		}
	}
	if utf8.RuneCountInString(input.Publisher) > 120 {
		errs = append(errs, fieldError("publisher", "invalid_value", "发布者 publisher 不能超过 120 个字符"))
	}
	if utf8.RuneCountInString(input.LicenseName) > 200 {
		errs = append(errs, fieldError("licenseName", "invalid_value", "许可名称 licenseName 不能超过 200 个字符"))
	}
	if utf8.RuneCountInString(input.LicenseURL) > 500 {
		errs = append(errs, fieldError("licenseUrl", "invalid_value", "许可链接 licenseUrl 不能超过 500 个字符"))
	} else if input.LicenseURL != "" {
		parsed, err := url.Parse(input.LicenseURL)
		if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
			errs = append(errs, fieldError("licenseUrl", "invalid_value", "许可链接 licenseUrl 必须为 http 或 https 链接"))
		}
	}
	if utf8.RuneCountInString(input.SourceVersion) > 80 {
		errs = append(errs, fieldError("sourceVersion", "invalid_value", "来源版本 sourceVersion 不能超过 80 个字符"))
	}
	if utf8.RuneCountInString(input.Notes) > 2000 {
		errs = append(errs, fieldError("notes", "invalid_value", "备注 notes 不能超过 2000 个字符"))
	}
	return input, errs
}

// ListSources returns all registered sources ordered by code.
func (s *Service) ListSources(ctx context.Context) ([]Source, error) {
	query := s.db.Rebind(`SELECT ` + sourceColumns + ` FROM data_sources s ORDER BY s.code ASC, s.id ASC`)
	var rows []sourceRow
	if err := s.db.SelectContext(ctx, &rows, query); err != nil {
		return nil, fmt.Errorf("list data sources: %w", err)
	}
	out := make([]Source, 0, len(rows))
	for _, row := range rows {
		out = append(out, row.toSource())
	}
	return out, nil
}

func (s *Service) loadSource(ctx context.Context, q database.Querier, id string, forUpdate bool) (sourceRow, error) {
	query := `SELECT ` + sourceColumns + ` FROM data_sources s WHERE s.id = ?`
	if forUpdate && s.driver == "postgres" {
		query += ` FOR UPDATE OF s`
	}
	var row sourceRow
	if err := q.GetContext(ctx, &row, q.Rebind(query), id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return sourceRow{}, notFound("数据源不存在")
		}
		return sourceRow{}, fmt.Errorf("load data source: %w", err)
	}
	return row, nil
}

// GetSource returns one registered source.
func (s *Service) GetSource(ctx context.Context, id string) (Source, error) {
	row, err := s.loadSource(ctx, s.db, id, false)
	if err != nil {
		return Source{}, err
	}
	return row.toSource(), nil
}

// CreateSource registers a source. Sources are never physically deleted.
func (s *Service) CreateSource(ctx context.Context, actor Actor, input SourceInput) (Source, error) {
	validated, errs := validateSource(sourceValidation{
		Code: input.Code, Name: input.Name, Kind: input.Kind, Publisher: input.Publisher,
		LicenseName: input.LicenseName, LicenseURL: input.LicenseURL,
		AuthorizationStatus: input.AuthorizationStatus, SourceVersion: input.SourceVersion, Notes: input.Notes,
	})
	if len(errs) > 0 {
		return Source{}, fieldValidationError(errs)
	}
	id := ids.New()
	now := s.now()
	err := database.WithTx(ctx, s.db, func(tx *sqlx.Tx) error {
		var existing int
		if err := tx.GetContext(ctx, &existing, tx.Rebind(`SELECT COUNT(*) FROM data_sources WHERE code = ?`), validated.Code); err != nil {
			return fmt.Errorf("check source code: %w", err)
		}
		if existing > 0 {
			return newError(http.StatusConflict, "source_exists", "来源编码已存在", map[string]any{"code": validated.Code})
		}
		insert := tx.Rebind(`INSERT INTO data_sources
			(id, code, name, kind, publisher, license_name, license_url, authorization_status, source_version, notes,
			 created_by, created_by_email, updated_by, updated_by_email, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`)
		if _, err := tx.ExecContext(ctx, insert, id, validated.Code, validated.Name, validated.Kind,
			validated.Publisher, validated.LicenseName, validated.LicenseURL, validated.AuthorizationStatus,
			validated.SourceVersion, validated.Notes, nullableID(actor.UserID), actor.Email,
			nullableID(actor.UserID), actor.Email, now, now); err != nil {
			return fmt.Errorf("insert data source: %w", err)
		}
		return s.recordAudit(ctx, tx, actor, "source.created", "data_source", id, map[string]any{
			"code": validated.Code, "name": validated.Name, "kind": validated.Kind,
			"authorizationStatus": validated.AuthorizationStatus,
		})
	})
	if err != nil {
		return Source{}, err
	}
	return s.GetSource(ctx, id)
}

// UpdateSource updates editable source metadata. The code is immutable. A
// source can be restricted or retired from use by changing its authorization
// status; it is never physically removed.
func (s *Service) UpdateSource(ctx context.Context, actor Actor, id string, patch SourcePatch) (Source, error) {
	var updated Source
	err := database.WithTx(ctx, s.db, func(tx *sqlx.Tx) error {
		row, err := s.loadSource(ctx, tx, id, true)
		if err != nil {
			return err
		}
		if patch.Code != nil && strings.TrimSpace(*patch.Code) != row.Code {
			return fieldValidationError([]FieldError{fieldError("code", "invalid_value", "来源编码 code 不可修改")})
		}
		next := sourceValidation{
			Code: row.Code, Name: row.Name, Kind: row.Kind, Publisher: row.Publisher,
			LicenseName: row.LicenseName, LicenseURL: row.LicenseURL,
			AuthorizationStatus: row.AuthorizationStatus, SourceVersion: row.SourceVersion, Notes: row.Notes,
		}
		var changed []string
		if patch.Name != nil {
			next.Name = *patch.Name
			changed = append(changed, "name")
		}
		if patch.Kind != nil {
			next.Kind = *patch.Kind
			changed = append(changed, "kind")
		}
		if patch.Publisher != nil {
			next.Publisher = *patch.Publisher
			changed = append(changed, "publisher")
		}
		if patch.LicenseName != nil {
			next.LicenseName = *patch.LicenseName
			changed = append(changed, "licenseName")
		}
		if patch.LicenseURL != nil {
			next.LicenseURL = *patch.LicenseURL
			changed = append(changed, "licenseUrl")
		}
		if patch.AuthorizationStatus != nil {
			next.AuthorizationStatus = *patch.AuthorizationStatus
			changed = append(changed, "authorizationStatus")
		}
		if patch.SourceVersion != nil {
			next.SourceVersion = *patch.SourceVersion
			changed = append(changed, "sourceVersion")
		}
		if patch.Notes != nil {
			next.Notes = *patch.Notes
			changed = append(changed, "notes")
		}
		if len(changed) == 0 {
			updated = row.toSource()
			return nil
		}
		validated, errs := validateSource(next)
		if len(errs) > 0 {
			return fieldValidationError(errs)
		}
		actuallyChanged := changed[:0]
		if validated.Name != row.Name {
			actuallyChanged = append(actuallyChanged, "name")
		}
		if validated.Kind != row.Kind {
			actuallyChanged = append(actuallyChanged, "kind")
		}
		if validated.Publisher != row.Publisher {
			actuallyChanged = append(actuallyChanged, "publisher")
		}
		if validated.LicenseName != row.LicenseName {
			actuallyChanged = append(actuallyChanged, "licenseName")
		}
		if validated.LicenseURL != row.LicenseURL {
			actuallyChanged = append(actuallyChanged, "licenseUrl")
		}
		if validated.AuthorizationStatus != row.AuthorizationStatus {
			actuallyChanged = append(actuallyChanged, "authorizationStatus")
		}
		if validated.SourceVersion != row.SourceVersion {
			actuallyChanged = append(actuallyChanged, "sourceVersion")
		}
		if validated.Notes != row.Notes {
			actuallyChanged = append(actuallyChanged, "notes")
		}
		if len(actuallyChanged) == 0 {
			updated = row.toSource()
			return nil
		}
		now := s.now()
		update := tx.Rebind(`UPDATE data_sources SET name = ?, kind = ?, publisher = ?, license_name = ?, license_url = ?,
			authorization_status = ?, source_version = ?, notes = ?, updated_by = ?, updated_by_email = ?, updated_at = ?
			WHERE id = ?`)
		if _, err := tx.ExecContext(ctx, update, validated.Name, validated.Kind, validated.Publisher,
			validated.LicenseName, validated.LicenseURL, validated.AuthorizationStatus, validated.SourceVersion,
			validated.Notes, nullableID(actor.UserID), actor.Email, now, id); err != nil {
			return fmt.Errorf("update data source: %w", err)
		}
		if err := s.recordAudit(ctx, tx, actor, "source.updated", "data_source", id, map[string]any{
			"code": row.Code, "changedFields": actuallyChanged,
			"authorizationStatus": validated.AuthorizationStatus,
		}); err != nil {
			return err
		}
		reloaded, err := s.loadSource(ctx, tx, id, false)
		if err != nil {
			return err
		}
		updated = reloaded.toSource()
		return nil
	})
	if err != nil {
		return Source{}, err
	}
	return updated, nil
}

// DeleteSource intentionally never deletes a source. Sources referenced by any
// record or import batch return 409 source_in_use; unreferenced sources return
// 409 source_retention_required because source/authorization evidence must be
// retained. Callers should change authorizationStatus instead.
func (s *Service) DeleteSource(ctx context.Context, actor Actor, id string) error {
	return database.WithTx(ctx, s.db, func(tx *sqlx.Tx) error {
		if _, err := s.loadSource(ctx, tx, id, true); err != nil {
			return err
		}
		var recordCount, batchCount int
		if err := tx.GetContext(ctx, &recordCount, tx.Rebind(`SELECT COUNT(*) FROM reference_records WHERE source_id = ?`), id); err != nil {
			return fmt.Errorf("count source records: %w", err)
		}
		if err := tx.GetContext(ctx, &batchCount, tx.Rebind(`SELECT COUNT(*) FROM reference_import_batches WHERE source_id = ?`), id); err != nil {
			return fmt.Errorf("count source import batches: %w", err)
		}
		if recordCount > 0 || batchCount > 0 {
			return newError(http.StatusConflict, "source_in_use", "数据源已被资料记录或导入批次引用，不能删除；可将授权状态改为 restricted",
				map[string]any{"recordCount": recordCount, "importBatchCount": batchCount})
		}
		return newError(http.StatusConflict, "source_retention_required", "来源与授权登记不物理删除，请通过授权状态登记停用或限制使用",
			map[string]any{"sourceId": id})
	})
}

// ---------------------------------------------------------------- datasets

type datasetRow struct {
	Key               string    `db:"key"`
	Name              string    `db:"name"`
	Description       string    `db:"description"`
	SchemaVersion     string    `db:"schema_version"`
	FieldsJSON        string    `db:"fields_json"`
	SortOrder         int       `db:"sort_order"`
	CreatedAt         time.Time `db:"created_at"`
	UpdatedAt         time.Time `db:"updated_at"`
	RecordCount       int       `db:"record_count"`
	ActiveRecordCount int       `db:"active_record_count"`
}

const datasetColumns = `d.key, d.name, d.description, d.schema_version, d.fields_json, d.sort_order,
	d.created_at, d.updated_at,
	(SELECT COUNT(*) FROM reference_records r WHERE r.dataset_id = d.key) AS record_count,
	(SELECT COUNT(*) FROM reference_records r WHERE r.dataset_id = d.key AND r.active = ?) AS active_record_count`

func decodeFields(datasetKey, fieldsJSON string) ([]FieldSchema, error) {
	var fields []FieldSchema
	if err := json.Unmarshal([]byte(fieldsJSON), &fields); err != nil {
		return nil, fmt.Errorf("decode schema of dataset %s: %w", datasetKey, err)
	}
	if len(fields) == 0 {
		return nil, fmt.Errorf("dataset %s has no field schema", datasetKey)
	}
	seen := map[string]bool{}
	for i := range fields {
		if fields[i].Options == nil {
			fields[i].Options = []FieldOption{}
		}
		if fields[i].Key == "" || fields[i].Key == "key" || fields[i].Key == "sourceId" {
			return nil, fmt.Errorf("dataset %s has an invalid field key %q", datasetKey, fields[i].Key)
		}
		if seen[fields[i].Key] {
			return nil, fmt.Errorf("dataset %s has duplicate field key %q", datasetKey, fields[i].Key)
		}
		seen[fields[i].Key] = true
		if !validFieldTypes[fields[i].Type] {
			return nil, fmt.Errorf("dataset %s field %s has unsupported type %q", datasetKey, fields[i].Key, fields[i].Type)
		}
	}
	return fields, nil
}

func (r datasetRow) toDataset(fields []FieldSchema) Dataset {
	return Dataset{
		Key: r.Key, Name: r.Name, Description: r.Description, SchemaVersion: r.SchemaVersion,
		Fields: fields, RecordCount: r.RecordCount, ActiveRecordCount: r.ActiveRecordCount,
		SortOrder: r.SortOrder, CreatedAt: r.CreatedAt, UpdatedAt: r.UpdatedAt,
	}
}

func (s *Service) loadDataset(ctx context.Context, q database.Querier, key string) (datasetRow, []FieldSchema, error) {
	query := q.Rebind(`SELECT ` + datasetColumns + ` FROM reference_datasets d WHERE d.key = ?`)
	var row datasetRow
	if err := q.GetContext(ctx, &row, query, true, key); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return datasetRow{}, nil, notFound("数据集不存在")
		}
		return datasetRow{}, nil, fmt.Errorf("load dataset: %w", err)
	}
	fields, err := decodeFields(row.Key, row.FieldsJSON)
	if err != nil {
		return datasetRow{}, nil, err
	}
	return row, fields, nil
}

// ListDatasets returns the seeded datasets in display order.
func (s *Service) ListDatasets(ctx context.Context) ([]Dataset, error) {
	query := s.db.Rebind(`SELECT ` + datasetColumns + ` FROM reference_datasets d ORDER BY d.sort_order ASC, d.key ASC`)
	var rows []datasetRow
	if err := s.db.SelectContext(ctx, &rows, query, true); err != nil {
		return nil, fmt.Errorf("list datasets: %w", err)
	}
	out := make([]Dataset, 0, len(rows))
	for _, row := range rows {
		fields, err := decodeFields(row.Key, row.FieldsJSON)
		if err != nil {
			return nil, err
		}
		out = append(out, row.toDataset(fields))
	}
	return out, nil
}

// GetDataset returns one dataset with its field schema.
func (s *Service) GetDataset(ctx context.Context, key string) (Dataset, error) {
	row, fields, err := s.loadDataset(ctx, s.db, key)
	if err != nil {
		return Dataset{}, err
	}
	return row.toDataset(fields), nil
}

// ---------------------------------------------------------------- utilities
