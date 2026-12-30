package api

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/jmoiron/sqlx"

	"mingli.local/platform/internal/infrastructure/database"
	"mingli.local/platform/internal/infrastructure/httpx"
	"mingli.local/platform/internal/modules/audit"
	"mingli.local/platform/internal/modules/identity"
	taskmod "mingli.local/platform/internal/modules/tasks"
)

type createUserRequest struct {
	Email       string   `json:"email"`
	Password    string   `json:"password"`
	DisplayName string   `json:"displayName"`
	RoleCodes   []string `json:"roleCodes"`
}

type updateRolesRequest struct {
	RoleCodes []string `json:"roleCodes"`
}

type enqueueTaskRequest struct {
	Type    string `json:"type"`
	Payload struct {
		Message string `json:"message"`
	} `json:"payload"`
}

type auditLogResponse struct {
	ID           string         `json:"id"`
	ActorUserID  *string        `json:"actorUserId"`
	ActorEmail   string         `json:"actorEmail"`
	Action       string         `json:"action"`
	ResourceType string         `json:"resourceType"`
	ResourceID   string         `json:"resourceId"`
	Result       string         `json:"result"`
	RequestID    string         `json:"requestId"`
	Details      map[string]any `json:"details"`
	CreatedAt    time.Time      `json:"createdAt"`
}

type overviewResponse struct {
	Counts      any                `json:"counts"`
	Runtime     any                `json:"runtime"`
	RecentAudit []auditLogResponse `json:"recentAudit"`
	GeneratedAt time.Time          `json:"generatedAt"`
}

type taskResponse struct {
	ID          string         `json:"id"`
	Type        string         `json:"type"`
	Status      string         `json:"status"`
	Payload     map[string]any `json:"payload"`
	Result      map[string]any `json:"result"`
	OwnerUserID *string        `json:"ownerUserId"`
	Attempts    int            `json:"attempts"`
	MaxAttempts int            `json:"maxAttempts"`
	LastError   string         `json:"lastError"`
	CreatedAt   time.Time      `json:"createdAt"`
	UpdatedAt   time.Time      `json:"updatedAt"`
	CompletedAt *time.Time     `json:"completedAt"`
}

func (h *handler) adminOverview(w http.ResponseWriter, r *http.Request) {
	overview, err := h.admin.Overview(r.Context())
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}
	recent := make([]auditLogResponse, 0, len(overview.RecentAudit))
	for _, entry := range overview.RecentAudit {
		recent = append(recent, toAuditResponse(entry))
	}
	httpx.WriteJSON(w, http.StatusOK, overviewResponse{
		Counts: overview.Counts, Runtime: overview.Runtime, RecentAudit: recent, GeneratedAt: overview.GeneratedAt,
	})
}

func (h *handler) adminRoles(w http.ResponseWriter, r *http.Request) {
	roles, err := h.identity.ListRoles(r.Context())
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, pageResponse[identity.Role]{Items: roles, Total: len(roles)})
}

func (h *handler) adminListUsers(w http.ResponseWriter, r *http.Request) {
	limit, offset, ok := parsePagination(w, r)
	if !ok {
		return
	}
	users, total, err := h.identity.ListUsers(r.Context(), limit, offset)
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, pageResponse[identity.User]{Items: users, Total: total})
}

func (h *handler) adminCreateUser(w http.ResponseWriter, r *http.Request) {
	var req createUserRequest
	if err := httpx.DecodeJSON(w, r, &req, h.cfg.MaxBodyBytes); err != nil {
		httpx.WriteError(w, r, http.StatusBadRequest, "invalid_request", "请求内容格式不正确", nil)
		return
	}
	user, err := h.identity.CreateUser(r.Context(), principalFromContext(r.Context()), identity.CreateUserInput{
		Email: req.Email, Password: req.Password, DisplayName: req.DisplayName, RoleCodes: req.RoleCodes,
	})
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, user)
}

func (h *handler) adminUpdateUserRoles(w http.ResponseWriter, r *http.Request) {
	var req updateRolesRequest
	if err := httpx.DecodeJSON(w, r, &req, h.cfg.MaxBodyBytes); err != nil {
		httpx.WriteError(w, r, http.StatusBadRequest, "invalid_request", "请求内容格式不正确", nil)
		return
	}
	user, err := h.identity.UpdateUserRoles(r.Context(), principalFromContext(r.Context()), routeParam(r, "id"), req.RoleCodes)
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, user)
}

func (h *handler) adminListAudit(w http.ResponseWriter, r *http.Request) {
	limit, offset, ok := parsePagination(w, r)
	if !ok {
		return
	}
	query := r.URL.Query()
	filter, err := audit.ParseFilter(
		query.Get("action"), query.Get("resourceType"), query.Get("result"), query.Get("actor"), query.Get("requestId"),
		query.Get("from"), query.Get("to"),
	)
	if err != nil {
		httpx.WriteError(w, r, http.StatusUnprocessableEntity, "validation_failed", err.Error(), nil)
		return
	}
	logs, total, err := audit.List(r.Context(), h.db, filter, limit, offset)
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}
	items := make([]auditLogResponse, 0, len(logs))
	for _, entry := range logs {
		items = append(items, toAuditResponse(entry))
	}
	httpx.WriteJSON(w, http.StatusOK, pageResponse[auditLogResponse]{Items: items, Total: total})
}

func (h *handler) adminListTasks(w http.ResponseWriter, r *http.Request) {
	limit, offset, ok := parsePagination(w, r)
	if !ok {
		return
	}
	items, total, err := taskmod.List(r.Context(), h.db, limit, offset)
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}
	out := make([]taskResponse, 0, len(items))
	for _, item := range items {
		out = append(out, toTaskResponse(item))
	}
	httpx.WriteJSON(w, http.StatusOK, pageResponse[taskResponse]{Items: out, Total: total})
}

func (h *handler) adminEnqueueEchoTask(w http.ResponseWriter, r *http.Request) {
	var req enqueueTaskRequest
	if err := httpx.DecodeJSON(w, r, &req, h.cfg.MaxBodyBytes); err != nil {
		httpx.WriteError(w, r, http.StatusBadRequest, "invalid_request", "请求内容格式不正确", nil)
		return
	}
	if req.Type != "system.echo" {
		httpx.WriteError(w, r, http.StatusUnprocessableEntity, "validation_failed", "R0 仅支持 system.echo 验证任务", nil)
		return
	}
	message := strings.TrimSpace(req.Payload.Message)
	if message == "" || len([]rune(message)) > 500 {
		httpx.WriteError(w, r, http.StatusUnprocessableEntity, "validation_failed", "任务消息长度必须在 1 到 500 个字符之间", nil)
		return
	}
	idempotencyKey := strings.TrimSpace(r.Header.Get("Idempotency-Key"))
	if len(idempotencyKey) > 120 {
		httpx.WriteError(w, r, http.StatusUnprocessableEntity, "validation_failed", "Idempotency-Key 不能超过 120 个字符", nil)
		return
	}
	principal := principalFromContext(r.Context())
	var (
		task    taskmod.Task
		created bool
	)
	err := database.WithTx(r.Context(), h.db, func(tx *sqlx.Tx) error {
		var enqueueErr error
		task, created, enqueueErr = taskmod.Enqueue(r.Context(), tx, taskmod.EnqueueInput{
			Type: req.Type, Payload: map[string]any{"message": message}, OwnerUserID: principal.User.ID,
			MaxAttempts: 3, Timeout: 30 * time.Second, IdempotencyKey: idempotencyKey,
		})
		if enqueueErr != nil {
			return enqueueErr
		}
		if !created {
			return nil
		}
		return audit.Record(r.Context(), tx, audit.Entry{
			ActorUserID: principal.User.ID, ActorEmail: principal.User.Email, Action: "system.task_enqueued",
			ResourceType: "background_task", ResourceID: task.ID, RequestID: httpx.RequestIDFromContext(r.Context()), IP: clientIP(r),
			Details: map[string]any{"type": task.Type},
		})
	})
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}
	status := http.StatusCreated
	if !created {
		status = http.StatusOK
	}
	httpx.WriteJSON(w, status, toTaskResponse(task))
}

func toAuditResponse(entry audit.Log) auditLogResponse {
	details := map[string]any{}
	if err := json.Unmarshal([]byte(entry.DetailsJSON), &details); err != nil {
		details = map[string]any{}
	}
	var actor *string
	if entry.ActorUserID != "" {
		value := entry.ActorUserID
		actor = &value
	}
	return auditLogResponse{
		ID: entry.ID, ActorUserID: actor, ActorEmail: entry.ActorEmail, Action: entry.Action,
		ResourceType: entry.ResourceType, ResourceID: entry.ResourceID, Result: entry.Result,
		RequestID: entry.RequestID, Details: details, CreatedAt: entry.CreatedAt,
	}
}

func toTaskResponse(item taskmod.Task) taskResponse {
	payload := map[string]any{}
	if err := json.Unmarshal([]byte(item.PayloadJSON), &payload); err != nil {
		payload = map[string]any{}
	}
	var result map[string]any
	if item.ResultJSON != "" {
		result = map[string]any{}
		if err := json.Unmarshal([]byte(item.ResultJSON), &result); err != nil {
			result = map[string]any{}
		}
	}
	var owner *string
	if item.OwnerUserID != "" {
		value := item.OwnerUserID
		owner = &value
	}
	return taskResponse{
		ID: item.ID, Type: item.Type, Status: item.Status, Payload: payload, Result: result,
		OwnerUserID: owner, Attempts: item.Attempts, MaxAttempts: item.MaxAttempts, LastError: item.LastError,
		CreatedAt: item.CreatedAt, UpdatedAt: item.UpdatedAt, CompletedAt: item.CompletedAt,
	}
}

func parsePagination(w http.ResponseWriter, r *http.Request) (int, int, bool) {
	limit := 50
	offset := 0
	if raw := r.URL.Query().Get("limit"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil {
			httpx.WriteError(w, r, http.StatusBadRequest, "invalid_request", "分页参数不正确", nil)
			return 0, 0, false
		}
		limit = parsed
	}
	if raw := r.URL.Query().Get("offset"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil {
			httpx.WriteError(w, r, http.StatusBadRequest, "invalid_request", "分页参数不正确", nil)
			return 0, 0, false
		}
		offset = parsed
	}
	if limit < 1 || limit > 100 || offset < 0 {
		httpx.WriteError(w, r, http.StatusBadRequest, "invalid_request", "分页参数超出范围", nil)
		return 0, 0, false
	}
	return limit, offset, true
}
