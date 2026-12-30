// Package admin owns platform administration queries that are not specific to
// the HTTP transport.
package admin

import (
	"context"
	"fmt"
	"time"

	"github.com/jmoiron/sqlx"

	"mingli.local/platform/internal/modules/audit"
)

type RuntimeInfo struct {
	AppVersion       string `json:"appVersion"`
	Commit           string `json:"commit"`
	AlgorithmVersion string `json:"algorithmVersion"`
	RuleVersion      string `json:"ruleVersion"`
	Database         string `json:"database"`
	Environment      string `json:"environment"`
}

type Counts struct {
	Users              int `json:"users"`
	Admins             int `json:"admins"`
	ActiveSessions     int `json:"activeSessions"`
	TasksQueued        int `json:"tasksQueued"`
	TasksRunning       int `json:"tasksRunning"`
	TasksSucceeded     int `json:"tasksSucceeded"`
	TasksFailed        int `json:"tasksFailed"`
	SampleCalculations int `json:"sampleCalculations"`
	AuditLogs          int `json:"auditLogs"`
}

type Overview struct {
	Counts      Counts      `json:"counts"`
	Runtime     RuntimeInfo `json:"runtime"`
	RecentAudit []audit.Log `json:"recentAudit"`
	GeneratedAt time.Time   `json:"generatedAt"`
}

type Service struct {
	db      *sqlx.DB
	runtime RuntimeInfo
}

func NewService(db *sqlx.DB, runtime RuntimeInfo) *Service {
	return &Service{db: db, runtime: runtime}
}

func (s *Service) Overview(ctx context.Context) (Overview, error) {
	now := time.Now().UTC()
	var counts Counts
	scalarQueries := []struct {
		query string
		args  []any
		dest  *int
	}{
		{`SELECT COUNT(*) FROM users`, nil, &counts.Users},
		{`SELECT COUNT(DISTINCT u.id) FROM users u JOIN user_roles ur ON ur.user_id = u.id JOIN roles r ON r.code = ur.role_code WHERE u.status = 'active' AND r.scope = 'admin'`, nil, &counts.Admins},
		{s.db.Rebind(`SELECT COUNT(*) FROM sessions WHERE revoked_at IS NULL AND expires_at > ?`), []any{now}, &counts.ActiveSessions},
		{`SELECT COUNT(*) FROM sample_calculations`, nil, &counts.SampleCalculations},
		{`SELECT COUNT(*) FROM audit_logs`, nil, &counts.AuditLogs},
	}
	for _, query := range scalarQueries {
		if err := s.db.GetContext(ctx, query.dest, query.query, query.args...); err != nil {
			return Overview{}, fmt.Errorf("admin overview count: %w", err)
		}
	}
	var taskRows []struct {
		Status string `db:"status"`
		Count  int    `db:"count"`
	}
	if err := s.db.SelectContext(ctx, &taskRows, `SELECT status, COUNT(*) AS count FROM background_tasks GROUP BY status`); err != nil {
		return Overview{}, fmt.Errorf("admin overview tasks: %w", err)
	}
	for _, row := range taskRows {
		switch row.Status {
		case "queued":
			counts.TasksQueued = row.Count
		case "running":
			counts.TasksRunning = row.Count
		case "succeeded":
			counts.TasksSucceeded = row.Count
		case "failed":
			counts.TasksFailed = row.Count
		}
	}
	recent, err := audit.Recent(ctx, s.db, 6)
	if err != nil {
		return Overview{}, err
	}
	return Overview{Counts: counts, Runtime: s.runtime, RecentAudit: recent, GeneratedAt: now}, nil
}
