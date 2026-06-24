package user

import (
	"net/http"

	"github.com/DemoLiang/mclaw/internal/config"
	"github.com/zeromicro/go-zero/rest/httpx"
)

type Handler struct {
	svc Service
}

func NewHandler(svc Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	users, err := h.svc.ListUsers(r.Context())
	if err != nil {
		httpx.Error(w, err)
		return
	}
	httpx.OkJson(w, users)
}

func (h *Handler) ListWorkspaces(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(config.UserIDKey).(int64)
	ws, err := h.svc.ListUserWorkspaces(r.Context(), userID)
	if err != nil {
		httpx.Error(w, err)
		return
	}
	httpx.OkJson(w, ws)
}
