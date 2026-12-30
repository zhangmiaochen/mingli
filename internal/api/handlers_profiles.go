package api

import (
	"net/http"

	"mingli.local/platform/internal/infrastructure/httpx"
	"mingli.local/platform/internal/modules/profiles"
	core "mingli.local/platform/pkg/core/calendar"
)

type createProfileRequest struct {
	DisplayName  string                    `json:"displayName"`
	Relationship string                    `json:"relationship"`
	Gender       string                    `json:"gender"`
	Notes        string                    `json:"notes"`
	Birth        profiles.BirthInfoPayload `json:"birth"`
}

type addBirthInfoRequest struct {
	Birth profiles.BirthInfoPayload `json:"birth"`
}

type shareProfileRequest struct {
	Email  string `json:"email"`
	Access string `json:"access"`
}

type profileDetailResponse struct {
	profiles.Profile
	Calendar      *core.Result `json:"calendar,omitempty"`
	CalendarError string       `json:"calendarError,omitempty"`
}

func (h *handler) actorFromRequest(r *http.Request) profiles.Actor {
	principal := principalFromContext(r.Context())
	return profiles.Actor{
		UserID: principal.User.ID, Email: principal.User.Email,
		RequestID: httpx.RequestIDFromContext(r.Context()), IP: clientIP(r),
	}
}

func (h *handler) toProfileDetail(profile profiles.Profile) profileDetailResponse {
	detail := profileDetailResponse{Profile: profile}
	// New birth versions carry an authenticated, immutable result snapshot.
	// Only pre-migration legacy rows fall back to computing from the stored
	// input; those rows have no rule-version attribution for impact analysis.
	if profile.CurrentBirth.Calendar != nil {
		detail.Calendar = profile.CurrentBirth.Calendar
		return detail
	}
	converted, err := core.Convert(profile.CurrentBirth.Payload.Calendar)
	if err != nil {
		detail.CalendarError = err.Error()
	} else {
		detail.Calendar = &converted
	}
	return detail
}

func (h *handler) profileUnavailable(w http.ResponseWriter, r *http.Request) bool {
	if h.profiles == nil {
		httpx.WriteError(w, r, http.StatusServiceUnavailable, "profile_encryption_unavailable", "人物档案加密尚未配置，请设置 DATA_ENCRYPTION_KEY", nil)
		return true
	}
	return false
}

func (h *handler) previewCalendar(w http.ResponseWriter, r *http.Request) {
	var input core.Input
	if err := httpx.DecodeJSON(w, r, &input, h.cfg.MaxBodyBytes); err != nil {
		httpx.WriteError(w, r, http.StatusBadRequest, "invalid_request", "请求内容格式不正确", nil)
		return
	}
	result, err := core.Convert(input)
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, result)
}

func (h *handler) listProfiles(w http.ResponseWriter, r *http.Request) {
	if h.profileUnavailable(w, r) {
		return
	}
	principal := principalFromContext(r.Context())
	items, err := h.profiles.List(r.Context(), principal.User.ID)
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, pageResponse[profiles.Profile]{Items: items, Total: len(items)})
}

func (h *handler) createProfile(w http.ResponseWriter, r *http.Request) {
	if h.profileUnavailable(w, r) {
		return
	}
	var req createProfileRequest
	if err := httpx.DecodeJSON(w, r, &req, h.cfg.MaxBodyBytes); err != nil {
		httpx.WriteError(w, r, http.StatusBadRequest, "invalid_request", "请求内容格式不正确", nil)
		return
	}
	profile, err := h.profiles.Create(r.Context(), h.actorFromRequest(r), req.DisplayName, req.Relationship, req.Gender, req.Notes, req.Birth)
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, h.toProfileDetail(profile))
}

func (h *handler) getProfile(w http.ResponseWriter, r *http.Request) {
	if h.profileUnavailable(w, r) {
		return
	}
	principal := principalFromContext(r.Context())
	profile, err := h.profiles.Get(r.Context(), principal.User.ID, routeParam(r, "id"))
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, h.toProfileDetail(profile))
}

func (h *handler) updateProfile(w http.ResponseWriter, r *http.Request) {
	if h.profileUnavailable(w, r) {
		return
	}
	var patch profiles.ProfilePatch
	if err := httpx.DecodeJSON(w, r, &patch, h.cfg.MaxBodyBytes); err != nil {
		httpx.WriteError(w, r, http.StatusBadRequest, "invalid_request", "请求内容格式不正确", nil)
		return
	}
	profile, err := h.profiles.Update(r.Context(), h.actorFromRequest(r), routeParam(r, "id"), patch)
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, h.toProfileDetail(profile))
}

func (h *handler) deleteProfile(w http.ResponseWriter, r *http.Request) {
	if h.profileUnavailable(w, r) {
		return
	}
	if err := h.profiles.Delete(r.Context(), h.actorFromRequest(r), routeParam(r, "id")); err != nil {
		h.writeServiceError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *handler) listBirthInfos(w http.ResponseWriter, r *http.Request) {
	if h.profileUnavailable(w, r) {
		return
	}
	principal := principalFromContext(r.Context())
	items, err := h.profiles.ListBirthInfos(r.Context(), principal.User.ID, routeParam(r, "id"))
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, pageResponse[profiles.BirthInfo]{Items: items, Total: len(items)})
}

func (h *handler) addBirthInfo(w http.ResponseWriter, r *http.Request) {
	if h.profileUnavailable(w, r) {
		return
	}
	var req addBirthInfoRequest
	if err := httpx.DecodeJSON(w, r, &req, h.cfg.MaxBodyBytes); err != nil {
		httpx.WriteError(w, r, http.StatusBadRequest, "invalid_request", "请求内容格式不正确", nil)
		return
	}
	profile, err := h.profiles.AddBirthInfo(r.Context(), h.actorFromRequest(r), routeParam(r, "id"), req.Birth)
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, h.toProfileDetail(profile))
}

func (h *handler) listProfileShares(w http.ResponseWriter, r *http.Request) {
	if h.profileUnavailable(w, r) {
		return
	}
	principal := principalFromContext(r.Context())
	items, err := h.profiles.ListShares(r.Context(), principal.User.ID, routeParam(r, "id"))
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, pageResponse[profiles.Share]{Items: items, Total: len(items)})
}

func (h *handler) shareProfile(w http.ResponseWriter, r *http.Request) {
	if h.profileUnavailable(w, r) {
		return
	}
	var req shareProfileRequest
	if err := httpx.DecodeJSON(w, r, &req, h.cfg.MaxBodyBytes); err != nil {
		httpx.WriteError(w, r, http.StatusBadRequest, "invalid_request", "请求内容格式不正确", nil)
		return
	}
	share, err := h.profiles.Share(r.Context(), h.actorFromRequest(r), routeParam(r, "id"), req.Email, req.Access)
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, share)
}

func (h *handler) revokeProfileShare(w http.ResponseWriter, r *http.Request) {
	if h.profileUnavailable(w, r) {
		return
	}
	if err := h.profiles.RevokeShare(r.Context(), h.actorFromRequest(r), routeParam(r, "id"), routeParam(r, "granteeId")); err != nil {
		h.writeServiceError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
