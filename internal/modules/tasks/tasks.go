// Package tasks implements the PostgreSQL task table/transaction queue used in
// place of Redis or a message broker. R0 ships one deterministic echo handler
// to prove claim, execution, retry, timeout and idempotency behaviour.
package tasks

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jmoiron/sqlx"

	"mingli.local/platform/internal/infrastructure/database"
	"mingli.local/platform/internal/infrastructure/ids"
)

var ErrTaskLeaseLost = errors.New("task lease was lost")

type Task struct {
	ID             string     `db:"id"`
	Type           string     `db:"type"`
	PayloadJSON    string     `db:"payload_json"`
	ResultJSON     string     `db:"result_json"`
	Status         string     `db:"status"`
	OwnerUserID    string     `db:"owner_user_id"`
	Attempts       int        `db:"attempts"`
	MaxAttempts    int        `db:"max_attempts"`
	TimeoutSeconds int        `db:"timeout_seconds"`
	AvailableAt    time.Time  `db:"available_at"`
	LockedAt       *time.Time `db:"locked_at"`
	LockedBy       string     `db:"locked_by"`
	LastError      string     `db:"last_error"`
	IdempotencyKey string     `db:"idempotency_key"`
	CreatedAt      time.Time  `db:"created_at"`
	UpdatedAt      time.Time  `db:"updated_at"`
	CompletedAt    *time.Time `db:"completed_at"`
}

type EnqueueInput struct {
	Type           string
	Payload        any
	OwnerUserID    string
	MaxAttempts    int
	Timeout        time.Duration
	IdempotencyKey string
}

const taskColumns = `id, type, payload_json, COALESCE(result_json, '') AS result_json, status,
	COALESCE(owner_user_id, '') AS owner_user_id, attempts, max_attempts, timeout_seconds, available_at,
	locked_at, COALESCE(locked_by, '') AS locked_by, last_error, COALESCE(idempotency_key, '') AS idempotency_key,
	created_at, updated_at, completed_at`

// Enqueue inserts a task using the caller's DB or transaction. A repeated
// non-empty idempotency key returns the original task and created=false.
func Enqueue(ctx context.Context, q database.Querier, in EnqueueInput) (Task, bool, error) {
	if in.Type == "" {
		return Task{}, false, fmt.Errorf("task type is required")
	}
	if in.MaxAttempts <= 0 {
		in.MaxAttempts = 3
	}
	if in.MaxAttempts > 20 {
		in.MaxAttempts = 20
	}
	if in.Timeout <= 0 {
		in.Timeout = 30 * time.Second
	}
	if in.IdempotencyKey != "" {
		existing, err := getByIdempotencyKey(ctx, q, in.IdempotencyKey)
		if err == nil {
			return existing, false, nil
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return Task{}, false, err
		}
	}
	payload := in.Payload
	if payload == nil {
		payload = map[string]any{}
	}
	payloadJSON, err := json.Marshal(payload)
	if err != nil {
		return Task{}, false, fmt.Errorf("encode task payload: %w", err)
	}
	now := time.Now().UTC()
	id := ids.New()
	var owner any
	if in.OwnerUserID != "" {
		owner = in.OwnerUserID
	}
	var idempotencyKey any
	if in.IdempotencyKey != "" {
		idempotencyKey = in.IdempotencyKey
	}
	insert := q.Rebind(`INSERT INTO background_tasks
		(id, type, payload_json, result_json, status, owner_user_id, attempts, max_attempts, timeout_seconds,
		 available_at, locked_at, locked_by, last_error, idempotency_key, created_at, updated_at, completed_at)
		VALUES (?, ?, ?, NULL, 'queued', ?, 0, ?, ?, ?, NULL, NULL, '', ?, ?, ?, NULL)`)
	_, err = q.ExecContext(ctx, insert, id, in.Type, string(payloadJSON), owner, in.MaxAttempts,
		int(in.Timeout.Seconds()), now, idempotencyKey, now, now)
	if err != nil {
		if in.IdempotencyKey != "" {
			if existing, lookupErr := getByIdempotencyKey(ctx, q, in.IdempotencyKey); lookupErr == nil {
				return existing, false, nil
			}
		}
		return Task{}, false, fmt.Errorf("insert task: %w", err)
	}
	task, err := getByID(ctx, q, id)
	if err != nil {
		return Task{}, false, err
	}
	return task, true, nil
}

func getByIdempotencyKey(ctx context.Context, q database.Querier, key string) (Task, error) {
	var task Task
	query := q.Rebind(`SELECT ` + taskColumns + ` FROM background_tasks WHERE idempotency_key = ?`)
	if err := q.GetContext(ctx, &task, query, key); err != nil {
		return Task{}, err
	}
	return task, nil
}

func getByID(ctx context.Context, q database.Querier, id string) (Task, error) {
	var task Task
	query := q.Rebind(`SELECT ` + taskColumns + ` FROM background_tasks WHERE id = ?`)
	if err := q.GetContext(ctx, &task, query, id); err != nil {
		return Task{}, fmt.Errorf("load task: %w", err)
	}
	return task, nil
}

func List(ctx context.Context, db *sqlx.DB, limit, offset int) ([]Task, int, error) {
	query := db.Rebind(`SELECT ` + taskColumns + ` FROM background_tasks ORDER BY created_at DESC, id DESC LIMIT ? OFFSET ?`)
	var items []Task
	if err := db.SelectContext(ctx, &items, query, limit, offset); err != nil {
		return nil, 0, fmt.Errorf("list tasks: %w", err)
	}
	var total int
	if err := db.GetContext(ctx, &total, `SELECT COUNT(*) FROM background_tasks`); err != nil {
		return nil, 0, fmt.Errorf("count tasks: %w", err)
	}
	return items, total, nil
}

// Claim atomically leases one due queued task. PostgreSQL uses FOR UPDATE SKIP
// LOCKED so multiple workers never lease the same row; SQLite uses a single
// atomic UPDATE...RETURNING on its single-writer connection.
func Claim(ctx context.Context, db *sqlx.DB, driver, workerID string, now time.Time) (*Task, error) {
	lockClause := ""
	if driver == "postgres" {
		lockClause = " FOR UPDATE SKIP LOCKED"
	}
	query := `UPDATE background_tasks
		SET status = 'running', locked_by = ?, locked_at = ?, attempts = attempts + 1, updated_at = ?
		WHERE id = (
			SELECT id FROM background_tasks
			WHERE status = 'queued' AND available_at <= ?
			ORDER BY available_at, created_at
			LIMIT 1` + lockClause + `
		)
		RETURNING ` + taskColumns
	query = db.Rebind(query)
	var task Task
	err := db.GetContext(ctx, &task, query, workerID, now, now, now)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("claim task: %w", err)
	}
	return &task, nil
}

// RecoverExpired returns tasks whose lease exceeded the process lease timeout.
// Exhausted tasks become failed; the rest become immediately eligible again.
func RecoverExpired(ctx context.Context, db *sqlx.DB, now time.Time, lease time.Duration) (int64, error) {
	cutoff := now.Add(-lease)
	query := db.Rebind(`UPDATE background_tasks
		SET status = CASE WHEN attempts >= max_attempts THEN 'failed' ELSE 'queued' END,
			locked_at = NULL,
			locked_by = NULL,
			completed_at = CASE WHEN attempts >= max_attempts THEN ? ELSE completed_at END,
			last_error = CASE WHEN attempts >= max_attempts THEN 'task lease expired after maximum attempts' ELSE last_error END,
			available_at = CASE WHEN attempts >= max_attempts THEN available_at ELSE ? END,
			updated_at = ?
		WHERE status = 'running' AND locked_at < ?`)
	result, err := db.ExecContext(ctx, query, now, now, now, cutoff)
	if err != nil {
		return 0, fmt.Errorf("recover expired tasks: %w", err)
	}
	n, _ := result.RowsAffected()
	return n, nil
}

func Complete(ctx context.Context, db *sqlx.DB, task Task, workerID string, resultValue any) error {
	if resultValue == nil {
		resultValue = map[string]any{}
	}
	encoded, err := json.Marshal(resultValue)
	if err != nil {
		return fmt.Errorf("encode task result: %w", err)
	}
	now := time.Now().UTC()
	query := db.Rebind(`UPDATE background_tasks
		SET status = 'succeeded', result_json = ?, completed_at = ?, updated_at = ?,
			locked_at = NULL, locked_by = NULL, last_error = ''
		WHERE id = ? AND status = 'running' AND locked_by = ?`)
	result, err := db.ExecContext(ctx, query, string(encoded), now, now, task.ID, workerID)
	if err != nil {
		return fmt.Errorf("complete task: %w", err)
	}
	n, _ := result.RowsAffected()
	if n != 1 {
		return ErrTaskLeaseLost
	}
	return nil
}

func Fail(ctx context.Context, db *sqlx.DB, task Task, workerID string, cause error, now time.Time) error {
	if cause == nil {
		cause = errors.New("task failed")
	}
	message := cause.Error()
	if len(message) > 1000 {
		message = message[:1000]
	}
	if task.Attempts < task.MaxAttempts {
		backoff := retryBackoff(task.Attempts)
		query := db.Rebind(`UPDATE background_tasks
			SET status = 'queued', available_at = ?, locked_at = NULL, locked_by = NULL,
				last_error = ?, updated_at = ?
			WHERE id = ? AND status = 'running' AND locked_by = ?`)
		result, err := db.ExecContext(ctx, query, now.Add(backoff), message, now, task.ID, workerID)
		if err != nil {
			return fmt.Errorf("requeue task: %w", err)
		}
		n, _ := result.RowsAffected()
		if n != 1 {
			return ErrTaskLeaseLost
		}
		return nil
	}
	query := db.Rebind(`UPDATE background_tasks
		SET status = 'failed', locked_at = NULL, locked_by = NULL, completed_at = ?,
			last_error = ?, updated_at = ?
		WHERE id = ? AND status = 'running' AND locked_by = ?`)
	result, err := db.ExecContext(ctx, query, now, message, now, task.ID, workerID)
	if err != nil {
		return fmt.Errorf("fail task: %w", err)
	}
	n, _ := result.RowsAffected()
	if n != 1 {
		return ErrTaskLeaseLost
	}
	return nil
}

func retryBackoff(attempt int) time.Duration {
	if attempt < 1 {
		attempt = 1
	}
	if attempt > 6 {
		attempt = 6
	}
	return time.Duration(attempt) * time.Second
}
