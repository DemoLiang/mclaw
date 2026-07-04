package auth

import (
	"net/http"

	"github.com/DemoLiang/mclaw/internal/config"
	"github.com/zeromicro/go-zero/rest/httpx"
)

type CallbackReq struct {
	Provider string `form:"provider"`
	Code     string `form:"code"`
	State    string `form:"state"`
}

type RefreshReq struct {
	RefreshToken string `json:"refreshToken"`
}

type Handler struct {
	svc Service
}

func NewHandler(svc Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) LoginURL(w http.ResponseWriter, r *http.Request) {
	provider := r.URL.Query().Get("provider")
	url, state, err := h.svc.GetLoginURL(r.Context(), provider)
	if err != nil {
		httpx.Error(w, err)
		return
	}
	httpx.OkJson(w, map[string]string{"url": url, "state": state})
}

func (h *Handler) Callback(w http.ResponseWriter, r *http.Request) {
	var req CallbackReq
	if err := httpx.Parse(r, &req); err != nil {
		httpx.Error(w, err)
		return
	}
	result, err := h.svc.HandleCallback(r.Context(), req.Provider, req.Code, req.State)
	if err != nil {
		httpx.Error(w, err)
		return
	}
	httpx.OkJson(w, result)
}

func (h *Handler) Refresh(w http.ResponseWriter, r *http.Request) {
	var req RefreshReq
	if err := httpx.Parse(r, &req); err != nil {
		httpx.Error(w, err)
		return
	}
	pair, err := h.svc.Refresh(r.Context(), req.RefreshToken)
	if err != nil {
		httpx.Error(w, err)
		return
	}
	httpx.OkJson(w, pair)
}

func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(config.UserIDKey).(int64)
	u, err := h.svc.Me(r.Context(), userID)
	if err != nil {
		httpx.Error(w, err)
		return
	}
	httpx.OkJson(w, u)
}
