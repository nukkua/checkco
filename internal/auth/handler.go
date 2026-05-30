package auth

import (
	"errors"
	"net/http"
	"time"

	"github.com/nukkua/checkco/internal/httpx"
)

type Handler struct {
	service    *Service
	cookieName string
}

func NewHandler(service *Service, cookieName string) *Handler {
	return &Handler{service: service, cookieName: cookieName}
}

type signupRequest struct {
	Email       string `json:"email"`
	Password    string `json:"password"`
	DisplayName string `json:"display_name"`
}
type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (h *Handler) Signup(w http.ResponseWriter, r *http.Request) {
	var req signupRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.Error(w, 400, "invalid_json", "Invalid JSON")
		return
	}
	res, err := h.service.Signup(r.Context(), req.Email, req.Password, req.DisplayName)
	if err != nil {
		h.writeAuthError(w, err)
		return
	}
	h.setCookie(w, res.SessionID, res.ExpiresAt)
	httpx.JSON(w, http.StatusCreated, map[string]any{"user": res.User})
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.Error(w, 400, "invalid_json", "Invalid JSON")
		return
	}
	res, err := h.service.Login(r.Context(), req.Email, req.Password)
	if err != nil {
		h.writeAuthError(w, err)
		return
	}
	h.setCookie(w, res.SessionID, res.ExpiresAt)
	httpx.JSON(w, http.StatusOK, map[string]any{"user": res.User})
}

func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(h.cookieName); err == nil {
		_ = h.service.Logout(r.Context(), c.Value)
	}
	h.clearCookie(w)
	httpx.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	u, ok := UserFromContext(r.Context())
	if !ok {
		httpx.Error(w, 401, "unauthorized", "Missing session")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"user": u})
}

func (h *Handler) setCookie(w http.ResponseWriter, value string, expires time.Time) {
	http.SetCookie(w, &http.Cookie{Name: h.cookieName, Value: value, Path: "/", Expires: expires, HttpOnly: true, Secure: true, SameSite: http.SameSiteNoneMode})
}
func (h *Handler) clearCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{Name: h.cookieName, Value: "", Path: "/", MaxAge: -1, HttpOnly: true, Secure: true, SameSite: http.SameSiteNoneMode})
}

func (h *Handler) writeAuthError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrInvalidInput):
		httpx.Error(w, 400, "invalid_input", "Email, display name, and password of at least 8 characters required")
	case errors.Is(err, ErrEmailExists):
		httpx.Error(w, 409, "email_exists", "Email already exists")
	case errors.Is(err, ErrInvalidCredentials):
		httpx.Error(w, 401, "invalid_credentials", "Invalid email or password")
	default:
		httpx.Error(w, 500, "internal_error", "Internal server error")
	}
}
