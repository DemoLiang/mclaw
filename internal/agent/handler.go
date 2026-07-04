package agent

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

func NewHandler(svc Service) *Handler {
	return &Handler{svc: svc}
}

type CreateAgentReq struct {
	Name         string `json:"name"`
	Description  string `json:"description,optional"`
	SystemPrompt string `json:"systemPrompt,optional"`
	ModelName    string `json:"modelName,optional"`
	WorkspaceID  int64  `json:"workspaceId"`
	PrimaryKBID  *int64 `json:"primaryKbId,optional"`
}

type UpdateAgentReq struct {
	Name         string `json:"name"`
	Description  string `json:"description,optional"`
	SystemPrompt string `json:"systemPrompt,optional"`
	ModelName    string `json:"modelName,optional"`
	PrimaryKBID  *int64 `json:"primaryKbId,optional"`
	Enabled      bool   `json:"enabled"`
}

type BindKBsReq struct {
	KBIDs []int64 `json:"kbIds"`
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var req CreateAgentReq
	if err := httpx.Parse(r, &req); err != nil {
		httpx.Error(w, err)
		return
	}
	userID := r.Context().Value(config.UserIDKey).(int64)
	a, err := h.svc.Create(r.Context(), userID, CreateReq{
		Name:         req.Name,
		Description:  req.Description,
		SystemPrompt: req.SystemPrompt,
		ModelName:    req.ModelName,
		WorkspaceID:  req.WorkspaceID,
		PrimaryKBID:  req.PrimaryKBID,
	})
	if err != nil {
		httpx.Error(w, err)
		return
	}
	httpx.OkJson(w, a)
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(config.UserIDKey).(int64)
	agents, err := h.svc.List(r.Context(), userID)
	if err != nil {
		httpx.Error(w, err)
		return
	}
	httpx.OkJson(w, agents)
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(config.UserIDKey).(int64)
	agentID, _ := strconv.ParseInt(pathvar.Vars(r)["id"], 10, 64)
	a, err := h.svc.Get(r.Context(), userID, agentID)
	if err != nil {
		httpx.Error(w, err)
		return
	}
	httpx.OkJson(w, a)
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(config.UserIDKey).(int64)
	id, _ := strconv.ParseInt(pathvar.Vars(r)["id"], 10, 64)
	var req UpdateAgentReq
	if err := httpx.Parse(r, &req); err != nil {
		httpx.Error(w, err)
		return
	}
	if err := h.svc.Update(r.Context(), userID, UpdateReq{
		ID:           id,
		Name:         req.Name,
		Description:  req.Description,
		SystemPrompt: req.SystemPrompt,
		ModelName:    req.ModelName,
		PrimaryKBID:  req.PrimaryKBID,
		Enabled:      req.Enabled,
	}); err != nil {
		httpx.Error(w, err)
		return
	}
	httpx.OkJson(w, map[string]string{"status": "ok"})
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(config.UserIDKey).(int64)
	agentID, _ := strconv.ParseInt(pathvar.Vars(r)["id"], 10, 64)
	if err := h.svc.Delete(r.Context(), userID, agentID); err != nil {
		httpx.Error(w, err)
		return
	}
	httpx.OkJson(w, map[string]string{"status": "ok"})
}

func (h *Handler) BindKBs(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(config.UserIDKey).(int64)
	agentID, _ := strconv.ParseInt(pathvar.Vars(r)["id"], 10, 64)
	var req BindKBsReq
	if err := httpx.Parse(r, &req); err != nil {
		httpx.Error(w, err)
		return
	}
	if err := h.svc.BindKBs(r.Context(), userID, agentID, req.KBIDs); err != nil {
		httpx.Error(w, err)
		return
	}
	httpx.OkJson(w, map[string]string{"status": "ok"})
}

func (h *Handler) ListKBBindings(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(config.UserIDKey).(int64)
	agentID, _ := strconv.ParseInt(pathvar.Vars(r)["id"], 10, 64)
	ids, err := h.svc.GetKBBindings(r.Context(), userID, agentID)
	if err != nil {
		httpx.Error(w, err)
		return
	}
	httpx.OkJson(w, ids)
}
