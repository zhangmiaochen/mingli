// Package datacenter owns the R1 reference data center: registered sources,
// code-owned dataset schemas, versioned reference records, review workflow,
// CSV/JSON/XLSX import previews, import batches, batch rollback and export.
//
// Records are never hard-deleted. Every edit, review decision, retirement,
// reactivation, import and rollback appends an immutable snapshot to
// reference_record_versions so historical references stay reproducible.
package datacenter

import (
	"encoding/json"
	"time"
)

// Dataset keys seeded by migration 0003.
const (
	DatasetHanzi      = "hanzi"
	DatasetDictionary = "dictionary"
	DatasetClassics   = "classics"
	DatasetAstronomy  = "astronomy"
	DatasetAstrology  = "astrology"
	DatasetCalendar   = "calendar"
	DatasetKnowledge  = "knowledge"
)

// Source kinds. calendar and astrology were added with the R1 data-center
// alignment so source registration matches every seeded dataset.
const (
	SourceKindDictionary = "dictionary"
	SourceKindClassic    = "classic"
	SourceKindCalendar   = "calendar"
	SourceKindAstronomy  = "astronomy"
	SourceKindAstrology  = "astrology"
	SourceKindLibrary    = "library"
	SourceKindKnowledge  = "knowledge"
	SourceKindOther      = "other"
)

// Authorization status of a registered source.
const (
	AuthorizationPending    = "pending"
	AuthorizationAuthorized = "authorized"
	AuthorizationRestricted = "restricted"
)

// Review states of a reference record.
const (
	ReviewDraft    = "draft"
	ReviewInReview = "in_review"
	ReviewApproved = "approved"
	ReviewRejected = "rejected"
)

// Immutable version actions.
const (
	ActionCreated     = "created"
	ActionUpdated     = "updated"
	ActionSubmitted   = "submitted"
	ActionReviewed    = "reviewed"
	ActionRetired     = "retired"
	ActionReactivated = "reactivated"
	ActionImported    = "imported"
	ActionRolledBack  = "rolled_back"
)

// Import formats and batch statuses.
const (
	FormatCSV  = "csv"
	FormatJSON = "json"
	FormatXLSX = "xlsx"

	BatchStatusApplied    = "applied"
	BatchStatusRolledBack = "rolled_back"

	RowStatusApplied = "applied"
	RowStatusSkipped = "skipped"

	RollbackStatusRestored = "restored"
	RollbackStatusRetired  = "retired"
	RollbackStatusSkipped  = "skipped"

	RollbackReasonVersionConflict = "version_conflict"
	RollbackReasonRecordMissing   = "record_missing"

	MaxImportFileBytes = 5 << 20
	MaxImportRows      = 500
	PreviewRowLimit    = 20
)

// Actor carries the authenticated admin and request metadata used by audit
// entries. It mirrors the profiles module actor shape.
type Actor struct {
	UserID    string
	Email     string
	RequestID string
	IP        string
}

// Error is a structured service error mapped to the existing API envelope by
// the handler. Status is an HTTP status code.
type Error struct {
	Status  int
	Code    string
	Message string
	Details any
}

func (e *Error) Error() string { return e.Message }

// NewError builds a structured service error for the handler layer.
func NewError(status int, code, message string, details any) *Error {
	return &Error{Status: status, Code: code, Message: message, Details: details}
}

// FieldError is a validation finding. It is shared by direct record writes
// (fieldErrors detail) and import row reports (row errors list).
type FieldError struct {
	Row     int    `json:"row,omitempty"`
	Key     string `json:"key,omitempty"`
	Column  string `json:"column,omitempty"`
	Field   string `json:"field,omitempty"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

// FieldOption is a select/enum option exposed in the dataset schema.
type FieldOption struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

// FieldSchema is one field in a dataset's code-owned schema.
type FieldSchema struct {
	Key      string        `json:"key"`
	Label    string        `json:"label"`
	Type     string        `json:"type"`
	Required bool          `json:"required"`
	Help     string        `json:"help"`
	Options  []FieldOption `json:"options"`
}

// Dataset is a code-owned reference dataset with its field schema.
type Dataset struct {
	Key               string        `json:"key"`
	Name              string        `json:"name"`
	Description       string        `json:"description"`
	SchemaVersion     string        `json:"schemaVersion"`
	Fields            []FieldSchema `json:"fields"`
	RecordCount       int           `json:"recordCount"`
	ActiveRecordCount int           `json:"activeRecordCount"`
	SortOrder         int           `json:"sortOrder"`
	CreatedAt         time.Time     `json:"createdAt"`
	UpdatedAt         time.Time     `json:"updatedAt"`
}

// Source is a registered data source with license/authorization metadata.
type Source struct {
	ID                  string    `json:"id"`
	Code                string    `json:"code"`
	Name                string    `json:"name"`
	Kind                string    `json:"kind"`
	Publisher           string    `json:"publisher"`
	LicenseName         string    `json:"licenseName"`
	LicenseURL          string    `json:"licenseUrl"`
	AuthorizationStatus string    `json:"authorizationStatus"`
	SourceVersion       string    `json:"sourceVersion"`
	Notes               string    `json:"notes"`
	RecordCount         int       `json:"recordCount"`
	CreatedBy           string    `json:"createdBy"`
	CreatedByEmail      string    `json:"createdByEmail"`
	UpdatedBy           string    `json:"updatedBy"`
	UpdatedByEmail      string    `json:"updatedByEmail"`
	CreatedAt           time.Time `json:"createdAt"`
	UpdatedAt           time.Time `json:"updatedAt"`
}

// SourceInput creates a source. authorizationStatus defaults to pending.
type SourceInput struct {
	Code                string `json:"code"`
	Name                string `json:"name"`
	Kind                string `json:"kind"`
	Publisher           string `json:"publisher"`
	LicenseName         string `json:"licenseName"`
	LicenseURL          string `json:"licenseUrl"`
	AuthorizationStatus string `json:"authorizationStatus"`
	SourceVersion       string `json:"sourceVersion"`
	Notes               string `json:"notes"`
}

// SourcePatch updates a source. Code may be sent equal to the current code for
// client convenience but can never be changed.
type SourcePatch struct {
	Code                *string `json:"code"`
	Name                *string `json:"name"`
	Kind                *string `json:"kind"`
	Publisher           *string `json:"publisher"`
	LicenseName         *string `json:"licenseName"`
	LicenseURL          *string `json:"licenseUrl"`
	AuthorizationStatus *string `json:"authorizationStatus"`
	SourceVersion       *string `json:"sourceVersion"`
	Notes               *string `json:"notes"`
}

// RecordInput creates a draft record.
type RecordInput struct {
	DatasetID string          `json:"datasetId"`
	Key       string          `json:"key"`
	Payload   json.RawMessage `json:"payload"`
	SourceID  string          `json:"sourceId"`
}

// RecordPatch updates key, payload or source. Dataset identity is immutable.
// DatasetID is accepted only when it equals the record's current dataset.
type RecordPatch struct {
	DatasetID *string          `json:"datasetId"`
	Key       *string          `json:"key"`
	Payload   *json.RawMessage `json:"payload"`
	SourceID  *string          `json:"sourceId"`
}

// ReviewInput is the review decision body. Decision and Note are the
// canonical fields; Action and Comment are accepted as compatibility aliases.
type ReviewInput struct {
	Decision string `json:"decision"`
	Note     string `json:"note"`
	Action   string `json:"action"`
	Comment  string `json:"comment"`
}

// Record is the current state of a reference record.
type Record struct {
	ID              string          `json:"id"`
	DatasetID       string          `json:"datasetId"`
	Key             string          `json:"key"`
	Payload         json.RawMessage `json:"payload"`
	SourceID        string          `json:"sourceId"`
	Version         int             `json:"version"`
	ReviewStatus    string          `json:"reviewStatus"`
	Active          bool            `json:"active"`
	CreatedBy       string          `json:"createdBy"`
	CreatedByEmail  string          `json:"createdByEmail"`
	UpdatedBy       string          `json:"updatedBy"`
	UpdatedByEmail  string          `json:"updatedByEmail"`
	SubmittedBy     string          `json:"submittedBy"`
	SubmittedAt     *time.Time      `json:"submittedAt"`
	ReviewedBy      string          `json:"reviewedBy"`
	ReviewedByEmail string          `json:"reviewedByEmail"`
	ReviewedAt      *time.Time      `json:"reviewedAt"`
	ReviewNote      string          `json:"reviewNote"`
	RetiredBy       string          `json:"retiredBy"`
	RetiredAt       *time.Time      `json:"retiredAt"`
	CreatedAt       time.Time       `json:"createdAt"`
	UpdatedAt       time.Time       `json:"updatedAt"`
}

// RecordVersion is one immutable snapshot in a record's history.
type RecordVersion struct {
	ID                 string          `json:"id"`
	RecordID           string          `json:"recordId"`
	Version            int             `json:"version"`
	Action             string          `json:"action"`
	Key                string          `json:"key"`
	Payload            json.RawMessage `json:"payload"`
	SourceID           string          `json:"sourceId"`
	ReviewStatus       string          `json:"reviewStatus"`
	Active             bool            `json:"active"`
	CreatedBy          string          `json:"createdBy"`
	CreatedByEmail     string          `json:"createdByEmail"`
	ContentAuthorID    string          `json:"contentAuthorId"`
	ContentAuthorEmail string          `json:"contentAuthorEmail"`
	ReviewedBy         string          `json:"reviewedBy"`
	ReviewedByEmail    string          `json:"reviewedByEmail"`
	ReviewComment      string          `json:"reviewComment"`
	ReviewedAt         *time.Time      `json:"reviewedAt"`
	BatchID            string          `json:"batchId"`
	CreatedAt          time.Time       `json:"createdAt"`
}

// RecordFilter narrows the record list.
type RecordFilter struct {
	Dataset      string
	Query        string
	Active       *bool
	ReviewStatus string
	Limit        int
	Offset       int
}

// ImportInput is a parsed multipart import request. Mapping is nil when the
// form field was omitted (automatic mapping); a non-nil map is authoritative,
// meaning only listed source columns are mapped.
type ImportInput struct {
	FileName        string
	Data            []byte
	DatasetID       string
	Format          string
	Mapping         map[string]string
	SourceID        string
	SkipInvalidRows bool
	PreviewDigest   string
}

// ImportPreviewRow is one normalized valid candidate row in the preview.
type ImportPreviewRow struct {
	Row            int             `json:"row"`
	Key            string          `json:"key"`
	SourceID       string          `json:"sourceId"`
	Payload        json.RawMessage `json:"payload"`
	Action         string          `json:"action"`
	RecordID       string          `json:"recordId,omitempty"`
	CurrentVersion int             `json:"currentVersion,omitempty"`
}

// ImportImpact summarizes what applying a preview would do.
type ImportImpact struct {
	Create      int `json:"create"`
	Update      int `json:"update"`
	ValidRows   int `json:"validRows"`
	ErrorRows   int `json:"errorRows"`
	SkippedRows int `json:"skippedRows"`
}

// ImportPreview is the non-mutating preflight result.
type ImportPreview struct {
	DatasetID       string             `json:"datasetId"`
	Format          string             `json:"format"`
	FileName        string             `json:"fileName"`
	Columns         []string           `json:"columns"`
	Mapping         map[string]string  `json:"mapping"`
	TotalRows       int                `json:"totalRows"`
	ValidRows       int                `json:"validRows"`
	ErrorRows       int                `json:"errorRows"`
	Errors          []FieldError       `json:"errors"`
	Rows            []ImportPreviewRow `json:"rows"`
	RowsTruncated   bool               `json:"rowsTruncated"`
	Impact          ImportImpact       `json:"impact"`
	PreviewDigest   string             `json:"previewDigest"`
	SkipInvalidRows bool               `json:"skipInvalidRows"`
	SourceID        string             `json:"sourceId,omitempty"`
	CanApply        bool               `json:"canApply"`
}

// ImportBatchRow is one source row recorded in an import batch.
type ImportBatchRow struct {
	ID                      string       `json:"id"`
	Row                     int          `json:"row"`
	Status                  string       `json:"status"`
	RecordID                string       `json:"recordId,omitempty"`
	Key                     string       `json:"key"`
	Action                  string       `json:"action"`
	BeforeVersion           int          `json:"beforeVersion"`
	AfterVersion            int          `json:"afterVersion"`
	Errors                  []FieldError `json:"errors"`
	RollbackStatus          string       `json:"rollbackStatus"`
	RollbackReason          string       `json:"rollbackReason"`
	RollbackVersion         int          `json:"rollbackVersion"`
	RollbackObservedVersion int          `json:"rollbackObservedVersion"`
}

// RollbackEntry records one record restored or retired by a rollback.
type RollbackEntry struct {
	RecordID string `json:"recordId"`
	Key      string `json:"key"`
	Version  int    `json:"version"`
}

// RollbackSkip records a record that the rollback intentionally did not touch.
type RollbackSkip struct {
	RecordID        string `json:"recordId"`
	Key             string `json:"key"`
	Reason          string `json:"reason"`
	ExpectedVersion int    `json:"expectedVersion"`
	CurrentVersion  int    `json:"currentVersion"`
}

// RollbackSummary lists rollback outcomes.
type RollbackSummary struct {
	Restored []RollbackEntry `json:"restored"`
	Retired  []RollbackEntry `json:"retired"`
	Skipped  []RollbackSkip  `json:"skipped"`
}

// ImportBatch is an applied import batch. Rows and Rollback are populated for
// detail responses only.
type ImportBatch struct {
	ID                string            `json:"id"`
	DatasetID         string            `json:"datasetId"`
	Format            string            `json:"format"`
	FileName          string            `json:"fileName"`
	FileSize          int               `json:"fileSize"`
	FileSHA256        string            `json:"fileSha256"`
	PreviewDigest     string            `json:"previewDigest"`
	SourceID          string            `json:"sourceId,omitempty"`
	Mapping           map[string]string `json:"mapping"`
	SkipInvalidRows   bool              `json:"skipInvalidRows"`
	Status            string            `json:"status"`
	TotalRows         int               `json:"totalRows"`
	ValidRows         int               `json:"validRows"`
	ErrorRows         int               `json:"errorRows"`
	AppliedRows       int               `json:"appliedRows"`
	SkippedRows       int               `json:"skippedRows"`
	CreatedBy         string            `json:"createdBy"`
	CreatedByEmail    string            `json:"createdByEmail"`
	CreatedAt         time.Time         `json:"createdAt"`
	RolledBackBy      string            `json:"rolledBackBy"`
	RolledBackByEmail string            `json:"rolledBackByEmail"`
	RolledBackAt      *time.Time        `json:"rolledBackAt"`
	Rows              []ImportBatchRow  `json:"rows,omitempty"`
	Rollback          *RollbackSummary  `json:"rollback,omitempty"`
}

// ExportFile is a rendered export ready to be streamed by the handler.
type ExportFile struct {
	FileName    string
	ContentType string
	Data        []byte
}
