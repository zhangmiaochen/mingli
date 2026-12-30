package api

import (
	"net/http"
	"time"

	"mingli.local/platform/internal/infrastructure/httpx"
	samplemod "mingli.local/platform/internal/modules/samplecalc"
	core "mingli.local/platform/pkg/core/samplecalc"
)

type sampleResponse struct {
	ID               string      `json:"id"`
	UserID           string      `json:"userId"`
	Input            core.Input  `json:"input"`
	Output           core.Output `json:"output"`
	AlgorithmVersion string      `json:"algorithmVersion"`
	RuleVersion      string      `json:"ruleVersion"`
	CreatedAt        time.Time   `json:"createdAt"`
}

func toSampleResponse(item samplemod.Calculation) sampleResponse {
	return sampleResponse{
		ID: item.ID, UserID: item.UserID, Input: item.Input, Output: item.Output,
		AlgorithmVersion: item.AlgorithmVersion, RuleVersion: item.RuleVersion, CreatedAt: item.CreatedAt,
	}
}

func (h *handler) createSampleCalculation(w http.ResponseWriter, r *http.Request) {
	var input core.Input
	if err := httpx.DecodeJSON(w, r, &input, h.cfg.MaxBodyBytes); err != nil {
		httpx.WriteError(w, r, http.StatusBadRequest, "invalid_request", "请求内容格式不正确", nil)
		return
	}
	principal := principalFromContext(r.Context())
	item, err := h.sample.Create(r.Context(), principal.User.ID, input, samplemod.CreateMeta{
		RequestID: httpx.RequestIDFromContext(r.Context()), IP: clientIP(r), Email: principal.User.Email,
	})
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, toSampleResponse(item))
}

func (h *handler) listSampleCalculations(w http.ResponseWriter, r *http.Request) {
	limit, offset, ok := parsePagination(w, r)
	if !ok {
		return
	}
	principal := principalFromContext(r.Context())
	items, total, err := h.sample.List(r.Context(), principal.User.ID, limit, offset)
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}
	out := make([]sampleResponse, 0, len(items))
	for _, item := range items {
		out = append(out, toSampleResponse(item))
	}
	httpx.WriteJSON(w, http.StatusOK, pageResponse[sampleResponse]{Items: out, Total: total})
}

func (h *handler) getSampleCalculation(w http.ResponseWriter, r *http.Request) {
	principal := principalFromContext(r.Context())
	item, err := h.sample.Get(r.Context(), principal.User.ID, routeParam(r, "id"))
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, toSampleResponse(item))
}
