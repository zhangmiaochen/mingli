package api

import (
	"bytes"
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/jmoiron/sqlx"

	"mingli.local/platform/internal/infrastructure/database"
	"mingli.local/platform/internal/infrastructure/httpx"
	"mingli.local/platform/internal/modules/audit"
)

// maxAuditExportRows is a hard ceiling for one export. Larger result sets are
// refused instead of silently truncating evidence.
const maxAuditExportRows = 5000

var auditExportHeader = []string{
	"id", "created_at", "action", "actor_user_id", "actor_email",
	"resource_type", "resource_id", "result", "request_id", "ip", "details_json",
}

// csvSafeCell neutralises spreadsheet formula injection: any cell starting with
// =, +, -, @, tab or carriage return is prefixed with a single quote. Audit
// fields are mostly system-generated, but the export is a security artefact and
// must be safe to open in a spreadsheet.
func csvSafeCell(value string) string {
	if value == "" {
		return value
	}
	switch value[0] {
	case '=', '+', '-', '@', '\t', '\r':
		return "'" + value
	}
	return value
}

func auditFilterDetails(filter audit.Filter, rows, bytes int, sha256Hex string) map[string]any {
	details := map[string]any{
		"rows":         rows,
		"bytes":        bytes,
		"sha256":       sha256Hex,
		"action":       filter.Action,
		"resourceType": filter.ResourceType,
		"result":       filter.Result,
		"actor":        filter.Actor,
		"requestId":    filter.RequestID,
	}
	if filter.From != nil {
		details["from"] = filter.From.UTC().Format(time.RFC3339)
	} else {
		details["from"] = ""
	}
	if filter.To != nil {
		details["to"] = filter.To.UTC().Format(time.RFC3339)
	} else {
		details["to"] = ""
	}
	return details
}

// adminExportAudit exports the audit rows matching the same filters as the list
// endpoint as CSV, newest first. The export is itself recorded as
// audit.exported; the exported rows are selected before that event is written.
func (h *handler) adminExportAudit(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	filter, err := audit.ParseFilter(
		query.Get("action"), query.Get("resourceType"), query.Get("result"), query.Get("actor"), query.Get("requestId"),
		query.Get("from"), query.Get("to"),
	)
	if err != nil {
		httpx.WriteError(w, r, http.StatusUnprocessableEntity, "validation_failed", err.Error(), nil)
		return
	}
	logs, total, err := audit.List(r.Context(), h.db, filter, maxAuditExportRows+1, 0)
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}
	if total == 0 || len(logs) == 0 {
		httpx.WriteError(w, r, http.StatusUnprocessableEntity, "empty_export", "当前筛选没有匹配的审计记录，无法导出", nil)
		return
	}
	if total > maxAuditExportRows || len(logs) > maxAuditExportRows {
		httpx.WriteError(w, r, http.StatusUnprocessableEntity, "export_too_large",
			fmt.Sprintf("匹配的审计记录共 %d 条，超过单次导出上限 %d 条；请缩小筛选范围后再导出", total, maxAuditExportRows),
			map[string]any{"total": total, "maxRows": maxAuditExportRows})
		return
	}

	var buffer bytes.Buffer
	writer := csv.NewWriter(&buffer)
	if err := writer.Write(auditExportHeader); err != nil {
		h.writeServiceError(w, r, fmt.Errorf("write audit export header: %w", err))
		return
	}
	for _, entry := range logs {
		row := []string{
			entry.ID, entry.CreatedAt.UTC().Format(time.RFC3339Nano), entry.Action,
			entry.ActorUserID, entry.ActorEmail, entry.ResourceType, entry.ResourceID,
			entry.Result, entry.RequestID, entry.IP, entry.DetailsJSON,
		}
		for index := range row {
			row[index] = csvSafeCell(row[index])
		}
		if err := writer.Write(row); err != nil {
			h.writeServiceError(w, r, fmt.Errorf("write audit export row: %w", err))
			return
		}
	}
	writer.Flush()
	if err := writer.Error(); err != nil {
		h.writeServiceError(w, r, fmt.Errorf("flush audit export: %w", err))
		return
	}
	// The digest binds the exact bytes handed to the client to the audit trail:
	// anyone holding the CSV can hash it and match audit.exported details.
	digest := sha256.Sum256(buffer.Bytes())
	digestHex := hex.EncodeToString(digest[:])

	// Audit the export before releasing the file: if the audit row cannot be
	// written, do not hand out an unlogged copy of the audit trail.
	principal := principalFromContext(r.Context())
	err = database.WithTx(r.Context(), h.db, func(tx *sqlx.Tx) error {
		return audit.Record(r.Context(), tx, audit.Entry{
			ActorUserID: principal.User.ID, ActorEmail: principal.User.Email,
			Action: "audit.exported", ResourceType: "audit_log",
			RequestID: httpx.RequestIDFromContext(r.Context()), IP: clientIP(r),
			Details: auditFilterDetails(filter, len(logs), buffer.Len(), digestHex),
		})
	})
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}
	filename := "mingli-audit-logs-" + time.Now().UTC().Format("20060102T150405Z") + ".csv"
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="`+filename+`"`)
	w.Header().Set("Content-Length", strconv.Itoa(buffer.Len()))
	w.Header().Set("X-Content-SHA256", digestHex)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(buffer.Bytes())
}
