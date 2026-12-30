package api

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jmoiron/sqlx"

	"mingli.local/platform/internal/admin"
	"mingli.local/platform/internal/infrastructure/config"
	"mingli.local/platform/internal/infrastructure/httpx"
	"mingli.local/platform/internal/modules/identity"
	"mingli.local/platform/internal/modules/profiles"
	"mingli.local/platform/internal/modules/samplecalc"
)

type Dependencies struct {
	Config   config.Config
	DB       *sqlx.DB
	Identity *identity.Service
	Sample   *samplecalc.Service
	Profiles *profiles.Service
	Admin    *admin.Service
	Logger   *slog.Logger
}

type handler struct {
	cfg      config.Config
	db       *sqlx.DB
	identity *identity.Service
	sample   *samplecalc.Service
	profiles *profiles.Service
	admin    *admin.Service
	logger   *slog.Logger
}

func NewHandler(deps Dependencies) http.Handler {
	h := &handler{
		cfg:      deps.Config,
		db:       deps.DB,
		identity: deps.Identity,
		sample:   deps.Sample,
		profiles: deps.Profiles,
		admin:    deps.Admin,
		logger:   deps.Logger,
	}
	r := chi.NewRouter()
	r.Use(httpx.RequestID, httpx.RequestLogger(h.logger), httpx.Recoverer(h.logger), httpx.SecurityHeaders)
	r.NotFound(func(w http.ResponseWriter, r *http.Request) {
		httpx.WriteError(w, r, http.StatusNotFound, "not_found", "接口不存在", nil)
	})
	r.MethodNotAllowed(func(w http.ResponseWriter, r *http.Request) {
		httpx.WriteError(w, r, http.StatusMethodNotAllowed, "method_not_allowed", "请求方法不受支持", nil)
	})
	r.Get("/healthz", h.healthz)
	r.Get("/readyz", h.readyz)

	r.Route("/api/v1", func(r chi.Router) {
		r.Post("/auth/login", h.login("user"))
		r.Post("/admin/auth/login", h.login("admin"))

		r.Group(func(r chi.Router) {
			r.Use(h.requireSession("user"))
			r.Get("/auth/me", h.me("user"))
			r.With(h.requireCSRF).Post("/auth/logout", h.logout("user"))
			r.Get("/sample-calculations", h.listSampleCalculations)
			r.With(h.requireCSRF).Post("/sample-calculations", h.createSampleCalculation)
			r.Get("/sample-calculations/{id}", h.getSampleCalculation)
			r.Post("/calendar/convert", h.previewCalendar)
			r.Get("/calendar/solar-terms", h.solarTerms)
			r.Get("/profiles", h.listProfiles)
			r.With(h.requireCSRF).Post("/profiles", h.createProfile)
			r.Get("/profiles/{id}", h.getProfile)
			r.With(h.requireCSRF).Patch("/profiles/{id}", h.updateProfile)
			r.With(h.requireCSRF).Delete("/profiles/{id}", h.deleteProfile)
			r.Get("/profiles/{id}/birth-infos", h.listBirthInfos)
			r.With(h.requireCSRF).Post("/profiles/{id}/birth-infos", h.addBirthInfo)
			r.Get("/profiles/{id}/shares", h.listProfileShares)
			r.With(h.requireCSRF).Post("/profiles/{id}/shares", h.shareProfile)
			r.With(h.requireCSRF).Delete("/profiles/{id}/shares/{granteeId}", h.revokeProfileShare)
		})

		r.Group(func(r chi.Router) {
			r.Use(h.requireSession("admin"))
			r.Get("/admin/auth/me", h.me("admin"))
			r.With(h.requireCSRF).Post("/admin/auth/logout", h.logout("admin"))

			r.With(h.requirePermission(identity.PermDashboardRead)).Get("/admin/overview", h.adminOverview)
			r.With(h.requirePermission(identity.PermUsersRead)).Get("/admin/roles", h.adminRoles)
			r.With(h.requirePermission(identity.PermUsersRead)).Get("/admin/users", h.adminListUsers)
			r.With(h.requirePermission(identity.PermUsersManage), h.requireCSRF).Post("/admin/users", h.adminCreateUser)
			r.With(h.requirePermission(identity.PermUsersManage), h.requireCSRF).Put("/admin/users/{id}/roles", h.adminUpdateUserRoles)
			r.With(h.requirePermission(identity.PermAuditRead)).Get("/admin/audit-logs", h.adminListAudit)
			r.With(h.requirePermission(identity.PermTasksRead)).Get("/admin/tasks", h.adminListTasks)
			r.With(h.requirePermission(identity.PermSystemManage), h.requireCSRF).Post("/admin/tasks", h.adminEnqueueEchoTask)
		})
	})
	return r
}

func (h *handler) healthz(w http.ResponseWriter, r *http.Request) {
	httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *handler) readyz(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	if err := h.db.PingContext(ctx); err != nil {
		h.logger.Error("readiness check failed", "request_id", httpx.RequestIDFromContext(r.Context()), "error", err)
		httpx.WriteError(w, r, http.StatusServiceUnavailable, "not_ready", "数据库暂不可用", nil)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "ready"})
}

type pageResponse[T any] struct {
	Items []T `json:"items"`
	Total int `json:"total"`
}
