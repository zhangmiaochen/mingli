package api

import (
	"net/http"

	"mingli.local/platform/internal/infrastructure/httpx"
	baziCore "mingli.local/platform/pkg/core/bazi"
)

// baziChart computes one read-only BaZi preview chart. It never reads or writes
// user profiles, calculation records or reference data, and it does not require
// CSRF because no server state changes.
func (h *handler) baziChart(w http.ResponseWriter, r *http.Request) {
	if h.bazi == nil {
		httpx.WriteError(w, r, http.StatusServiceUnavailable, "bazi_unavailable", "八字排盘模块暂不可用", nil)
		return
	}
	var input baziCore.Input
	if err := httpx.DecodeJSON(w, r, &input, h.cfg.MaxBodyBytes); err != nil {
		httpx.WriteError(w, r, http.StatusBadRequest, "invalid_request", "请求内容格式不正确", nil)
		return
	}
	result, err := h.bazi.Calculate(input)
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "private, no-store")
	httpx.WriteJSON(w, http.StatusOK, result)
}
