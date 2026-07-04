package user

import (
	"net/http"
	"strconv"

	"github.com/DemoLiang/mclaw/internal/config"
	"github.com/zeromicro/go-zero/rest/httpx"
	"github.com/zeromicro/go-zero/rest/pathvar"
)

type Handler struct {
	svc Service
}

type CreateWorkspaceReq struct {
	Name string `json:"name"`
	Slug string `json:"slug,optional"`
	Type string `json:"type,optional"`
}

type AddMemberReq struct {
	UserID int64  `json:"userId"`
	Role   string `json:"role"`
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

func (h *Handler) CreateWorkspace(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(config.UserIDKey).(int64)
	var req CreateWorkspaceReq
	if err := httpx.Parse(r, &req); err != nil {
		httpx.Error(w, err)
		return
	}
	ws, err := h.svc.CreateWorkspace(r.Context(), userID, req.Name, req.Slug, req.Type)
	if err != nil {
		httpx.Error(w, err)
		return
	}
	httpx.OkJson(w, ws)
}

func (h *Handler) AddMember(w http.ResponseWriter, r *http.Request) {
	workspaceID, _ := strconv.ParseInt(pathvar.Vars(r)["id"], 10, 64)
	var req AddMemberReq
	if err := httpx.Parse(r, &req); err != nil {
		httpx.Error(w, err)
		return
	}
	if err := h.svc.AddWorkspaceMember(r.Context(), workspaceID, req.UserID, req.Role); err != nil {
		httpx.Error(w, err)
		return
	}
	httpx.OkJson(w, map[string]string{"status": "ok"})
}
