// Package audit owns append-only security and change records.
package audit

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jmoiron/sqlx"

	"mingli.local/platform/internal/infrastructure/database"
	"mingli.local/platform/internal/infrastructure/ids"
)

type Entry struct {
	ActorUserID  string
	ActorEmail   string
	Action       string
	ResourceType string
	ResourceID   string
	Result       string
	RequestID    string
	Details      map[string]any
	IP           string
	CreatedAt    time.Time
}

type Log struct {
	ID           string    `db:"id"`
	ActorUserID  string    `db:"actor_user_id"`
	ActorEmail   string    `db:"actor_email"`
	Action       string    `db:"action"`
	ResourceType string    `db:"resource_type"`
	ResourceID   string    `db:"resource_id"`
	Result       string    `db:"result"`
	RequestID    string    `db:"request_id"`
	DetailsJSON  string    `db:"details_json"`
	IP           string    `db:"ip"`
	CreatedAt    time.Time `db:"created_at"`
}

// Record writes one audit event using the supplied DB or transaction so the
// operation and its audit trail can commit atomically.
func Record(ctx context.Context, q database.Querier, entry Entry) error {
	if entry.Action == "" {
		return fmt.Errorf("audit action is required")
	}
	result := entry.Result
	if result == "" {
		result = "success"
	}
	createdAt := entry.CreatedAt
	if createdAt.IsZero() {
		createdAt = time.Now().UTC()
	}
	details := entry.Details
	if details == nil {
		details = map[string]any{}
	}
	encoded, err := json.Marshal(details)
	if err != nil {
		return fmt.Errorf("encode audit details: %w", err)
	}
	var actorUserID any
	if entry.ActorUserID != "" {
		actorUserID = entry.ActorUserID
	}
	query := q.Rebind(`INSERT INTO audit_logs
		(id, actor_user_id, actor_email, action, resource_type, resource_id, result, request_id, details_json, ip, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`)
	_, err = q.ExecContext(ctx, query,
		ids.New(), actorUserID, entry.ActorEmail, entry.Action, entry.ResourceType, entry.ResourceID,
		result, entry.RequestID, string(encoded), entry.IP, createdAt,
	)
	if err != nil {
		return fmt.Errorf("insert audit log: %w", err)
	}
	return nil
}

func List(ctx context.Context, db *sqlx.DB, limit, offset int) ([]Log, int, error) {
	query := db.Rebind(`SELECT id, COALESCE(actor_user_id, '') AS actor_user_id, actor_email, action, resource_type, resource_id,
		result, request_id, details_json, ip, created_at FROM audit_logs ORDER BY created_at DESC, id DESC LIMIT ? OFFSET ?`)
	var logs []Log
	if err := db.SelectContext(ctx, &logs, query, limit, offset); err != nil {
		return nil, 0, fmt.Errorf("list audit logs: %w", err)
	}
	var total int
	if err := db.GetContext(ctx, &total, `SELECT COUNT(*) FROM audit_logs`); err != nil {
		return nil, 0, fmt.Errorf("count audit logs: %w", err)
	}
	return logs, total, nil
}

func Recent(ctx context.Context, q database.Querier, limit int) ([]Log, error) {
	query := q.Rebind(`SELECT id, COALESCE(actor_user_id, '') AS actor_user_id, actor_email, action, resource_type, resource_id,
		result, request_id, details_json, ip, created_at FROM audit_logs ORDER BY created_at DESC, id DESC LIMIT ?`)
	var logs []Log
	if err := q.SelectContext(ctx, &logs, query, limit); err != nil {
		return nil, fmt.Errorf("list recent audit logs: %w", err)
	}
	return logs, nil
}
