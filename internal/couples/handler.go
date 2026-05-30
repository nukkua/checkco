package couples

import (
	"errors"
	"net/http"

	"github.com/nukkua/checkco/internal/auth"
	"github.com/nukkua/checkco/internal/httpx"
)

type Handler struct{ service *Service }

func NewHandler(service *Service) *Handler { return &Handler{service: service} }

type inviteRequest struct {
	Email string `json:"email"`
}
type joinRequest struct {
	Token string `json:"token"`
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFromContext(r.Context())
	c, err := h.service.CreateCouple(r.Context(), u.ID)
	if err != nil {
		writeError(w, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, map[string]any{"couple": c})
}

func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFromContext(r.Context())
	c, members, err := h.service.MyCouple(r.Context(), u.ID)
	if err != nil {
		writeError(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"couple": c, "members": members})
}

func (h *Handler) Invite(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFromContext(r.Context())
	var req inviteRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.Error(w, 400, "invalid_json", "Invalid JSON")
		return
	}
	invite, err := h.service.Invite(r.Context(), u.ID, req.Email)
	if err != nil {
		writeError(w, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, map[string]any{"invite": invite})
}

func (h *Handler) ActiveInvite(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFromContext(r.Context())
	invite, err := h.service.ActiveInvite(r.Context(), u.ID)
	if err != nil {
		writeError(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"invite": invite})
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFromContext(r.Context())
	if err := h.service.DeleteCouple(r.Context(), u.ID); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) Join(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFromContext(r.Context())
	var req joinRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.Error(w, 400, "invalid_json", "Invalid JSON")
		return
	}
	c, err := h.service.Join(r.Context(), u.ID, u.Email, req.Token)
	if err != nil {
		writeError(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"couple": c})
}

func writeError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrInvalidInput):
		httpx.Error(w, 400, "invalid_input", "Invalid input")
	case errors.Is(err, ErrAlreadyInCouple):
		httpx.Error(w, 409, "already_in_couple", "User already belongs to a couple")
	case errors.Is(err, ErrCoupleFull):
		httpx.Error(w, 409, "couple_full", "Couple already has two members")
	case errors.Is(err, ErrInviteNotFound):
		httpx.Error(w, 404, "invite_not_found", "Invite not found")
	case errors.Is(err, ErrInviteEmail):
		httpx.Error(w, 502, "invite_email_failed", "Invite created but email could not be sent")
	case errors.Is(err, ErrNotFound):
		httpx.Error(w, 404, "couple_not_found", "Couple not found")
	default:
		httpx.Error(w, 500, "internal_error", "Internal server error")
	}
}
