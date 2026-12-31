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
	"mingli.local/platform/internal/modules/almanac"
	"mingli.local/platform/internal/modules/bazi"
	"mingli.local/platform/internal/modules/datacenter"
	"mingli.local/platform/internal/modules/identity"
	"mingli.local/platform/internal/modules/naming"
	"mingli.local/platform/internal/modules/profiles"
	"mingli.local/platform/internal/modules/samplecalc"
	"mingli.local/platform/internal/rules"
)

type Dependencies struct {
	Config   config.Config
	DB       *sqlx.DB
	Identity *identity.Service
	Sample   *samplecalc.Service
	Profiles *profiles.Service
	Data     *datacenter.Service
	Rules    *rules.Service
	Naming   *naming.Service
	Almanac  *almanac.Service
	Bazi     *bazi.Service
	Admin    *admin.Service
	Logger   *slog.Logger
}

type handler struct {
	cfg      config.Config
	db       *sqlx.DB
	identity *identity.Service
	sample   *samplecalc.Service
	profiles *profiles.Service
	data     *datacenter.Service
	rules    *rules.Service
	naming   *naming.Service
	almanac  *almanac.Service
	bazi     *bazi.Service
	admin    *admin.Service
	logger   *slog.Logger

	// Per-process failed-login throttle (account+IP and IP buckets).
	loginThrottle *loginLimiter
}

func NewHandler(deps Dependencies) http.Handler {
	h := &handler{
		cfg:      deps.Config,
		db:       deps.DB,
		identity: deps.Identity,
		sample:   deps.Sample,
		profiles: deps.Profiles,
		data:     deps.Data,
		rules:    deps.Rules,
		naming:   deps.Naming,
		almanac:  deps.Almanac,
		bazi:     deps.Bazi,
		admin:    deps.Admin,
		logger:   deps.Logger,

		loginThrottle: newLoginLimiter(deps.Config.LoginMaxFailures, deps.Config.LoginMaxIPFailures, deps.Config.LoginFailureWindow),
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
			r.Get("/me/export", h.exportMyData)
			r.Post("/calendar/convert", h.previewCalendar)
			r.Get("/calendar/solar-terms", h.solarTerms)
			r.Get("/naming/lexicon", h.namingLexicon)
			r.Get("/almanac/day", h.almanacDay)
			r.Post("/bazi/chart", h.baziChart)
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
			r.With(h.requirePermission(identity.PermAuditRead)).Get("/admin/audit-logs/export", h.adminExportAudit)
			r.With(h.requirePermission(identity.PermTasksRead)).Get("/admin/tasks", h.adminListTasks)
			r.With(h.requirePermission(identity.PermSystemManage), h.requireCSRF).Post("/admin/tasks", h.adminEnqueueEchoTask)

			// R1 reference data center (ADM-03/04, DATA-01..08). Reads require
			// admin.data.read; every write, import and rollback requires
			// admin.data.manage plus CSRF.
			r.With(h.requirePermission(identity.PermDataRead)).Get("/admin/data/sources", h.dataListSources)
			r.With(h.requirePermission(identity.PermDataManage), h.requireCSRF).Post("/admin/data/sources", h.dataCreateSource)
			r.With(h.requirePermission(identity.PermDataRead)).Get("/admin/data/sources/{id}", h.dataGetSource)
			r.With(h.requirePermission(identity.PermDataManage), h.requireCSRF).Patch("/admin/data/sources/{id}", h.dataUpdateSource)
			r.With(h.requirePermission(identity.PermDataManage), h.requireCSRF).Delete("/admin/data/sources/{id}", h.dataDeleteSource)

			r.With(h.requirePermission(identity.PermDataRead)).Get("/admin/data/datasets", h.dataListDatasets)
			r.With(h.requirePermission(identity.PermDataRead)).Get("/admin/data/datasets/{key}", h.dataGetDataset)
			r.With(h.requirePermission(identity.PermDataRead)).Get("/admin/data/datasets/{key}/impact", h.dataDatasetImpact)
			r.With(h.requirePermission(identity.PermDataRead)).Get("/admin/data/datasets/{key}/import-template", h.dataImportTemplate)

			r.With(h.requirePermission(identity.PermDataRead)).Get("/admin/data/records", h.dataListRecords)
			r.With(h.requirePermission(identity.PermDataManage), h.requireCSRF).Post("/admin/data/records", h.dataCreateRecord)
			r.With(h.requirePermission(identity.PermDataRead)).Get("/admin/data/records/{id}", h.dataGetRecord)
			r.With(h.requirePermission(identity.PermDataManage), h.requireCSRF).Patch("/admin/data/records/{id}", h.dataUpdateRecord)
			r.With(h.requirePermission(identity.PermDataRead)).Get("/admin/data/records/{id}/history", h.dataRecordHistory)
			r.With(h.requirePermission(identity.PermDataManage), h.requireCSRF).Post("/admin/data/records/{id}/submit", h.dataSubmitRecord)
			r.With(h.requirePermission(identity.PermDataManage), h.requireCSRF).Post("/admin/data/records/{id}/review", h.dataReviewRecord)
			r.With(h.requirePermission(identity.PermDataManage), h.requireCSRF).Post("/admin/data/records/{id}/retire", h.dataRetireRecord)
			r.With(h.requirePermission(identity.PermDataManage), h.requireCSRF).Post("/admin/data/records/{id}/reactivate", h.dataReactivateRecord)

			r.With(h.requirePermission(identity.PermDataManage), h.requireCSRF).Post("/admin/data/imports/preview", h.dataPreviewImport)
			r.With(h.requirePermission(identity.PermDataManage), h.requireCSRF).Post("/admin/data/imports", h.dataApplyImport)
			r.With(h.requirePermission(identity.PermDataRead)).Get("/admin/data/imports", h.dataListImports)
			r.With(h.requirePermission(identity.PermDataRead)).Get("/admin/data/imports/{id}", h.dataGetImport)
			r.With(h.requirePermission(identity.PermDataManage), h.requireCSRF).Post("/admin/data/imports/{id}/rollback", h.dataRollbackImport)

			r.With(h.requirePermission(identity.PermDataRead)).Get("/admin/data/export", h.dataExport)

			// R1 rule/algorithm version center (ADM-05/10/11, ENG-01..05).
			// Reads require admin.rules.read; every write and validation run
			// requires admin.rules.manage plus CSRF. Algorithm baselines are
			// code-owned and read-only; there is no write route for them.
			r.With(h.requirePermission(identity.PermRulesRead)).Get("/admin/rules/algorithms", h.listRuleAlgorithms)
			r.With(h.requirePermission(identity.PermRulesRead)).Get("/admin/rules/validations", h.listValidationCategories)
			r.With(h.requirePermission(identity.PermRulesRead)).Get("/admin/rules/validations/runs", h.listValidationRuns)
			r.With(h.requirePermission(identity.PermRulesRead)).Get("/admin/rules", h.listRuleVersions)
			r.With(h.requirePermission(identity.PermRulesManage), h.requireCSRF).Post("/admin/rules", h.createRuleVersion)
			r.With(h.requirePermission(identity.PermRulesManage), h.requireCSRF).Post("/admin/rules/validations/run", h.runValidation)
			r.With(h.requirePermission(identity.PermRulesRead)).Get("/admin/rules/{id}", h.getRuleVersion)
			r.With(h.requirePermission(identity.PermRulesRead)).Get("/admin/rules/{id}/versions", h.listRuleVersionSiblings)
			r.With(h.requirePermission(identity.PermRulesRead)).Get("/admin/rules/{id}/impact", h.ruleVersionImpact)
			r.With(h.requirePermission(identity.PermRulesManage), h.requireCSRF).Patch("/admin/rules/{id}", h.updateRuleVersion)
			r.With(h.requirePermission(identity.PermRulesManage), h.requireCSRF).Post("/admin/rules/{id}/submit", h.submitRuleVersion)
			r.With(h.requirePermission(identity.PermRulesManage), h.requireCSRF).Post("/admin/rules/{id}/review", h.reviewRuleVersion)
			r.With(h.requirePermission(identity.PermRulesManage), h.requireCSRF).Post("/admin/rules/{id}/rollback", h.rollbackRuleVersion)
			r.With(h.requirePermission(identity.PermRulesManage), h.requireCSRF).Post("/admin/rules/{id}/retire", h.retireRuleVersion)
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
