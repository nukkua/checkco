package tasks

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/nukkua/checkco/internal/auth"
	"github.com/nukkua/checkco/internal/httpx"
	"github.com/nukkua/checkco/internal/realtime"
)

type Handler struct {
	service   *Service
	broker    *realtime.Broker
	uploadDir string
}

func NewHandler(service *Service, broker *realtime.Broker, uploadDir string) *Handler {
	return &Handler{service: service, broker: broker, uploadDir: uploadDir}
}

type createRequest struct {
	Title           string `json:"title"`
	Description     string `json:"description"`
	Period          string `json:"period"`
	PriceCents      int64  `json:"price_cents"`
	CompletionLimit int64  `json:"completion_limit"`
}
type stateRequest struct {
	Done *bool `json:"done"`
	Paid *bool `json:"paid"`
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFromContext(r.Context())
	var req createRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.Error(w, 400, "invalid_json", "Invalid JSON")
		return
	}
	t, err := h.service.Create(r.Context(), u.ID, CreateInput(req))
	if err != nil {
		h.writeError(w, err)
		return
	}
	h.broker.Publish(realtime.Event{Type: "task.created", ActorID: u.ID, CoupleID: t.CoupleID, TaskID: t.ID})
	httpx.JSON(w, 201, map[string]any{"task": t})
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFromContext(r.Context())
	items, err := h.service.List(r.Context(), u.ID, r.URL.Query().Get("period"))
	if err != nil {
		h.writeError(w, err)
		return
	}
	httpx.JSON(w, 200, map[string]any{"tasks": items})
}

func (h *Handler) Done(w http.ResponseWriter, r *http.Request) { h.state(w, r, true) }
func (h *Handler) Paid(w http.ResponseWriter, r *http.Request) { h.state(w, r, false) }
func (h *Handler) state(w http.ResponseWriter, r *http.Request, done bool) {
	u, _ := auth.UserFromContext(r.Context())
	taskID, instanceID, ok := ids(w, r)
	if !ok {
		return
	}
	var req stateRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.Error(w, 400, "invalid_json", "Invalid JSON")
		return
	}
	val := true
	if done && req.Done != nil {
		val = *req.Done
	}
	if !done && req.Paid != nil {
		val = *req.Paid
	}
	var err error
	if done {
		err = h.service.SetDone(r.Context(), u.ID, taskID, instanceID, val)
	} else {
		err = h.service.SetPaid(r.Context(), u.ID, taskID, instanceID, val)
	}
	if err != nil {
		h.writeError(w, err)
		return
	}
	items, _ := h.service.List(r.Context(), u.ID, "")
	var coupleID int64
	for _, it := range items {
		if it.ID == taskID {
			coupleID = it.CoupleID
			break
		}
	}
	if coupleID != 0 {
		typ := "task.paid"
		if done {
			typ = "task.done"
		}
		h.broker.Publish(realtime.Event{Type: typ, ActorID: u.ID, CoupleID: coupleID, TaskID: taskID})
	}
	httpx.JSON(w, 200, map[string]string{"status": "ok"})
}

func (h *Handler) Upload(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFromContext(r.Context())
	taskID, err := strconv.ParseInt(chi.URLParam(r, "taskID"), 10, 64)
	if err != nil {
		httpx.Error(w, 400, "invalid_input", "Invalid task id")
		return
	}
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		httpx.Error(w, 400, "invalid_input", "Invalid multipart form")
		return
	}
	file, hdr, err := r.FormFile("file")
	if err != nil {
		httpx.Error(w, 400, "invalid_input", "Missing file")
		return
	}
	defer file.Close()
	ct := hdr.Header.Get("Content-Type")
	if ct != "image/png" && ct != "application/pdf" {
		httpx.Error(w, 400, "invalid_input", "Only PNG or PDF allowed")
		return
	}
	if err := os.MkdirAll(h.uploadDir, 0755); err != nil {
		httpx.Error(w, 500, "internal_error", "Internal server error")
		return
	}
	name := fmt.Sprintf("%d-%d-%s", taskID, time.Now().UnixNano(), safe(hdr.Filename))
	path := filepath.Join(h.uploadDir, name)
	out, err := os.Create(path)
	if err != nil {
		httpx.Error(w, 500, "internal_error", "Internal server error")
		return
	}
	defer out.Close()
	size, err := io.Copy(out, io.LimitReader(file, 10<<20))
	if err != nil {
		httpx.Error(w, 500, "internal_error", "Internal server error")
		return
	}
	a, err := h.service.AddAttachment(r.Context(), u.ID, taskID, hdr.Filename, path, ct, size)
	if err != nil {
		h.writeError(w, err)
		return
	}
	httpx.JSON(w, 201, map[string]any{"attachment": a})
}

func (h *Handler) Debts(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFromContext(r.Context())
	items, err := h.service.List(r.Context(), u.ID, "")
	if err != nil {
		h.writeError(w, err)
		return
	}
	var total int64
	for _, it := range items {
		total += it.DebtCents
	}
	httpx.JSON(w, 200, map[string]any{"debt_cents": total, "tasks": items})
}

func (h *Handler) Events(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFromContext(r.Context())
	coupleID, err := h.service.repo.CoupleIDForUser(r.Context(), u.ID)
	if err != nil {
		h.writeError(w, err)
		return
	}
	ch, unsub := h.broker.Subscribe(coupleID)
	defer unsub()
	realtime.ServeSSE(w, r, ch)
}

func ids(w http.ResponseWriter, r *http.Request) (int64, int64, bool) {
	t, e1 := strconv.ParseInt(chi.URLParam(r, "taskID"), 10, 64)
	i, e2 := strconv.ParseInt(chi.URLParam(r, "instanceID"), 10, 64)
	if e1 != nil || e2 != nil {
		httpx.Error(w, 400, "invalid_input", "Invalid id")
		return 0, 0, false
	}
	return t, i, true
}
func safe(s string) string { s = filepath.Base(s); s = strings.ReplaceAll(s, " ", "_"); return s }

func (h *Handler) writeError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrInvalidInput):
		httpx.Error(w, 400, "invalid_input", "Invalid input")
	case errors.Is(err, ErrForbidden):
		httpx.Error(w, 403, "forbidden", "Only creator can change task state")
	case errors.Is(err, ErrNotFound):
		httpx.Error(w, 404, "not_found", "Not found")
	default:
		httpx.Error(w, 500, "internal_error", "Internal server error")
	}
}
