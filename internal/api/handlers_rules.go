package api

import (
	"encoding/json"
	"errors"
	"net/http"

	"mingli.local/platform/internal/infrastructure/httpx"
	"mingli.local/platform/internal/rules"
)

type createRuleRequest struct {
	RuleKey          string          `json:"ruleKey"`
	Name             string          `json:"name"`
	Module           string          `json:"module"`
	Version          string          `json:"version"`
	AlgorithmVersion string          `json:"algorithmVersion"`
	Scope            string          `json:"scope"`
	Description      string          `json:"description"`
	Params           json.RawMessage `json:"params"`
	DataRefs         []string        `json:"dataRefs"`
	AffectedFields   []string        `json:"affectedFields"`
	ChangeNote       string          `json:"changeNote"`
}

// updateRuleRequest uses pointers so PATCH can distinguish "field omitted" from
// "field set to an empty value". Params stays raw: explicit null is rejected as
// a non-object, omitted params keep the stored object.
type updateRuleRequest struct {
	RuleKey          *string         `json:"ruleKey"`
	Name             *string         `json:"name"`
	Module           *string         `json:"module"`
	Version          *string         `json:"version"`
	AlgorithmVersion *string         `json:"algorithmVersion"`
	Scope            *string         `json:"scope"`
	Description      *string         `json:"description"`
	Params           json.RawMessage `json:"params"`
	DataRefs         *[]string       `json:"dataRefs"`
	AffectedFields   *[]string       `json:"affectedFields"`
	ChangeNote       *string         `json:"changeNote"`
}

type reviewRuleRequest struct {
	Decision string `json:"decision"`
	Note     string `json:"note"`
}

type ruleNoteRequest struct {
	Note string `json:"note"`
}

type runValidationRequest struct {
	Category         string `json:"category"`
	AlgorithmVersion string `json:"algorithmVersion"`
}

func (h *handler) rulesActor(r *http.Request) rules.Actor {
	principal := principalFromContext(r.Context())
	return rules.Actor{
		UserID: principal.User.ID, Email: principal.User.Email,
		RequestID: httpx.RequestIDFromContext(r.Context()), IP: clientIP(r),
	}
}

// writeRulesError maps rule-domain errors onto the shared error envelope.
func (h *handler) writeRulesError(w http.ResponseWriter, r *http.Request, err error) {
	var (
		validationErr *rules.ValidationError
		conflictErr   *rules.ConflictError
		forbiddenErr  *rules.ForbiddenError
		gateErr       *rules.ValidationRequiredError
	)
	switch {
	case errors.As(err, &validationErr):
		httpx.WriteError(w, r, http.StatusUnprocessableEntity, "validation_failed", validationErr.Message, nil)
	case errors.As(err, &conflictErr):
		httpx.WriteError(w, r, http.StatusConflict, "conflict", conflictErr.Message, nil)
	case errors.As(err, &forbiddenErr):
		httpx.WriteError(w, r, http.StatusForbidden, "forbidden", forbiddenErr.Message, nil)
	case errors.As(err, &gateErr):
		details := map[string]any{
			"category":         gateErr.Category,
			"algorithmVersion": gateErr.AlgorithmVersion,
			"reason":           gateErr.Reason,
			"requiredStatus":   rules.ValidationPassed,
			"submittedAt":      gateErr.SubmittedAt,
			"runEndpoint":      "/api/v1/admin/rules/validations/run",
			"message":          gateErr.Message,
		}
		if gateErr.LatestRunID != "" {
			details["latestRunId"] = gateErr.LatestRunID
		} else {
			details["latestRunId"] = nil
		}
		if gateErr.LatestRunStatus != "" {
			details["latestRunStatus"] = gateErr.LatestRunStatus
		} else {
			details["latestRunStatus"] = nil
		}
		if gateErr.LatestRunAt != nil {
			details["latestRunAt"] = gateErr.LatestRunAt
		} else {
			details["latestRunAt"] = nil
		}
		httpx.WriteError(w, r, http.StatusConflict, "validation_required", gateErr.Message, details)
	case errors.Is(err, rules.ErrNotFound):
		httpx.WriteError(w, r, http.StatusNotFound, "not_found", "规则版本不存在", nil)
	default:
		h.logInternal(r, "rule service error", err)
		httpx.WriteError(w, r, http.StatusInternalServerError, "internal_error", "服务器内部错误", nil)
	}
}

func (h *handler) listRuleAlgorithms(w http.ResponseWriter, r *http.Request) {
	algorithms, err := h.rules.ListAlgorithms(r.Context())
	if err != nil {
		h.writeRulesError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, pageResponse[rules.Algorithm]{Items: algorithms, Total: len(algorithms)})
}

func (h *handler) listRuleVersions(w http.ResponseWriter, r *http.Request) {
	limit, offset, ok := parsePagination(w, r)
	if !ok {
		return
	}
	items, total, err := h.rules.ListRules(r.Context(), rules.ListFilter{
		Module: r.URL.Query().Get("module"), Status: r.URL.Query().Get("status"),
		Query: r.URL.Query().Get("query"), RuleKey: r.URL.Query().Get("ruleKey"), Limit: limit, Offset: offset,
	})
	if err != nil {
		h.writeRulesError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, pageResponse[rules.RuleVersion]{Items: items, Total: total})
}

// listRuleVersionSiblings returns every version sharing the rule key of the
// requested version, newest first. The rule detail drawer uses it to compare
// the displayed version with the preceding semantic version without guessing
// from a paginated list. Pages of 100 are stitched until the reported total is
// reached, so no version is omitted for long-lived rule keys.
func (h *handler) listRuleVersionSiblings(w http.ResponseWriter, r *http.Request) {
	current, err := h.rules.GetRule(r.Context(), routeParam(r, "id"))
	if err != nil {
		h.writeRulesError(w, r, err)
		return
	}
	const pageSize = 100
	items := make([]rules.RuleVersion, 0, 4)
	for offset := 0; ; offset += pageSize {
		page, total, err := h.rules.ListRules(r.Context(), rules.ListFilter{
			RuleKey: current.RuleKey, Limit: pageSize, Offset: offset,
		})
		if err != nil {
			h.writeRulesError(w, r, err)
			return
		}
		items = append(items, page...)
		if len(page) == 0 || len(items) >= total {
			break
		}
	}
	httpx.WriteJSON(w, http.StatusOK, pageResponse[rules.RuleVersion]{Items: items, Total: len(items)})
}

func (h *handler) createRuleVersion(w http.ResponseWriter, r *http.Request) {
	var req createRuleRequest
	if err := httpx.DecodeJSON(w, r, &req, h.cfg.MaxBodyBytes); err != nil {
		httpx.WriteError(w, r, http.StatusBadRequest, "invalid_request", "请求内容格式不正确", nil)
		return
	}
	created, err := h.rules.CreateRule(r.Context(), h.rulesActor(r), rules.RuleDraftInput{
		RuleKey: req.RuleKey, Name: req.Name, Module: req.Module, Version: req.Version,
		AlgorithmVersion: req.AlgorithmVersion, Scope: req.Scope, Description: req.Description,
		Params: req.Params, DataRefs: req.DataRefs, AffectedFields: req.AffectedFields, ChangeNote: req.ChangeNote,
	})
	if err != nil {
		h.writeRulesError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, created)
}

func (h *handler) getRuleVersion(w http.ResponseWriter, r *http.Request) {
	rule, err := h.rules.GetRule(r.Context(), routeParam(r, "id"))
	if err != nil {
		h.writeRulesError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, rule)
}

func (h *handler) updateRuleVersion(w http.ResponseWriter, r *http.Request) {
	var req updateRuleRequest
	if err := httpx.DecodeJSON(w, r, &req, h.cfg.MaxBodyBytes); err != nil {
		httpx.WriteError(w, r, http.StatusBadRequest, "invalid_request", "请求内容格式不正确", nil)
		return
	}
	updated, err := h.rules.UpdateRule(r.Context(), h.rulesActor(r), routeParam(r, "id"), rules.RulePatch{
		RuleKey: req.RuleKey, Name: req.Name, Module: req.Module, Version: req.Version,
		AlgorithmVersion: req.AlgorithmVersion, Scope: req.Scope, Description: req.Description,
		Params: req.Params, DataRefs: req.DataRefs, AffectedFields: req.AffectedFields, ChangeNote: req.ChangeNote,
	})
	if err != nil {
		h.writeRulesError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, updated)
}

func (h *handler) submitRuleVersion(w http.ResponseWriter, r *http.Request) {
	submitted, err := h.rules.SubmitRule(r.Context(), h.rulesActor(r), routeParam(r, "id"))
	if err != nil {
		h.writeRulesError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, submitted)
}

func (h *handler) reviewRuleVersion(w http.ResponseWriter, r *http.Request) {
	var req reviewRuleRequest
	if err := httpx.DecodeJSON(w, r, &req, h.cfg.MaxBodyBytes); err != nil {
		httpx.WriteError(w, r, http.StatusBadRequest, "invalid_request", "请求内容格式不正确", nil)
		return
	}
	reviewed, err := h.rules.ReviewRule(r.Context(), h.rulesActor(r), routeParam(r, "id"), req.Decision, req.Note)
	if err != nil {
		h.writeRulesError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, reviewed)
}

func (h *handler) rollbackRuleVersion(w http.ResponseWriter, r *http.Request) {
	var req ruleNoteRequest
	if err := httpx.DecodeJSON(w, r, &req, h.cfg.MaxBodyBytes); err != nil {
		httpx.WriteError(w, r, http.StatusBadRequest, "invalid_request", "请求内容格式不正确", nil)
		return
	}
	drafted, err := h.rules.RollbackRule(r.Context(), h.rulesActor(r), routeParam(r, "id"), req.Note)
	if err != nil {
		h.writeRulesError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, drafted)
}

func (h *handler) retireRuleVersion(w http.ResponseWriter, r *http.Request) {
	var req ruleNoteRequest
	if err := httpx.DecodeJSON(w, r, &req, h.cfg.MaxBodyBytes); err != nil {
		httpx.WriteError(w, r, http.StatusBadRequest, "invalid_request", "请求内容格式不正确", nil)
		return
	}
	retired, err := h.rules.RetireRule(r.Context(), h.rulesActor(r), routeParam(r, "id"), req.Note)
	if err != nil {
		h.writeRulesError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, retired)
}

func (h *handler) ruleVersionImpact(w http.ResponseWriter, r *http.Request) {
	impact, err := h.rules.Impact(r.Context(), routeParam(r, "id"))
	if err != nil {
		h.writeRulesError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, impact)
}

func (h *handler) listValidationCategories(w http.ResponseWriter, r *http.Request) {
	categories, err := h.rules.ListValidationCategories(r.Context())
	if err != nil {
		h.writeRulesError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, pageResponse[rules.ValidationCategory]{Items: categories, Total: len(categories)})
}

func (h *handler) runValidation(w http.ResponseWriter, r *http.Request) {
	var req runValidationRequest
	if err := httpx.DecodeJSON(w, r, &req, h.cfg.MaxBodyBytes); err != nil {
		httpx.WriteError(w, r, http.StatusBadRequest, "invalid_request", "请求内容格式不正确", nil)
		return
	}
	run, err := h.rules.RunValidation(r.Context(), h.rulesActor(r), req.Category, req.AlgorithmVersion)
	if err != nil {
		h.writeRulesError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, run)
}

func (h *handler) listValidationRuns(w http.ResponseWriter, r *http.Request) {
	limit, offset, ok := parsePagination(w, r)
	if !ok {
		return
	}
	items, total, err := h.rules.ListValidationRuns(r.Context(), r.URL.Query().Get("category"), limit, offset)
	if err != nil {
		h.writeRulesError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, pageResponse[rules.ValidationRun]{Items: items, Total: total})
}
