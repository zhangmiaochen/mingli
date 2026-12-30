package api

import (
	"net/http"
	"strconv"
	"time"

	"mingli.local/platform/internal/infrastructure/httpx"
	core "mingli.local/platform/pkg/core/calendar"
)

func (h *handler) solarTerms(w http.ResponseWriter, r *http.Request) {
	year := time.Now().UTC().Year()
	if raw := r.URL.Query().Get("year"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil {
			httpx.WriteError(w, r, http.StatusBadRequest, "invalid_request", "年份参数不正确", nil)
			return
		}
		year = parsed
	}
	terms, err := core.SolarTerms(year)
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, pageResponse[core.SolarTerm]{Items: terms, Total: len(terms)})
}
