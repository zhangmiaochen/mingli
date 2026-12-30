// Package audit owns append-only security and change records.
package audit

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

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

// Filter narrows the audit log list used by the admin audit module. Action and
// Actor are case-insensitive substring matches; ResourceType, Result and
// RequestID are exact matches. RequestID is matched case-insensitively so an ID
// copied from an error message or the X-Request-ID header finds the same rows
// regardless of case. From is inclusive and To is exclusive, both in UTC
// instants. All values are bound parameters and LIKE wildcards in user input
// are escaped so a search for "%" never turns into "match everything".
type Filter struct {
	Action       string
	ResourceType string
	Result       string
	Actor        string
	RequestID    string
	From         *time.Time
	To           *time.Time
}

var (
	actionFilterPattern   = regexp.MustCompile(`^[a-z0-9_.-]{1,64}$`)
	resourceFilterPattern = regexp.MustCompile(`^[a-z][a-z0-9_]{0,63}$`)
	resultFilterPattern   = regexp.MustCompile(`^[a-z][a-z0-9_]{0,31}$`)
	requestFilterPattern  = regexp.MustCompile(`^[a-z0-9._-]{1,64}$`)
	likeEscaper           = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
)

// ParseFilter normalizes and validates optional audit-log filters. Empty
// values mean "no restriction". Invalid filters are rejected instead of being
// silently ignored, so a typed filter can never widen a query by accident.
func ParseFilter(action, resourceType, result, actor, requestID, from, to string) (Filter, error) {
	filter := Filter{
		Action:       strings.ToLower(strings.TrimSpace(action)),
		ResourceType: strings.ToLower(strings.TrimSpace(resourceType)),
		Result:       strings.ToLower(strings.TrimSpace(result)),
		Actor:        strings.ToLower(strings.TrimSpace(actor)),
		RequestID:    strings.ToLower(strings.TrimSpace(requestID)),
	}
	if filter.Action != "" && !actionFilterPattern.MatchString(filter.Action) {
		return Filter{}, fmt.Errorf("动作筛选仅支持字母、数字、点、下划线和连字符，最多 64 个字符")
	}
	if filter.ResourceType != "" && !resourceFilterPattern.MatchString(filter.ResourceType) {
		return Filter{}, fmt.Errorf("资源类型筛选格式不正确，仅支持字母、数字和下划线")
	}
	if filter.Result != "" && !resultFilterPattern.MatchString(filter.Result) {
		return Filter{}, fmt.Errorf("结果筛选格式不正确，仅支持字母、数字和下划线")
	}
	if filter.Actor != "" {
		if !utf8.ValidString(filter.Actor) {
			return Filter{}, fmt.Errorf("操作者筛选包含无效字符")
		}
		if utf8.RuneCountInString(filter.Actor) > 254 {
			return Filter{}, fmt.Errorf("操作者筛选最多 254 个字符")
		}
		for _, r := range filter.Actor {
			if r < 0x20 || r == 0x7f {
				return Filter{}, fmt.Errorf("操作者筛选不能包含控制字符")
			}
		}
	}
	if filter.RequestID != "" && !requestFilterPattern.MatchString(filter.RequestID) {
		return Filter{}, fmt.Errorf("请求编号筛选仅支持字母、数字、点、下划线和连字符，最多 64 个字符")
	}
	fromTime, err := parseAuditTime("起始时间", from)
	if err != nil {
		return Filter{}, err
	}
	toTime, err := parseAuditTime("结束时间", to)
	if err != nil {
		return Filter{}, err
	}
	if fromTime != nil && toTime != nil && !fromTime.Before(*toTime) {
		return Filter{}, fmt.Errorf("起始时间必须早于结束时间")
	}
	filter.From, filter.To = fromTime, toTime
	return filter, nil
}

func parseAuditTime(label, raw string) (*time.Time, error) {
	value := strings.TrimSpace(raw)
	if value == "" {
		return nil, nil
	}
	parsed, err := time.Parse(time.RFC3339Nano, value)
	if err != nil {
		return nil, fmt.Errorf("%s需为 RFC3339 时间", label)
	}
	utc := parsed.UTC()
	return &utc, nil
}

func (f Filter) where() (string, []any) {
	clauses := make([]string, 0, 4)
	args := make([]any, 0, 4)
	if f.Action != "" {
		clauses = append(clauses, `LOWER(action) LIKE ? ESCAPE '\'`)
		args = append(args, "%"+likeEscaper.Replace(strings.ToLower(f.Action))+"%")
	}
	if f.ResourceType != "" {
		clauses = append(clauses, `resource_type = ?`)
		args = append(args, strings.ToLower(f.ResourceType))
	}
	if f.Result != "" {
		clauses = append(clauses, `result = ?`)
		args = append(args, strings.ToLower(f.Result))
	}
	if f.Actor != "" {
		clauses = append(clauses, `LOWER(actor_email) LIKE ? ESCAPE '\'`)
		args = append(args, "%"+likeEscaper.Replace(strings.ToLower(f.Actor))+"%")
	}
	if f.RequestID != "" {
		clauses = append(clauses, `LOWER(request_id) = ?`)
		args = append(args, strings.ToLower(f.RequestID))
	}
	if f.From != nil {
		clauses = append(clauses, `created_at >= ?`)
		args = append(args, *f.From)
	}
	if f.To != nil {
		clauses = append(clauses, `created_at < ?`)
		args = append(args, *f.To)
	}
	if len(clauses) == 0 {
		return "", nil
	}
	return " WHERE " + strings.Join(clauses, " AND "), args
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

// List returns one page of audit logs matching filter, newest first, together
// with the total number of matching rows (not the unfiltered table count).
func List(ctx context.Context, db *sqlx.DB, filter Filter, limit, offset int) ([]Log, int, error) {
	where, filterArgs := filter.where()
	listArgs := make([]any, 0, len(filterArgs)+2)
	listArgs = append(listArgs, filterArgs...)
	listArgs = append(listArgs, limit, offset)
	query := db.Rebind(`SELECT id, COALESCE(actor_user_id, '') AS actor_user_id, actor_email, action, resource_type, resource_id,
		result, request_id, details_json, ip, created_at FROM audit_logs` + where + ` ORDER BY created_at DESC, id DESC LIMIT ? OFFSET ?`)
	var logs []Log
	if err := db.SelectContext(ctx, &logs, query, listArgs...); err != nil {
		return nil, 0, fmt.Errorf("list audit logs: %w", err)
	}
	var total int
	if err := db.GetContext(ctx, &total, db.Rebind(`SELECT COUNT(*) FROM audit_logs`+where), filterArgs...); err != nil {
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
