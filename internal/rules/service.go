// Package rules owns the R1 rule/algorithm version center: read-only algorithm
// baselines, versioned rule parameters with immutable published history, the
// review/publish gate backed by golden validation runs, and impact analysis.
//
// Algorithm logic is code-owned. The admin surface may only manage JSON
// parameters, versions and lifecycle states; arbitrary scripts are never
// accepted or executed.
package rules

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jmoiron/sqlx"

	"mingli.local/platform/internal/infrastructure/database"
	"mingli.local/platform/internal/infrastructure/ids"
	"mingli.local/platform/internal/modules/audit"
)

const (
	// MaxParamsBytes is the serialized size limit of rule params (16KB).
	MaxParamsBytes = 16 * 1024

	maxRuleKeyRunes     = 80
	maxNameRunes        = 120
	maxVersionRunes     = 32
	maxScopeRunes       = 200
	maxDescriptionRunes = 2000
	maxChangeNoteRunes  = 1000
	maxReviewNoteRunes  = 1000
	maxRetireNoteRunes  = 500
	maxDataRefs         = 50
	maxAffectedFields   = 100
	maxListElementRunes = 100
	maxListQueryRunes   = 100
	maxVersionComponent = 999999999
	defaultPageLimit    = 50
)

var (
	// ErrNotFound is returned when a rule version does not exist.
	ErrNotFound = errors.New("rule version not found")

	ruleKeyPattern = regexp.MustCompile(`^[a-z][a-z0-9_-]*(\.[a-z0-9][a-z0-9_-]*)*$`)
	versionPattern = regexp.MustCompile(`^(0|[1-9][0-9]{0,8})\.(0|[1-9][0-9]{0,8})\.(0|[1-9][0-9]{0,8})$`)
)

// Error kinds are mapped to HTTP statuses by the API layer:
// ValidationError -> 422 validation_failed, ConflictError -> 409 conflict,
// ForbiddenError -> 403 forbidden, ValidationRequiredError -> 409
// validation_required (with details).
type ValidationError struct{ Message string }

func (e *ValidationError) Error() string { return e.Message }

type ConflictError struct{ Message string }

func (e *ConflictError) Error() string { return e.Message }

type ForbiddenError struct{ Message string }

func (e *ForbiddenError) Error() string { return e.Message }

// ValidationRequiredError blocks publication when there is no passing
// validation run newer than the rule's submission.
type ValidationRequiredError struct {
	Category         string
	AlgorithmVersion string
	Reason           string // missing | failed | stale
	Message          string
	SubmittedAt      time.Time
	LatestRunID      string
	LatestRunStatus  string
	LatestRunAt      *time.Time
}

func (e *ValidationRequiredError) Error() string { return e.Message }

func validation(format string, args ...any) error {
	return &ValidationError{Message: fmt.Sprintf(format, args...)}
}

func conflict(format string, args ...any) error {
	return &ConflictError{Message: fmt.Sprintf(format, args...)}
}

// Actor identifies the administrator performing a rule operation.
type Actor struct {
	UserID    string
	Email     string
	RequestID string
	IP        string
}

// Service owns rule version persistence and lifecycle transitions.
type Service struct {
	db *sqlx.DB
}

// NewService registers the code-owned algorithm projections idempotently and
// returns the rule service. Administrative rule baselines are seeded separately
// by EnsureBaselineRules at API startup. Migrations must have been applied
// first.
func NewService(ctx context.Context, db *sqlx.DB) (*Service, error) {
	service := &Service{db: db}
	if err := service.EnsureAlgorithms(ctx); err != nil {
		return nil, err
	}
	return service, nil
}

// EnsureAlgorithms projects the compiled catalog into algorithm_versions. It is
// idempotent: rows are keyed by code and refreshed from code constants, always
// created by "system" and always published. No admin endpoint can mutate this
// table.
func (s *Service) EnsureAlgorithms(ctx context.Context) error {
	now := Now()
	err := database.WithTx(ctx, s.db, func(tx *sqlx.Tx) error {
		for _, algorithm := range Catalog() {
			query := tx.Rebind(`INSERT INTO algorithm_versions
				(code, module, version, name, description, source_ref, dependency, rule_key, status, created_by, created_at, updated_at)
				VALUES (?, ?, ?, ?, ?, ?, ?, ?, 'published', 'system', ?, ?)
				ON CONFLICT(code) DO UPDATE SET
					module = excluded.module,
					version = excluded.version,
					name = excluded.name,
					description = excluded.description,
					source_ref = excluded.source_ref,
					dependency = excluded.dependency,
					rule_key = excluded.rule_key,
					status = 'published',
					updated_at = excluded.updated_at`)
			if _, err := tx.ExecContext(ctx, query, algorithm.Code, algorithm.Module, algorithm.Version,
				algorithm.Name, algorithm.Description, algorithm.SourceRef, algorithm.Dependency,
				algorithm.RuleKey, now, now); err != nil {
				return fmt.Errorf("ensure algorithm version %s: %w", algorithm.Code, err)
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	return nil
}

// EnsureBaselineRules registers code-owned published rule rows for rule keys
// that have no versions yet. Existing rule history for a key is never altered;
// this keeps fresh deployments immediately coherent with the compiled engine
// baselines while preserving any custom version already created by operators.
// Both SQLite and PostgreSQL support ON CONFLICT DO NOTHING, which also makes
// concurrent API startup safe.
func (s *Service) EnsureBaselineRules(ctx context.Context) error {
	for _, def := range BaselineRules() {
		paramsJSON, err := json.Marshal(def.Params)
		if err != nil {
			return fmt.Errorf("encode baseline rule params %s: %w", def.RuleKey, err)
		}
		now := Now()
		err = database.WithTx(ctx, s.db, func(tx *sqlx.Tx) error {
			id := ids.New()
			insert := tx.Rebind(`INSERT INTO rule_versions
				(id, rule_key, name, module, version, algorithm_version, scope, description, params_json,
				 data_refs_json, affected_fields_json, status, change_note, based_on_id,
				 created_by, created_by_email, created_at, updated_at,
				 published_by, published_by_email, published_at)
				SELECT ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 'published', ?, NULL,
					'system', 'system', ?, ?, 'system', 'system', ?
				WHERE NOT EXISTS (SELECT 1 FROM rule_versions WHERE rule_key = ?)
				ON CONFLICT DO NOTHING`)
			result, err := tx.ExecContext(ctx, insert, id, def.RuleKey, def.Name, def.Module, def.Version,
				def.AlgorithmVersion, def.Scope, def.Description, string(paramsJSON),
				encodeStringList(def.DataRefs), encodeStringList(def.AffectedFields), def.ChangeNote,
				now, now, now, def.RuleKey)
			if err != nil {
				return fmt.Errorf("insert baseline rule %s: %w", def.RuleKey, err)
			}
			affected, err := result.RowsAffected()
			if err != nil {
				return fmt.Errorf("check baseline rule insert %s: %w", def.RuleKey, err)
			}
			if affected == 0 {
				return nil
			}
			return audit.Record(ctx, tx, audit.Entry{
				ActorEmail: "system", Action: "rule.created", CreatedAt: now,
				ResourceType: "rule_version", ResourceID: id,
				Details: map[string]any{
					"ruleKey": def.RuleKey, "module": def.Module, "version": def.Version,
					"algorithmVersion": def.AlgorithmVersion, "status": StatusPublished, "baseline": true,
				},
			})
		})
		if err != nil {
			return err
		}
	}
	return nil
}

// ListAlgorithms returns the published, code-owned algorithm baselines.
func (s *Service) ListAlgorithms(ctx context.Context) ([]Algorithm, error) {
	query := s.db.Rebind(`SELECT code, module, version, name, description, source_ref, dependency, rule_key,
		status, created_by, created_at, updated_at FROM algorithm_versions ORDER BY code`)
	var algorithms []Algorithm
	if err := s.db.SelectContext(ctx, &algorithms, query); err != nil {
		return nil, fmt.Errorf("list algorithm versions: %w", err)
	}
	// The projection table has no capability column; runtime capability is
	// derived from the compiled catalog so operators can see whether published
	// params actually affect calculations.
	consumed := make(map[string]bool, len(Catalog()))
	for _, compiled := range Catalog() {
		consumed[compiled.Code+"\x00"+compiled.Version] = compiled.ParametersConsumed
	}
	for index := range algorithms {
		algorithms[index].ParametersConsumed = consumed[algorithms[index].Code+"\x00"+algorithms[index].Version]
	}
	if algorithms == nil {
		algorithms = []Algorithm{}
	}
	return algorithms, nil
}

// RuleVersion is the API/storage view of one versioned rule configuration.
// Published and retired rows are historical and are never edited.
type RuleVersion struct {
	ID               string         `json:"id"`
	RuleKey          string         `json:"ruleKey"`
	Name             string         `json:"name"`
	Module           string         `json:"module"`
	Version          string         `json:"version"`
	AlgorithmVersion string         `json:"algorithmVersion"`
	Scope            string         `json:"scope"`
	Description      string         `json:"description"`
	Params           map[string]any `json:"params"`
	DataRefs         []string       `json:"dataRefs"`
	AffectedFields   []string       `json:"affectedFields"`
	Status           string         `json:"status"`
	ChangeNote       string         `json:"changeNote"`
	BasedOnID        *string        `json:"basedOnId"`

	CreatedBy        string     `json:"createdBy"`
	CreatedByEmail   string     `json:"createdByEmail"`
	CreatedAt        time.Time  `json:"createdAt"`
	UpdatedAt        time.Time  `json:"updatedAt"`
	SubmittedBy      *string    `json:"submittedBy"`
	SubmittedByEmail string     `json:"submittedByEmail"`
	SubmittedAt      *time.Time `json:"submittedAt"`
	ReviewedBy       *string    `json:"reviewedBy"`
	ReviewedByEmail  string     `json:"reviewedByEmail"`
	ReviewedAt       *time.Time `json:"reviewedAt"`
	ReviewNote       string     `json:"reviewNote"`
	PublishedBy      *string    `json:"publishedBy"`
	PublishedByEmail string     `json:"publishedByEmail"`
	PublishedAt      *time.Time `json:"publishedAt"`
	RetiredBy        *string    `json:"retiredBy"`
	RetiredByEmail   string     `json:"retiredByEmail"`
	RetiredAt        *time.Time `json:"retiredAt"`
	RetireNote       string     `json:"retireNote"`
}

type ruleRecord struct {
	ID                 string         `db:"id"`
	RuleKey            string         `db:"rule_key"`
	Name               string         `db:"name"`
	Module             string         `db:"module"`
	Version            string         `db:"version"`
	AlgorithmVersion   string         `db:"algorithm_version"`
	Scope              string         `db:"scope"`
	Description        string         `db:"description"`
	ParamsJSON         string         `db:"params_json"`
	DataRefsJSON       string         `db:"data_refs_json"`
	AffectedFieldsJSON string         `db:"affected_fields_json"`
	Status             string         `db:"status"`
	ChangeNote         string         `db:"change_note"`
	BasedOnID          sql.NullString `db:"based_on_id"`
	CreatedBy          string         `db:"created_by"`
	CreatedByEmail     string         `db:"created_by_email"`
	CreatedAt          time.Time      `db:"created_at"`
	UpdatedAt          time.Time      `db:"updated_at"`
	SubmittedBy        sql.NullString `db:"submitted_by"`
	SubmittedByEmail   string         `db:"submitted_by_email"`
	SubmittedAt        sql.NullTime   `db:"submitted_at"`
	ReviewedBy         sql.NullString `db:"reviewed_by"`
	ReviewedByEmail    string         `db:"reviewed_by_email"`
	ReviewedAt         sql.NullTime   `db:"reviewed_at"`
	ReviewNote         string         `db:"review_note"`
	PublishedBy        sql.NullString `db:"published_by"`
	PublishedByEmail   string         `db:"published_by_email"`
	PublishedAt        sql.NullTime   `db:"published_at"`
	RetiredBy          sql.NullString `db:"retired_by"`
	RetiredByEmail     string         `db:"retired_by_email"`
	RetiredAt          sql.NullTime   `db:"retired_at"`
	RetireNote         string         `db:"retire_note"`
}

const ruleColumns = `id, rule_key, name, module, version, algorithm_version, scope, description,
	params_json, data_refs_json, affected_fields_json, status, change_note, based_on_id,
	created_by, created_by_email, created_at, updated_at,
	submitted_by, submitted_by_email, submitted_at,
	reviewed_by, reviewed_by_email, reviewed_at, review_note,
	published_by, published_by_email, published_at,
	retired_by, retired_by_email, retired_at, retire_note`

// RuleDraftInput is the create payload. Params holds raw JSON so the service can
// enforce "JSON object only" instead of silently accepting any value.
type RuleDraftInput struct {
	RuleKey          string
	Name             string
	Module           string
	Version          string
	AlgorithmVersion string
	Scope            string
	Description      string
	Params           json.RawMessage
	DataRefs         []string
	AffectedFields   []string
	ChangeNote       string
}

// RulePatch is a partial update. Nil pointers and empty Params mean "unchanged".
type RulePatch struct {
	RuleKey          *string
	Name             *string
	Module           *string
	Version          *string
	AlgorithmVersion *string
	Scope            *string
	Description      *string
	Params           json.RawMessage
	DataRefs         *[]string
	AffectedFields   *[]string
	ChangeNote       *string
}

// ListFilter selects rule versions for the paginated list.
type ListFilter struct {
	Module string
	Status string
	Query  string
	// RuleKey restricts the list to one rule key (all versions of a rule
	// family), used for version comparison and exact lookups.
	RuleKey string
	Limit   int
	Offset  int
}

type ruleFields struct {
	RuleKey          string
	Name             string
	Module           string
	Version          string
	AlgorithmVersion string
	Scope            string
	Description      string
	ParamsJSON       string
	DataRefs         []string
	AffectedFields   []string
	ChangeNote       string
}

func cleanText(value string, maxRunes int, label string) (string, error) {
	value = strings.TrimSpace(value)
	if !utf8.ValidString(value) {
		return "", validation("%s 包含无效字符", label)
	}
	if utf8.RuneCountInString(value) > maxRunes {
		return "", validation("%s 不能超过 %d 个字符", label, maxRunes)
	}
	return value, nil
}

func validateRuleKey(value string) error {
	if value == "" {
		return validation("ruleKey 不能为空")
	}
	if len([]rune(value)) > maxRuleKeyRunes {
		return validation("ruleKey 不能超过 %d 个字符", maxRuleKeyRunes)
	}
	if !ruleKeyPattern.MatchString(value) {
		return validation("ruleKey 必须为小写标识（如 sample.formula），以字母开头，仅含小写字母、数字、点、下划线或连字符")
	}
	return nil
}

func validateVersion(value string) error {
	if value == "" {
		return validation("version 不能为空")
	}
	if len(value) > maxVersionRunes || !versionPattern.MatchString(value) {
		return validation("version 必须为 x.y.z 形式的语义化版本号（各段为非负整数且不含前导零）")
	}
	return nil
}

// canonicalParams accepts only a single JSON object and returns its compact
// canonical encoding. A JSON array, string, number or null is rejected.
// HTML escaping is disabled so the size check matches ordinary compact JSON
// (the same form the admin form produces).
func canonicalParams(raw json.RawMessage) (string, error) {
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" {
		return "", validation("params 必须是 JSON 对象")
	}
	if trimmed[0] != '{' {
		return "", validation("params 必须是 JSON 对象（不能是数组、字符串、数字或 null）")
	}
	decoder := json.NewDecoder(strings.NewReader(trimmed))
	decoder.UseNumber()
	var object map[string]any
	if err := decoder.Decode(&object); err != nil {
		return "", validation("params 必须是合法的 JSON 对象")
	}
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		return "", validation("params 必须是单个 JSON 对象")
	}
	if object == nil {
		object = map[string]any{}
	}
	var buffer bytes.Buffer
	encoder := json.NewEncoder(&buffer)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(object); err != nil {
		return "", validation("params 无法序列化")
	}
	encoded := bytes.TrimRight(buffer.Bytes(), "\n")
	if len(encoded) > MaxParamsBytes {
		return "", validation("params 序列化后不能超过 16KB")
	}
	return string(encoded), nil
}

func encodeStringList(items []string) string {
	if items == nil {
		items = []string{}
	}
	encoded, err := json.Marshal(items)
	if err != nil {
		return "[]"
	}
	return string(encoded)
}

func decodeStringList(raw string) []string {
	items := []string{}
	if err := json.Unmarshal([]byte(raw), &items); err != nil {
		return []string{}
	}
	if items == nil {
		items = []string{}
	}
	return items
}

func normalizeStringList(items []string, label string, maxItems int) ([]string, error) {
	if len(items) > maxItems {
		return nil, validation("%s 最多包含 %d 个元素", label, maxItems)
	}
	out := make([]string, 0, len(items))
	seen := map[string]bool{}
	for _, item := range items {
		item = strings.TrimSpace(item)
		if item == "" {
			return nil, validation("%s 的元素不能为空", label)
		}
		if !utf8.ValidString(item) {
			return nil, validation("%s 的元素包含无效字符", label)
		}
		if utf8.RuneCountInString(item) > maxListElementRunes {
			return nil, validation("%s 的单个元素不能超过 %d 个字符", label, maxListElementRunes)
		}
		if seen[item] {
			continue
		}
		seen[item] = true
		out = append(out, item)
	}
	return out, nil
}

// normalizeRuleInput validates every field of a draft and binds it to the
// code-owned algorithm catalog.
func normalizeRuleInput(in RuleDraftInput) (ruleFields, error) {
	out := ruleFields{}
	out.RuleKey = strings.TrimSpace(in.RuleKey)
	if err := validateRuleKey(out.RuleKey); err != nil {
		return ruleFields{}, err
	}
	name, err := cleanText(in.Name, maxNameRunes, "name")
	if err != nil {
		return ruleFields{}, err
	}
	if name == "" {
		return ruleFields{}, validation("name 不能为空")
	}
	out.Name = name
	out.Module = NormalizeModule(in.Module)
	algorithm, ok := AlgorithmByModule(out.Module)
	if !ok {
		return ruleFields{}, validation("module 必须为代码算法清单中的模块：calendar、sample")
	}
	out.Version = strings.TrimSpace(in.Version)
	if err := validateVersion(out.Version); err != nil {
		return ruleFields{}, err
	}
	out.AlgorithmVersion = strings.TrimSpace(in.AlgorithmVersion)
	if out.AlgorithmVersion == "" {
		return ruleFields{}, validation("algorithmVersion 不能为空")
	}
	if out.AlgorithmVersion != algorithm.Version {
		return ruleFields{}, validation("algorithmVersion 必须与 module %s 的当前代码算法版本 %s 匹配", out.Module, algorithm.Version)
	}
	if out.Scope, err = cleanText(in.Scope, maxScopeRunes, "scope"); err != nil {
		return ruleFields{}, err
	}
	if out.Description, err = cleanText(in.Description, maxDescriptionRunes, "description"); err != nil {
		return ruleFields{}, err
	}
	if out.ChangeNote, err = cleanText(in.ChangeNote, maxChangeNoteRunes, "changeNote"); err != nil {
		return ruleFields{}, err
	}
	if len(in.Params) == 0 {
		out.ParamsJSON = "{}"
	} else {
		paramsJSON, err := canonicalParams(in.Params)
		if err != nil {
			return ruleFields{}, err
		}
		out.ParamsJSON = paramsJSON
	}
	if out.DataRefs, err = normalizeStringList(in.DataRefs, "dataRefs", maxDataRefs); err != nil {
		return ruleFields{}, err
	}
	if out.AffectedFields, err = normalizeStringList(in.AffectedFields, "affectedFields", maxAffectedFields); err != nil {
		return ruleFields{}, err
	}
	return out, nil
}

func decodeRuleRecord(rec ruleRecord) (RuleVersion, error) {
	params := map[string]any{}
	if err := json.Unmarshal([]byte(rec.ParamsJSON), &params); err != nil {
		return RuleVersion{}, fmt.Errorf("decode rule params: %w", err)
	}
	if params == nil {
		params = map[string]any{}
	}
	rule := RuleVersion{
		ID: rec.ID, RuleKey: rec.RuleKey, Name: rec.Name, Module: rec.Module, Version: rec.Version,
		AlgorithmVersion: rec.AlgorithmVersion, Scope: rec.Scope, Description: rec.Description,
		Params: params, DataRefs: decodeStringList(rec.DataRefsJSON),
		AffectedFields: decodeStringList(rec.AffectedFieldsJSON),
		Status:         rec.Status, ChangeNote: rec.ChangeNote, BasedOnID: nullString(rec.BasedOnID),
		CreatedBy: rec.CreatedBy, CreatedByEmail: rec.CreatedByEmail, CreatedAt: rec.CreatedAt, UpdatedAt: rec.UpdatedAt,
		SubmittedBy: nullString(rec.SubmittedBy), SubmittedByEmail: rec.SubmittedByEmail, SubmittedAt: nullTime(rec.SubmittedAt),
		ReviewedBy: nullString(rec.ReviewedBy), ReviewedByEmail: rec.ReviewedByEmail, ReviewedAt: nullTime(rec.ReviewedAt),
		ReviewNote:  rec.ReviewNote,
		PublishedBy: nullString(rec.PublishedBy), PublishedByEmail: rec.PublishedByEmail, PublishedAt: nullTime(rec.PublishedAt),
		RetiredBy: nullString(rec.RetiredBy), RetiredByEmail: rec.RetiredByEmail, RetiredAt: nullTime(rec.RetiredAt),
		RetireNote: rec.RetireNote,
	}
	return rule, nil
}

func nullString(value sql.NullString) *string {
	if !value.Valid {
		return nil
	}
	out := value.String
	return &out
}

func nullTime(value sql.NullTime) *time.Time {
	if !value.Valid {
		return nil
	}
	out := value.Time
	return &out
}

func isUniqueViolation(err error) bool {
	if err == nil {
		return false
	}
	message := strings.ToLower(err.Error())
	return strings.Contains(message, "unique") || strings.Contains(message, "duplicate key")
}

func loadRuleRecord(ctx context.Context, q database.Querier, id string) (ruleRecord, error) {
	var rec ruleRecord
	query := q.Rebind(`SELECT ` + ruleColumns + ` FROM rule_versions WHERE id = ?`)
	if err := q.GetContext(ctx, &rec, query, id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ruleRecord{}, ErrNotFound
		}
		return ruleRecord{}, fmt.Errorf("load rule version: %w", err)
	}
	return rec, nil
}

// lockRuleKey serializes lifecycle transitions for one ruleKey on PostgreSQL by
// locking every version row of that key in a consistent order. SQLite uses a
// single writer connection, so transactions are already serialized there.
func (s *Service) lockRuleKey(ctx context.Context, tx *sqlx.Tx, ruleKey string) error {
	if s.db.DriverName() != "pgx" && s.db.DriverName() != "postgres" {
		return nil
	}
	var rowIDs []string
	query := tx.Rebind(`SELECT id FROM rule_versions WHERE rule_key = ? ORDER BY id FOR UPDATE`)
	if err := tx.SelectContext(ctx, &rowIDs, query, ruleKey); err != nil {
		return fmt.Errorf("lock rule versions for %s: %w", ruleKey, err)
	}
	return nil
}

// lockAndLoad loads a rule, acquires the ruleKey-wide lock and re-reads the row
// so transitions see the latest committed state.
func (s *Service) lockAndLoad(ctx context.Context, tx *sqlx.Tx, id string) (ruleRecord, error) {
	rec, err := loadRuleRecord(ctx, tx, id)
	if err != nil {
		return ruleRecord{}, err
	}
	if err := s.lockRuleKey(ctx, tx, rec.RuleKey); err != nil {
		return ruleRecord{}, err
	}
	return loadRuleRecord(ctx, tx, id)
}

func ensureVersionFree(ctx context.Context, q database.Querier, ruleKey, version, excludeID string) error {
	query := `SELECT id FROM rule_versions WHERE rule_key = ? AND version = ?`
	args := []any{ruleKey, version}
	if excludeID != "" {
		query += ` AND id <> ?`
		args = append(args, excludeID)
	}
	var existing string
	if err := q.GetContext(ctx, &existing, q.Rebind(query), args...); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		return fmt.Errorf("check rule version uniqueness: %w", err)
	}
	return conflict("规则版本 %s@%s 已存在", ruleKey, version)
}

// GetRule returns one rule version regardless of status.
func (s *Service) GetRule(ctx context.Context, id string) (RuleVersion, error) {
	rec, err := loadRuleRecord(ctx, s.db, id)
	if err != nil {
		return RuleVersion{}, err
	}
	return decodeRuleRecord(rec)
}

// ListRules pages rule versions, newest first, with optional filters.
func (s *Service) ListRules(ctx context.Context, filter ListFilter) ([]RuleVersion, int, error) {
	if filter.Limit == 0 {
		filter.Limit = defaultPageLimit
	}
	if filter.Limit < 1 || filter.Limit > 100 || filter.Offset < 0 {
		return nil, 0, validation("分页参数超出范围")
	}
	where := make([]string, 0, 4)
	args := make([]any, 0, 8)
	if module := NormalizeModule(filter.Module); module != "" {
		if !validModule(module) {
			return nil, 0, validation("module 必须为代码算法清单中的模块：calendar、sample")
		}
		where = append(where, "module = ?")
		args = append(args, module)
	}
	if status := strings.ToLower(strings.TrimSpace(filter.Status)); status != "" {
		if !validStatus(status) {
			return nil, 0, validation("status 必须为 draft、in_review、published、rejected 或 retired")
		}
		where = append(where, "status = ?")
		args = append(args, status)
	}
	if ruleKey := strings.ToLower(strings.TrimSpace(filter.RuleKey)); ruleKey != "" {
		if err := validateRuleKey(ruleKey); err != nil {
			return nil, 0, err
		}
		where = append(where, "rule_key = ?")
		args = append(args, ruleKey)
	}
	if query := strings.ToLower(strings.TrimSpace(filter.Query)); query != "" {
		if utf8.RuneCountInString(query) > maxListQueryRunes {
			return nil, 0, validation("query 不能超过 %d 个字符", maxListQueryRunes)
		}
		like := "%" + query + "%"
		where = append(where, "(LOWER(rule_key) LIKE ? OR LOWER(name) LIKE ? OR LOWER(description) LIKE ? OR LOWER(version) LIKE ?)")
		args = append(args, like, like, like, like)
	}
	clause := ""
	if len(where) > 0 {
		clause = " WHERE " + strings.Join(where, " AND ")
	}
	// SQLite stores Go times as RFC3339Nano text, whose variable fractional
	// width does not sort chronologically. Order and page in Go instead.
	query := s.db.Rebind(`SELECT ` + ruleColumns + ` FROM rule_versions` + clause)
	var rows []ruleRecord
	if err := s.db.SelectContext(ctx, &rows, query, args...); err != nil {
		return nil, 0, fmt.Errorf("list rule versions: %w", err)
	}
	sort.SliceStable(rows, func(i, j int) bool {
		if rows[i].CreatedAt.Equal(rows[j].CreatedAt) {
			return rows[i].ID > rows[j].ID
		}
		return rows[i].CreatedAt.After(rows[j].CreatedAt)
	})
	total := len(rows)
	if filter.Offset >= total {
		return []RuleVersion{}, total, nil
	}
	end := filter.Offset + filter.Limit
	if end > total {
		end = total
	}
	items := make([]RuleVersion, 0, end-filter.Offset)
	for _, row := range rows[filter.Offset:end] {
		item, err := decodeRuleRecord(row)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, item)
	}
	return items, total, nil
}

// CreateRule creates a draft. Algorithm logic cannot be uploaded: unknown JSON
// fields such as "script" are rejected by the request decoder.
func (s *Service) CreateRule(ctx context.Context, actor Actor, in RuleDraftInput) (RuleVersion, error) {
	fields, err := normalizeRuleInput(in)
	if err != nil {
		return RuleVersion{}, err
	}
	id := ids.New()
	now := Now()
	err = database.WithTx(ctx, s.db, func(tx *sqlx.Tx) error {
		if err := ensureVersionFree(ctx, tx, fields.RuleKey, fields.Version, ""); err != nil {
			return err
		}
		insert := tx.Rebind(`INSERT INTO rule_versions
			(id, rule_key, name, module, version, algorithm_version, scope, description, params_json,
			 data_refs_json, affected_fields_json, status, change_note, based_on_id,
			 created_by, created_by_email, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 'draft', ?, NULL, ?, ?, ?, ?)`)
		if _, err := tx.ExecContext(ctx, insert, id, fields.RuleKey, fields.Name, fields.Module, fields.Version,
			fields.AlgorithmVersion, fields.Scope, fields.Description, fields.ParamsJSON,
			encodeStringList(fields.DataRefs), encodeStringList(fields.AffectedFields), fields.ChangeNote,
			actor.UserID, actor.Email, now, now); err != nil {
			if isUniqueViolation(err) {
				return conflict("规则版本 %s@%s 已存在", fields.RuleKey, fields.Version)
			}
			return fmt.Errorf("insert rule version: %w", err)
		}
		return audit.Record(ctx, tx, audit.Entry{
			ActorUserID: actor.UserID, ActorEmail: actor.Email, Action: "rule.created", CreatedAt: now,
			ResourceType: "rule_version", ResourceID: id, RequestID: actor.RequestID, IP: actor.IP,
			Details: map[string]any{
				"ruleKey": fields.RuleKey, "module": fields.Module, "version": fields.Version,
				"algorithmVersion": fields.AlgorithmVersion, "status": StatusDraft,
			},
		})
	})
	if err != nil {
		return RuleVersion{}, err
	}
	return s.GetRule(ctx, id)
}

func patchIsEmpty(patch RulePatch) bool {
	return patch.RuleKey == nil && patch.Name == nil && patch.Module == nil && patch.Version == nil &&
		patch.AlgorithmVersion == nil && patch.Scope == nil && patch.Description == nil &&
		len(patch.Params) == 0 && patch.DataRefs == nil && patch.AffectedFields == nil && patch.ChangeNote == nil
}

// UpdateRule edits a draft or rejected version. Rejected versions return to
// draft with a cleared submission/review snapshot; published and retired rows
// are never touched.
func (s *Service) UpdateRule(ctx context.Context, actor Actor, id string, patch RulePatch) (RuleVersion, error) {
	if patchIsEmpty(patch) {
		return RuleVersion{}, validation("至少需要提供一个要更新的字段")
	}
	err := database.WithTx(ctx, s.db, func(tx *sqlx.Tx) error {
		rec, err := s.lockAndLoad(ctx, tx, id)
		if err != nil {
			return err
		}
		if rec.Status != StatusDraft && rec.Status != StatusRejected {
			return conflict("仅草稿或被驳回的规则版本可编辑，当前状态为 %s", rec.Status)
		}
		in := RuleDraftInput{
			RuleKey: rec.RuleKey, Name: rec.Name, Module: rec.Module, Version: rec.Version,
			AlgorithmVersion: rec.AlgorithmVersion, Scope: rec.Scope, Description: rec.Description,
			Params: json.RawMessage(rec.ParamsJSON), DataRefs: decodeStringList(rec.DataRefsJSON),
			AffectedFields: decodeStringList(rec.AffectedFieldsJSON), ChangeNote: rec.ChangeNote,
		}
		changed := make([]string, 0, 11)
		if patch.RuleKey != nil {
			in.RuleKey = *patch.RuleKey
			changed = append(changed, "ruleKey")
		}
		if patch.Name != nil {
			in.Name = *patch.Name
			changed = append(changed, "name")
		}
		if patch.Module != nil {
			in.Module = *patch.Module
			changed = append(changed, "module")
		}
		if patch.Version != nil {
			in.Version = *patch.Version
			changed = append(changed, "version")
		}
		if patch.AlgorithmVersion != nil {
			in.AlgorithmVersion = *patch.AlgorithmVersion
			changed = append(changed, "algorithmVersion")
		}
		if patch.Scope != nil {
			in.Scope = *patch.Scope
			changed = append(changed, "scope")
		}
		if patch.Description != nil {
			in.Description = *patch.Description
			changed = append(changed, "description")
		}
		if len(patch.Params) > 0 {
			in.Params = patch.Params
			changed = append(changed, "params")
		}
		if patch.DataRefs != nil {
			in.DataRefs = *patch.DataRefs
			changed = append(changed, "dataRefs")
		}
		if patch.AffectedFields != nil {
			in.AffectedFields = *patch.AffectedFields
			changed = append(changed, "affectedFields")
		}
		if patch.ChangeNote != nil {
			in.ChangeNote = *patch.ChangeNote
			changed = append(changed, "changeNote")
		}
		fields, err := normalizeRuleInput(in)
		if err != nil {
			return err
		}
		if err := ensureVersionFree(ctx, tx, fields.RuleKey, fields.Version, id); err != nil {
			return err
		}
		now := Now()
		newStatus := rec.Status
		var result sql.Result
		if rec.Status == StatusRejected {
			newStatus = StatusDraft
			query := tx.Rebind(`UPDATE rule_versions SET
				rule_key = ?, name = ?, module = ?, version = ?, algorithm_version = ?, scope = ?, description = ?,
				params_json = ?, data_refs_json = ?, affected_fields_json = ?, change_note = ?, status = ?,
				submitted_by = NULL, submitted_by_email = '', submitted_at = NULL,
				reviewed_by = NULL, reviewed_by_email = '', reviewed_at = NULL, review_note = '',
				updated_at = ?
				WHERE id = ? AND status = 'rejected'`)
			result, err = tx.ExecContext(ctx, query, fields.RuleKey, fields.Name, fields.Module, fields.Version,
				fields.AlgorithmVersion, fields.Scope, fields.Description, fields.ParamsJSON,
				encodeStringList(fields.DataRefs), encodeStringList(fields.AffectedFields), fields.ChangeNote,
				newStatus, now, id)
		} else {
			query := tx.Rebind(`UPDATE rule_versions SET
				rule_key = ?, name = ?, module = ?, version = ?, algorithm_version = ?, scope = ?, description = ?,
				params_json = ?, data_refs_json = ?, affected_fields_json = ?, change_note = ?, status = ?,
				updated_at = ?
				WHERE id = ? AND status = 'draft'`)
			result, err = tx.ExecContext(ctx, query, fields.RuleKey, fields.Name, fields.Module, fields.Version,
				fields.AlgorithmVersion, fields.Scope, fields.Description, fields.ParamsJSON,
				encodeStringList(fields.DataRefs), encodeStringList(fields.AffectedFields), fields.ChangeNote,
				newStatus, now, id)
		}
		if err != nil {
			if isUniqueViolation(err) {
				return conflict("规则版本 %s@%s 已存在", fields.RuleKey, fields.Version)
			}
			return fmt.Errorf("update rule version: %w", err)
		}
		if rows, rowsErr := result.RowsAffected(); rowsErr == nil && rows != 1 {
			return conflict("规则版本状态已变化，请刷新后重试")
		}
		return audit.Record(ctx, tx, audit.Entry{
			ActorUserID: actor.UserID, ActorEmail: actor.Email, Action: "rule.updated", CreatedAt: now,
			ResourceType: "rule_version", ResourceID: id, RequestID: actor.RequestID, IP: actor.IP,
			Details: map[string]any{
				"ruleKey": fields.RuleKey, "module": fields.Module, "version": fields.Version,
				"previousStatus": rec.Status, "status": newStatus, "changedFields": changed,
			},
		})
	})
	if err != nil {
		return RuleVersion{}, err
	}
	return s.GetRule(ctx, id)
}

// SubmitRule moves a draft to in_review and stamps the submission snapshot that
// the publish gate compares against validation run timestamps.
func (s *Service) SubmitRule(ctx context.Context, actor Actor, id string) (RuleVersion, error) {
	err := database.WithTx(ctx, s.db, func(tx *sqlx.Tx) error {
		rec, err := s.lockAndLoad(ctx, tx, id)
		if err != nil {
			return err
		}
		if rec.Status != StatusDraft {
			return conflict("仅草稿可提交审核，当前状态为 %s", rec.Status)
		}
		now := Now()
		result, err := tx.ExecContext(ctx, tx.Rebind(`UPDATE rule_versions SET
			status = 'in_review', submitted_by = ?, submitted_by_email = ?, submitted_at = ?, updated_at = ?
			WHERE id = ? AND status = 'draft'`), actor.UserID, actor.Email, now, now, id)
		if err != nil {
			return fmt.Errorf("submit rule version: %w", err)
		}
		if rows, rowsErr := result.RowsAffected(); rowsErr == nil && rows != 1 {
			return conflict("规则版本状态已变化，请刷新后重试")
		}
		return audit.Record(ctx, tx, audit.Entry{
			ActorUserID: actor.UserID, ActorEmail: actor.Email, Action: "rule.submitted", CreatedAt: now,
			ResourceType: "rule_version", ResourceID: id, RequestID: actor.RequestID, IP: actor.IP,
			Details: map[string]any{
				"ruleKey": rec.RuleKey, "module": rec.Module, "version": rec.Version,
				"algorithmVersion": rec.AlgorithmVersion, "status": StatusInReview,
			},
		})
	})
	if err != nil {
		return RuleVersion{}, err
	}
	return s.GetRule(ctx, id)
}

// approvalGateError enforces the publish gate: the newest validation run for
// the rule's module and algorithm version must be newer than the submission and
// must have passed. Missing, failed and stale runs all block publication.
func approvalGateError(rec ruleRecord, submittedAt time.Time, latest *validationRunRecord) error {
	base := ValidationRequiredError{
		Category: rec.Module, AlgorithmVersion: rec.AlgorithmVersion, SubmittedAt: submittedAt,
	}
	if latest == nil {
		base.Reason = "missing"
		base.Message = fmt.Sprintf("发布前需在提交后运行并通过 %s 类别（算法版本 %s）的算法验证；当前没有验证运行记录", rec.Module, rec.AlgorithmVersion)
		return &base
	}
	base.LatestRunID = latest.ID
	base.LatestRunStatus = latest.Status
	runAt := latest.CreatedAt
	base.LatestRunAt = &runAt
	if !latest.CreatedAt.After(submittedAt) {
		base.Reason = "stale"
		base.Message = fmt.Sprintf("最新一次 %s 类别（算法版本 %s）的验证运行早于本次提交时间；请在提交后重新运行验证并通过", rec.Module, rec.AlgorithmVersion)
		return &base
	}
	if latest.Status != ValidationPassed {
		base.Reason = "failed"
		base.Message = fmt.Sprintf("最新一次 %s 类别（算法版本 %s）的验证运行未通过；请修复后重新运行验证并通过", rec.Module, rec.AlgorithmVersion)
		return &base
	}
	return nil
}

// ReviewRule approves or rejects an in-review version. Approval requires a
// different administrator and a passing validation run newer than submission;
// it publishes the version and automatically retires the previously published
// version of the same ruleKey in the same transaction.
func (s *Service) ReviewRule(ctx context.Context, actor Actor, id, decision, note string) (RuleVersion, error) {
	decision = strings.ToLower(strings.TrimSpace(decision))
	if decision != "approve" && decision != "reject" {
		return RuleVersion{}, validation("decision 必须为 approve 或 reject")
	}
	cleanedNote, err := cleanText(note, maxReviewNoteRunes, "note")
	if err != nil {
		return RuleVersion{}, err
	}
	err = database.WithTx(ctx, s.db, func(tx *sqlx.Tx) error {
		rec, err := s.lockAndLoad(ctx, tx, id)
		if err != nil {
			return err
		}
		if rec.Status != StatusInReview {
			return conflict("仅待审核的规则版本可审核，当前状态为 %s", rec.Status)
		}
		now := Now()
		if decision == "reject" {
			// Rejection never publishes anything, so the creator/submitter may
			// reject their own submission (for example to withdraw it). Only
			// approval requires a second administrator.
			result, err := tx.ExecContext(ctx, tx.Rebind(`UPDATE rule_versions SET
				status = 'rejected', reviewed_by = ?, reviewed_by_email = ?, reviewed_at = ?, review_note = ?, updated_at = ?
				WHERE id = ? AND status = 'in_review'`), actor.UserID, actor.Email, now, cleanedNote, now, id)
			if err != nil {
				return fmt.Errorf("reject rule version: %w", err)
			}
			if rows, rowsErr := result.RowsAffected(); rowsErr == nil && rows != 1 {
				return conflict("规则版本状态已变化，请刷新后重试")
			}
			return audit.Record(ctx, tx, audit.Entry{
				ActorUserID: actor.UserID, ActorEmail: actor.Email, Action: "rule.reviewed", CreatedAt: now,
				ResourceType: "rule_version", ResourceID: id, RequestID: actor.RequestID, IP: actor.IP,
				Details: map[string]any{
					"decision": "reject", "note": cleanedNote, "status": StatusRejected,
					"ruleKey": rec.RuleKey, "module": rec.Module, "version": rec.Version,
					"algorithmVersion": rec.AlgorithmVersion,
				},
			})
		}

		// Publication needs a second administrator: the reviewer must be neither
		// the creator nor the submitter of the version.
		if actor.UserID == rec.CreatedBy || (rec.SubmittedBy.Valid && actor.UserID == rec.SubmittedBy.String) {
			return &ForbiddenError{Message: "审核通过人不得是该规则版本的创建人或提交人，请由第二位管理员审核"}
		}

		if !rec.SubmittedAt.Valid {
			return conflict("待审核规则版本缺少提交时间，无法校验发布门禁，请重新提交")
		}
		submittedAt := rec.SubmittedAt.Time
		latest, err := s.latestValidationRun(ctx, tx, rec.Module, rec.AlgorithmVersion)
		if err != nil {
			return err
		}
		if err := approvalGateError(rec, submittedAt, latest); err != nil {
			return err
		}

		// Retire the currently published sibling(s) first so the partial unique
		// index (one published per ruleKey) is satisfied before publishing.
		var previous []ruleRecord
		query := tx.Rebind(`SELECT ` + ruleColumns + ` FROM rule_versions
			WHERE rule_key = ? AND status = 'published' AND id <> ? ORDER BY created_at`)
		if err := tx.SelectContext(ctx, &previous, query, rec.RuleKey, rec.ID); err != nil {
			return fmt.Errorf("load previous published versions: %w", err)
		}
		for _, old := range previous {
			retireNote := "发布新版本 " + rec.Version + " 时自动停用"
			result, err := tx.ExecContext(ctx, tx.Rebind(`UPDATE rule_versions SET
				status = 'retired', retired_by = ?, retired_by_email = ?, retired_at = ?, retire_note = ?, updated_at = ?
				WHERE id = ? AND status = 'published'`), actor.UserID, actor.Email, now, retireNote, now, old.ID)
			if err != nil {
				return fmt.Errorf("retire previous published version: %w", err)
			}
			if rows, rowsErr := result.RowsAffected(); rowsErr == nil && rows != 1 {
				return conflict("自动停用原发布版本失败，请刷新后重试")
			}
			if err := audit.Record(ctx, tx, audit.Entry{
				ActorUserID: actor.UserID, ActorEmail: actor.Email, Action: "rule.retired", CreatedAt: now,
				ResourceType: "rule_version", ResourceID: old.ID, RequestID: actor.RequestID, IP: actor.IP,
				Details: map[string]any{
					"reason": "auto_replaced", "ruleKey": old.RuleKey, "module": old.Module,
					"version": old.Version, "replacedByRuleId": rec.ID, "replacedByVersion": rec.Version,
				},
			}); err != nil {
				return err
			}
		}

		result, err := tx.ExecContext(ctx, tx.Rebind(`UPDATE rule_versions SET
			status = 'published', reviewed_by = ?, reviewed_by_email = ?, reviewed_at = ?, review_note = ?,
			published_by = ?, published_by_email = ?, published_at = ?, updated_at = ?
			WHERE id = ? AND status = 'in_review'`),
			actor.UserID, actor.Email, now, cleanedNote, actor.UserID, actor.Email, now, now, id)
		if err != nil {
			return fmt.Errorf("publish rule version: %w", err)
		}
		if rows, rowsErr := result.RowsAffected(); rowsErr == nil && rows != 1 {
			return conflict("规则版本状态已变化，请刷新后重试")
		}
		reviewDetails := map[string]any{
			"decision": "approve", "note": cleanedNote, "status": StatusPublished,
			"ruleKey": rec.RuleKey, "module": rec.Module, "version": rec.Version,
			"algorithmVersion": rec.AlgorithmVersion,
		}
		if latest != nil {
			reviewDetails["validationRunId"] = latest.ID
		}
		if err := audit.Record(ctx, tx, audit.Entry{
			ActorUserID: actor.UserID, ActorEmail: actor.Email, Action: "rule.reviewed", CreatedAt: now,
			ResourceType: "rule_version", ResourceID: id, RequestID: actor.RequestID, IP: actor.IP,
			Details: reviewDetails,
		}); err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Entry{
			ActorUserID: actor.UserID, ActorEmail: actor.Email, Action: "rule.published", CreatedAt: now,
			ResourceType: "rule_version", ResourceID: id, RequestID: actor.RequestID, IP: actor.IP,
			Details: map[string]any{
				"ruleKey": rec.RuleKey, "module": rec.Module, "version": rec.Version,
				"algorithmVersion": rec.AlgorithmVersion, "validationRunId": reviewDetails["validationRunId"],
				"retiredRuleIds": ruleIDs(previous),
			},
		})
	})
	if err != nil {
		return RuleVersion{}, err
	}
	return s.GetRule(ctx, id)
}

func ruleIDs(rows []ruleRecord) []string {
	out := make([]string, 0, len(rows))
	for _, row := range rows {
		out = append(out, row.ID)
	}
	return out
}

// RetireRule manually retires the currently published version of a ruleKey.
func (s *Service) RetireRule(ctx context.Context, actor Actor, id, note string) (RuleVersion, error) {
	cleanedNote, err := cleanText(note, maxRetireNoteRunes, "note")
	if err != nil {
		return RuleVersion{}, err
	}
	if cleanedNote == "" {
		return RuleVersion{}, validation("停用规则版本必须填写 note")
	}
	err = database.WithTx(ctx, s.db, func(tx *sqlx.Tx) error {
		rec, err := s.lockAndLoad(ctx, tx, id)
		if err != nil {
			return err
		}
		if rec.Status != StatusPublished {
			return conflict("仅已发布版本可停用，当前状态为 %s", rec.Status)
		}
		now := Now()
		result, err := tx.ExecContext(ctx, tx.Rebind(`UPDATE rule_versions SET
			status = 'retired', retired_by = ?, retired_by_email = ?, retired_at = ?, retire_note = ?, updated_at = ?
			WHERE id = ? AND status = 'published'`), actor.UserID, actor.Email, now, cleanedNote, now, id)
		if err != nil {
			return fmt.Errorf("retire rule version: %w", err)
		}
		if rows, rowsErr := result.RowsAffected(); rowsErr == nil && rows != 1 {
			return conflict("规则版本状态已变化，请刷新后重试")
		}
		return audit.Record(ctx, tx, audit.Entry{
			ActorUserID: actor.UserID, ActorEmail: actor.Email, Action: "rule.retired", CreatedAt: now,
			ResourceType: "rule_version", ResourceID: id, RequestID: actor.RequestID, IP: actor.IP,
			Details: map[string]any{
				"reason": "manual", "note": cleanedNote, "ruleKey": rec.RuleKey,
				"module": rec.Module, "version": rec.Version,
			},
		})
	})
	if err != nil {
		return RuleVersion{}, err
	}
	return s.GetRule(ctx, id)
}

type semver struct {
	major int64
	minor int64
	patch int64
}

func parseVersion(value string) (semver, error) {
	if !versionPattern.MatchString(value) {
		return semver{}, fmt.Errorf("invalid semantic version %q", value)
	}
	parts := strings.Split(value, ".")
	major, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		return semver{}, err
	}
	minor, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil {
		return semver{}, err
	}
	patch, err := strconv.ParseInt(parts[2], 10, 64)
	if err != nil {
		return semver{}, err
	}
	return semver{major: major, minor: minor, patch: patch}, nil
}

// nextPatchVersion returns the highest existing version of a ruleKey with its
// patch component incremented by one. Higher major/minor versions win, so the
// new version always sorts after every existing version of the same ruleKey.
func nextPatchVersion(versions []string) (string, error) {
	if len(versions) == 0 {
		return "", fmt.Errorf("no existing versions for ruleKey")
	}
	var highest semver
	for index, raw := range versions {
		parsed, err := parseVersion(raw)
		if err != nil {
			return "", err
		}
		if index == 0 || parsed.major > highest.major ||
			(parsed.major == highest.major && parsed.minor > highest.minor) ||
			(parsed.major == highest.major && parsed.minor == highest.minor && parsed.patch > highest.patch) {
			highest = parsed
		}
	}
	if highest.patch >= maxVersionComponent {
		return "", fmt.Errorf("version patch component overflow for %d.%d.%d", highest.major, highest.minor, highest.patch)
	}
	return fmt.Sprintf("%d.%d.%d", highest.major, highest.minor, highest.patch+1), nil
}

// RollbackRule drafts a new version from a published or retired version. The
// copy never overwrites history and must pass submit -> validation -> review
// before it can become the published version.
func (s *Service) RollbackRule(ctx context.Context, actor Actor, id, note string) (RuleVersion, error) {
	cleanedNote, err := cleanText(note, maxRetireNoteRunes, "note")
	if err != nil {
		return RuleVersion{}, err
	}
	if cleanedNote == "" {
		return RuleVersion{}, validation("回滚起草必须填写 note")
	}
	newID := ids.New()
	err = database.WithTx(ctx, s.db, func(tx *sqlx.Tx) error {
		target, err := s.lockAndLoad(ctx, tx, id)
		if err != nil {
			return err
		}
		if target.Status != StatusPublished && target.Status != StatusRetired {
			return conflict("仅已发布或已停用的规则版本可回滚起草，当前状态为 %s", target.Status)
		}
		var versions []string
		if err := tx.SelectContext(ctx, &versions, tx.Rebind(`SELECT version FROM rule_versions WHERE rule_key = ?`), target.RuleKey); err != nil {
			return fmt.Errorf("list rule versions for rollback: %w", err)
		}
		nextVersion, err := nextPatchVersion(versions)
		if err != nil {
			return fmt.Errorf("compute rollback version: %w", err)
		}
		if err := ensureVersionFree(ctx, tx, target.RuleKey, nextVersion, ""); err != nil {
			return err
		}
		now := Now()
		changeNote := "回滚自 " + target.RuleKey + " v" + target.Version + "：" + cleanedNote
		insert := tx.Rebind(`INSERT INTO rule_versions
			(id, rule_key, name, module, version, algorithm_version, scope, description, params_json,
			 data_refs_json, affected_fields_json, status, change_note, based_on_id,
			 created_by, created_by_email, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 'draft', ?, ?, ?, ?, ?, ?)`)
		if _, err := tx.ExecContext(ctx, insert, newID, target.RuleKey, target.Name, target.Module, nextVersion,
			target.AlgorithmVersion, target.Scope, target.Description, target.ParamsJSON,
			target.DataRefsJSON, target.AffectedFieldsJSON, changeNote, target.ID,
			actor.UserID, actor.Email, now, now); err != nil {
			if isUniqueViolation(err) {
				return conflict("规则版本 %s@%s 已存在，请刷新后重试", target.RuleKey, nextVersion)
			}
			return fmt.Errorf("insert rollback draft: %w", err)
		}
		return audit.Record(ctx, tx, audit.Entry{
			ActorUserID: actor.UserID, ActorEmail: actor.Email, Action: "rule.rollback_drafted", CreatedAt: now,
			ResourceType: "rule_version", ResourceID: newID, RequestID: actor.RequestID, IP: actor.IP,
			Details: map[string]any{
				"sourceRuleId": target.ID, "sourceRuleKey": target.RuleKey, "sourceVersion": target.Version,
				"newVersion": nextVersion, "note": cleanedNote, "ruleKey": target.RuleKey,
				"module": target.Module, "algorithmVersion": target.AlgorithmVersion,
			},
		})
	})
	if err != nil {
		return RuleVersion{}, err
	}
	return s.GetRule(ctx, newID)
}

// PublishedRef identifies the single currently published version of a ruleKey.
type PublishedRef struct {
	ID          string     `json:"id"`
	RuleKey     string     `json:"ruleKey"`
	Version     string     `json:"version"`
	Status      string     `json:"status"`
	PublishedAt *time.Time `json:"publishedAt"`
}

// ImpactHistory reports real historical reference counts. Sample calculations
// record their rule version directly; birth_infos rows created since migration
// 0005 carry the persisted calendar snapshot rule key/version. Legacy birth rows
// are included in recordCount but not attributed to a rule version.
type ImpactHistory struct {
	VersionTracked    bool   `json:"versionTracked"`
	RecordCount       int    `json:"recordCount"`
	VersionReferences *int   `json:"versionReferences"`
	RuleKeyReferences *int   `json:"ruleKeyReferences"`
	Note              string `json:"note"`
}

// Impact is the ADM-11 impact analysis for one rule version. It never rewrites
// historical results: autoRecompute is always false, and recomputation must
// create new records explicitly.
type Impact struct {
	RuleID                string        `json:"ruleId"`
	RuleKey               string        `json:"ruleKey"`
	Version               string        `json:"version"`
	Module                string        `json:"module"`
	Status                string        `json:"status"`
	AffectedFields        []string      `json:"affectedFields"`
	DataRefs              []string      `json:"dataRefs"`
	AutoRecompute         bool          `json:"autoRecompute"`
	Note                  string        `json:"note"`
	CurrentPublished      *PublishedRef `json:"currentPublished"`
	History               ImpactHistory `json:"history"`
	AffectedProfileFields []string      `json:"affectedProfileFields"`
}

// DataImpactRule is one rule version whose dataRefs name the dataset being
// analysed. Every status is included so draft/future references stay visible.
type DataImpactRule struct {
	ID             string   `json:"id"`
	RuleKey        string   `json:"ruleKey"`
	Name           string   `json:"name"`
	Module         string   `json:"module"`
	Version        string   `json:"version"`
	Status         string   `json:"status"`
	AffectedFields []string `json:"affectedFields"`
	DataRefs       []string `json:"dataRefs"`
}

// DataImpactHistory reports whether historical result references can be
// counted for a base-data change. R1 engines do not consume reference records,
// so this stays explicitly unsupported rather than inventing a count.
type DataImpactHistory struct {
	Supported bool   `json:"supported"`
	Note      string `json:"note"`
}

// DataImpact is the read-only ADM-11 analysis for changing a base dataset. It
// never triggers recomputation and never rewrites historical results.
type DataImpact struct {
	Dataset        string            `json:"dataset"`
	Rules          []DataImpactRule  `json:"rules"`
	Modules        []string          `json:"modules"`
	AffectedFields []string          `json:"affectedFields"`
	PublishedRules int               `json:"publishedRules"`
	AutoRecompute  bool              `json:"autoRecompute"`
	History        DataImpactHistory `json:"history"`
	Note           string            `json:"note"`
}

// calendarAffectedProfileFields are the read-derived calendar fields of a
// profile's birth information that a calendar rule/algorithm change can alter.
var calendarAffectedProfileFields = []string{
	"birth.calendar.solarDate",
	"birth.calendar.lunarDate",
	"birth.calendar.ganZhi",
	"birth.calendar.instant",
	"birth.calendar.solarTermOnDate",
	"birth.calendar.warnings",
	"birth.calendar.provenance",
}

// Impact computes real reference counts for a rule version.
func (s *Service) Impact(ctx context.Context, id string) (Impact, error) {
	rec, err := loadRuleRecord(ctx, s.db, id)
	if err != nil {
		return Impact{}, err
	}
	rule, err := decodeRuleRecord(rec)
	if err != nil {
		return Impact{}, err
	}
	impact := Impact{
		RuleID: rule.ID, RuleKey: rule.RuleKey, Version: rule.Version, Module: rule.Module, Status: rule.Status,
		AffectedFields: rule.AffectedFields, DataRefs: rule.DataRefs, AutoRecompute: false,
		Note:                  "历史计算结果只读；重算必须创建新记录并保留旧版，当前不自动重算。",
		AffectedProfileFields: []string{},
	}
	var published ruleRecord
	pubQuery := s.db.Rebind(`SELECT ` + ruleColumns + ` FROM rule_versions WHERE rule_key = ? AND status = 'published' LIMIT 1`)
	if err := s.db.GetContext(ctx, &published, pubQuery, rule.RuleKey); err != nil {
		if !errors.Is(err, sql.ErrNoRows) {
			return Impact{}, fmt.Errorf("load current published version: %w", err)
		}
	} else {
		impact.CurrentPublished = &PublishedRef{
			ID: published.ID, RuleKey: published.RuleKey, Version: published.Version,
			Status: published.Status, PublishedAt: nullTime(published.PublishedAt),
		}
	}

	switch rule.Module {
	case ModuleSample:
		var total, versionReferences, ruleKeyReferences int
		if err := s.db.GetContext(ctx, &total, `SELECT COUNT(*) FROM sample_calculations`); err != nil {
			return Impact{}, fmt.Errorf("count sample calculations: %w", err)
		}
		if err := s.db.GetContext(ctx, &versionReferences,
			s.db.Rebind(`SELECT COUNT(*) FROM sample_calculations WHERE rule_version = ?`), rule.Version); err != nil {
			return Impact{}, fmt.Errorf("count sample calculations for version: %w", err)
		}
		if err := s.db.GetContext(ctx, &ruleKeyReferences,
			s.db.Rebind(`SELECT COUNT(*) FROM sample_calculations WHERE rule_version IN
				(SELECT version FROM rule_versions WHERE rule_key = ?)`), rule.RuleKey); err != nil {
			return Impact{}, fmt.Errorf("count sample calculations for ruleKey: %w", err)
		}
		impact.History = ImpactHistory{
			VersionTracked: true, RecordCount: total,
			VersionReferences: &versionReferences, RuleKeyReferences: &ruleKeyReferences,
			Note: "sample_calculations 按 rule_version 统计：versionReferences 为当前规则版本引用数，ruleKeyReferences 为同 ruleKey 全部版本引用数，recordCount 为该表总行数。",
		}
	case ModuleCalendar:
		var total, versionReferences, ruleKeyReferences int
		if err := s.db.GetContext(ctx, &total, `SELECT COUNT(*) FROM birth_infos`); err != nil {
			return Impact{}, fmt.Errorf("count birth infos: %w", err)
		}
		if err := s.db.GetContext(ctx, &versionReferences,
			s.db.Rebind(`SELECT COUNT(*) FROM birth_infos WHERE calendar_rule_key = ? AND calendar_rule_version = ?`),
			rule.RuleKey, rule.Version); err != nil {
			return Impact{}, fmt.Errorf("count birth infos for rule version: %w", err)
		}
		if err := s.db.GetContext(ctx, &ruleKeyReferences,
			s.db.Rebind(`SELECT COUNT(*) FROM birth_infos WHERE calendar_rule_key = ?`), rule.RuleKey); err != nil {
			return Impact{}, fmt.Errorf("count birth infos for ruleKey: %w", err)
		}
		impact.History = ImpactHistory{
			VersionTracked: true, RecordCount: total,
			VersionReferences: &versionReferences, RuleKeyReferences: &ruleKeyReferences,
			Note: "birth_infos 在保存出生信息时固化历法结果快照与算法/规则版本：versionReferences 为当前规则版本引用数，ruleKeyReferences 为同 ruleKey 引用数，recordCount 为总行数；升级前未记录版本的旧行只计入总数。",
		}
		impact.AffectedProfileFields = append([]string{}, calendarAffectedProfileFields...)
	default:
		return Impact{}, fmt.Errorf("unsupported rule module %q", rule.Module)
	}
	return impact, nil
}

// ImpactForDataRef reports the rule versions whose dataRefs contain the given
// dataset key. Matching is exact against trimmed entries; all rule statuses
// are returned while publishedRules counts only published versions. R1 engines
// do not consume reference records, so no historical result count is claimed.
func (s *Service) ImpactForDataRef(ctx context.Context, dataset string) (DataImpact, error) {
	dataset = strings.TrimSpace(dataset)
	if dataset == "" {
		return DataImpact{}, validation("dataset 为必填项")
	}
	query := s.db.Rebind(`SELECT ` + ruleColumns + ` FROM rule_versions ORDER BY rule_key, version`)
	var rows []ruleRecord
	if err := s.db.SelectContext(ctx, &rows, query); err != nil {
		return DataImpact{}, fmt.Errorf("list rule versions for data impact: %w", err)
	}
	impact := DataImpact{
		Dataset: dataset, Rules: []DataImpactRule{}, Modules: []string{}, AffectedFields: []string{},
		AutoRecompute: false,
		History: DataImpactHistory{
			Supported: false,
			Note:      "R1 计算引擎不消费基础资料或数据包，暂无按数据版本统计的历史结果引用；R2 引擎接入后必须补齐数据版本引用与重算统计。",
		},
		Note: "基础资料变更不会自动改写历史计算结果；重算必须创建新记录并保留旧版。规则影响来自各规则版本的 dataRefs（按数据集 key 精确匹配），包含 draft、in_review、published、rejected、retired 全部状态。",
	}
	modules := map[string]bool{}
	fields := map[string]bool{}
	for _, row := range rows {
		rule, err := decodeRuleRecord(row)
		if err != nil {
			return DataImpact{}, err
		}
		matched := false
		for _, ref := range rule.DataRefs {
			if strings.TrimSpace(ref) == dataset {
				matched = true
				break
			}
		}
		if !matched {
			continue
		}
		impact.Rules = append(impact.Rules, DataImpactRule{
			ID: rule.ID, RuleKey: rule.RuleKey, Name: rule.Name, Module: rule.Module,
			Version: rule.Version, Status: rule.Status,
			AffectedFields: append([]string{}, rule.AffectedFields...),
			DataRefs:       append([]string{}, rule.DataRefs...),
		})
		if rule.Status == StatusPublished {
			impact.PublishedRules++
		}
		modules[rule.Module] = true
		for _, field := range rule.AffectedFields {
			if trimmed := strings.TrimSpace(field); trimmed != "" {
				fields[trimmed] = true
			}
		}
	}
	sort.SliceStable(impact.Rules, func(i, j int) bool {
		if impact.Rules[i].RuleKey == impact.Rules[j].RuleKey {
			return impact.Rules[i].Version < impact.Rules[j].Version
		}
		return impact.Rules[i].RuleKey < impact.Rules[j].RuleKey
	})
	for module := range modules {
		impact.Modules = append(impact.Modules, module)
	}
	for field := range fields {
		impact.AffectedFields = append(impact.AffectedFields, field)
	}
	sort.Strings(impact.Modules)
	sort.Strings(impact.AffectedFields)
	return impact, nil
}
