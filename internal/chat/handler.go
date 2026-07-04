package chat

import (
	"fmt"
	"net/http"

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

type CreateConversationReq struct {
	AgentID int64 `json:"agentId"`
}

type ChatReq struct {
	ConversationID string `json:"conversationId"`
	Message        string `json:"message"`
}

func (h *Handler) CreateConversation(w http.ResponseWriter, r *http.Request) {
	var req CreateConversationReq
	if err := httpx.Parse(r, &req); err != nil {
		httpx.Error(w, err)
		return
	}
	userID := r.Context().Value(config.UserIDKey).(int64)
	conv, err := h.svc.CreateConversation(r.Context(), userID, req.AgentID)
	if err != nil {
		httpx.Error(w, err)
		return
	}
	httpx.OkJson(w, conv)
}

func (h *Handler) ListConversations(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(config.UserIDKey).(int64)
	convs, err := h.svc.ListConversations(r.Context(), userID)
	if err != nil {
		httpx.Error(w, err)
		return
	}
	httpx.OkJson(w, convs)
}

func (h *Handler) ListMessages(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(config.UserIDKey).(int64)
	convID := pathvar.Vars(r)["id"]
	msgs, err := h.svc.ListMessages(r.Context(), userID, convID)
	if err != nil {
		httpx.Error(w, err)
		return
	}
	httpx.OkJson(w, msgs)
}

func (h *Handler) Chat(w http.ResponseWriter, r *http.Request) {
	var req ChatReq
	if err := httpx.Parse(r, &req); err != nil {
		httpx.Error(w, err)
		return
	}
	userID := r.Context().Value(config.UserIDKey).(int64)

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	flusher, ok := w.(http.Flusher)
	if !ok {
		httpx.Error(w, fmt.Errorf("streaming not supported"))
		return
	}

	err := h.svc.Chat(r.Context(), userID, req.ConversationID, req.Message, func(token string) {
		fmt.Fprintf(w, "data: %s\n\n", token)
		flusher.Flush()
	})
	if err != nil {
		fmt.Fprintf(w, "event: error\ndata: %s\n\n", err.Error())
		flusher.Flush()
		return
	}
	fmt.Fprintf(w, "data: [DONE]\n\n")
	flusher.Flush()
}
