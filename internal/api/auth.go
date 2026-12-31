package api

import (
	"context"
	"errors"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"mingli.local/platform/internal/infrastructure/httpx"
	"mingli.local/platform/internal/modules/identity"
	"mingli.local/platform/internal/modules/profiles"
	samplemod "mingli.local/platform/internal/modules/samplecalc"
	baziCore "mingli.local/platform/pkg/core/bazi"
	calcore "mingli.local/platform/pkg/core/calendar"
	core "mingli.local/platform/pkg/core/samplecalc"
)

type contextKey string

const principalKey contextKey = "principal"

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type authResponse struct {
	User      identity.SessionUser `json:"user"`
	CSRFToken string               `json:"csrfToken"`
}

func cookieName(kind string) string {
	if kind == "admin" {
		return "mingli_admin_session"
	}
	return "mingli_session"
}

func (h *handler) login(kind string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req loginRequest
		if err := httpx.DecodeJSON(w, r, &req, h.cfg.MaxBodyBytes); err != nil {
			httpx.WriteError(w, r, http.StatusBadRequest, "invalid_request", "请求内容格式不正确", nil)
			return
		}
		email := identity.NormalizeEmail(req.Email)
		ip := clientIP(r)
		if h.loginThrottle != nil {
			if wait, blocked := h.loginThrottle.retryAfter(kind, email, ip); blocked {
				seconds := loginRetryAfterSeconds(wait)
				w.Header().Set("Retry-After", strconv.Itoa(seconds))
				h.logger.Warn("login throttled",
					"request_id", httpx.RequestIDFromContext(r.Context()),
					"kind", kind, "ip", ip, "retry_after_seconds", seconds)
				httpx.WriteError(w, r, http.StatusTooManyRequests, "too_many_attempts", "登录尝试过于频繁，请稍后再试", map[string]any{"retryAfterSeconds": seconds})
				return
			}
		}
		result, err := h.identity.Login(r.Context(), req.Email, req.Password, kind, identity.LoginMeta{
			Kind: kind, IP: clientIP(r), RequestID: httpx.RequestIDFromContext(r.Context()),
		})
		if err != nil {
			// Invalid credentials, disabled accounts and admin-role refusals count
			// as rejected attempts; internal failures must not lock users out.
			if h.loginThrottle != nil && (errors.Is(err, identity.ErrInvalidCredentials) || errors.Is(err, identity.ErrForbidden)) {
				h.loginThrottle.fail(kind, email, ip)
			}
			h.writeServiceError(w, r, err)
			return
		}
		if h.loginThrottle != nil {
			h.loginThrottle.succeed(kind, email, ip)
		}
		http.SetCookie(w, &http.Cookie{
			Name:     cookieName(kind),
			Value:    result.Token,
			Path:     "/",
			HttpOnly: true,
			Secure:   h.cfg.CookieSecure,
			SameSite: http.SameSiteLaxMode,
			MaxAge:   int(h.cfg.SessionTTL.Seconds()),
			Expires:  time.Now().Add(h.cfg.SessionTTL),
		})
		httpx.WriteJSON(w, http.StatusOK, authResponse{User: result.Principal.User, CSRFToken: result.Principal.CSRFToken})
	}
}

func (h *handler) logout(kind string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		principal := principalFromContext(r.Context())
		if err := h.identity.Logout(r.Context(), principal, identity.LoginMeta{
			Kind: kind, IP: clientIP(r), RequestID: httpx.RequestIDFromContext(r.Context()),
		}); err != nil {
			h.writeServiceError(w, r, err)
			return
		}
		http.SetCookie(w, &http.Cookie{
			Name: cookieName(kind), Value: "", Path: "/", HttpOnly: true, Secure: h.cfg.CookieSecure,
			SameSite: http.SameSiteLaxMode, MaxAge: -1, Expires: time.Unix(1, 0),
		})
		w.WriteHeader(http.StatusNoContent)
	}
}

func (h *handler) me(kind string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		principal := principalFromContext(r.Context())
		httpx.WriteJSON(w, http.StatusOK, authResponse{User: principal.User, CSRFToken: principal.CSRFToken})
	}
}

func (h *handler) requireSession(kind string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			cookie, err := r.Cookie(cookieName(kind))
			if err != nil || cookie.Value == "" {
				httpx.WriteError(w, r, http.StatusUnauthorized, "unauthenticated", "请先登录", nil)
				return
			}
			principal, err := h.identity.Authenticate(r.Context(), cookie.Value, kind)
			if err != nil {
				if errors.Is(err, identity.ErrForbidden) {
					httpx.WriteError(w, r, http.StatusForbidden, "forbidden", "当前账号没有所需权限", nil)
					return
				}
				if errors.Is(err, identity.ErrUnauthenticated) {
					httpx.WriteError(w, r, http.StatusUnauthorized, "unauthenticated", "登录状态已失效，请重新登录", nil)
					return
				}
				h.logInternal(r, "authenticate session", err)
				httpx.WriteError(w, r, http.StatusInternalServerError, "internal_error", "服务器内部错误", nil)
				return
			}
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), principalKey, principal)))
		})
	}
}

func (h *handler) requirePermission(code string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			principal := principalFromContext(r.Context())
			if !principal.HasPermission(code) {
				httpx.WriteError(w, r, http.StatusForbidden, "forbidden", "当前账号没有所需权限", nil)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func (h *handler) requireCSRF(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet, http.MethodHead, http.MethodOptions:
			next.ServeHTTP(w, r)
			return
		}
		principal := principalFromContext(r.Context())
		supplied := r.Header.Get("X-CSRF-Token")
		if !identity.CSRFTokensEqual(principal.CSRFToken, supplied) {
			httpx.WriteError(w, r, http.StatusForbidden, "csrf_invalid", "安全校验失败，请刷新页面后重试", nil)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func principalFromContext(ctx context.Context) identity.Principal {
	principal, _ := ctx.Value(principalKey).(identity.Principal)
	return principal
}

func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err == nil {
		return host
	}
	return strings.TrimSpace(r.RemoteAddr)
}

func (h *handler) logInternal(r *http.Request, operation string, err error) {
	requestID := "-"
	if r != nil {
		requestID = httpx.RequestIDFromContext(r.Context())
	}
	h.logger.Error(operation, "request_id", requestID, "error", err)
}

func (h *handler) writeServiceError(w http.ResponseWriter, r *http.Request, err error) {
	var validationErr *identity.ValidationError
	var profileValidationErr *profiles.ValidationError
	var calendarValidationErr *calcore.ValidationError
	var baziValidationErr *baziCore.ValidationError
	switch {
	case errors.As(err, &validationErr):
		httpx.WriteError(w, r, http.StatusUnprocessableEntity, "validation_failed", validationErr.Message, nil)
	case errors.As(err, &profileValidationErr):
		httpx.WriteError(w, r, http.StatusUnprocessableEntity, "validation_failed", profileValidationErr.Message, nil)
	case errors.As(err, &calendarValidationErr):
		httpx.WriteError(w, r, http.StatusUnprocessableEntity, "validation_failed", calendarValidationErr.Message, nil)
	case errors.As(err, &baziValidationErr):
		httpx.WriteError(w, r, http.StatusUnprocessableEntity, "validation_failed", baziValidationErr.Message, nil)
	case errors.Is(err, identity.ErrInvalidCredentials):
		httpx.WriteError(w, r, http.StatusUnauthorized, "invalid_credentials", "邮箱或密码错误", nil)
	case errors.Is(err, identity.ErrUnauthenticated):
		httpx.WriteError(w, r, http.StatusUnauthorized, "unauthenticated", "请先登录", nil)
	case errors.Is(err, identity.ErrForbidden):
		httpx.WriteError(w, r, http.StatusForbidden, "forbidden", "当前账号没有后台访问权限", nil)
	case errors.Is(err, identity.ErrEmailExists):
		httpx.WriteError(w, r, http.StatusConflict, "email_exists", "该邮箱已存在", nil)
	case errors.Is(err, identity.ErrLastSuperAdmin):
		httpx.WriteError(w, r, http.StatusConflict, "last_super_admin", "不能移除最后一个有效的超级管理员", nil)
	case errors.Is(err, identity.ErrNotFound):
		httpx.WriteError(w, r, http.StatusNotFound, "not_found", "记录不存在", nil)
	case errors.Is(err, profiles.ErrNotFound):
		httpx.WriteError(w, r, http.StatusNotFound, "not_found", "档案或记录不存在，或当前账号无权访问", nil)
	case errors.Is(err, profiles.ErrForbidden):
		httpx.WriteError(w, r, http.StatusForbidden, "forbidden", "当前账号没有执行此档案操作的权限", nil)
	case errors.Is(err, profiles.ErrUserNotFound):
		httpx.WriteError(w, r, http.StatusNotFound, "share_recipient_not_found", "被分享的用户不存在或已停用", nil)
	case errors.Is(err, profiles.ErrCannotShareOwner):
		httpx.WriteError(w, r, http.StatusUnprocessableEntity, "cannot_share_owner", "不能将档案分享给档案所有者本人", nil)
	case errors.Is(err, profiles.ErrEncryptionUnavailable):
		httpx.WriteError(w, r, http.StatusServiceUnavailable, "profile_encryption_unavailable", "人物档案加密尚未配置", nil)
	case errors.Is(err, samplemod.ErrNotFound):
		httpx.WriteError(w, r, http.StatusNotFound, "not_found", "记录不存在", nil)
	case errors.Is(err, core.ErrValueOutOfRange):
		httpx.WriteError(w, r, http.StatusUnprocessableEntity, "validation_failed", "输入数值超出允许范围", nil)
	case errors.Is(err, core.ErrNoteTooLong):
		httpx.WriteError(w, r, http.StatusUnprocessableEntity, "validation_failed", "备注不能超过 200 个字符", nil)
	default:
		h.logInternal(r, "service error", err)
		httpx.WriteError(w, r, http.StatusInternalServerError, "internal_error", "服务器内部错误", nil)
	}
}

// Keep route parameter helpers close to handlers.
func routeParam(r *http.Request, key string) string { return chi.URLParam(r, key) }
