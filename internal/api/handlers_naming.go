package api

import (
	"net/http"

	"mingli.local/platform/internal/infrastructure/httpx"
)

// namingLexicon returns the read-only draft preview used by the naming module.
// It never reads or writes user profiles and contains no approved data.
func (h *handler) namingLexicon(w http.ResponseWriter, r *http.Request) {
	if h.naming == nil {
		httpx.WriteError(w, r, http.StatusServiceUnavailable, "naming_unavailable", "命名用字模块暂不可用", nil)
		return
	}
	w.Header().Set("Cache-Control", "private, no-store")
	httpx.WriteJSON(w, http.StatusOK, h.naming.Lexicon())
}
