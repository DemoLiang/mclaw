package kb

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

type CreateKBHandlerReq struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	OwnerType   string `json:"ownerType"`
	OwnerID     int64  `json:"ownerId"`
	WorkspaceID int64  `json:"workspaceId"`
}

type SetACLReq struct {
	ACLs []ACLReq `json:"acls"`
}

type SearchReq struct {
	Query string `json:"query"`
	TopK  int    `json:"topK,optional"`
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var req CreateKBHandlerReq
	if err := httpx.Parse(r, &req); err != nil {
		httpx.Error(w, err)
		return
	}
	userID := r.Context().Value(config.UserIDKey).(int64)
	kb, err := h.svc.CreateKB(r.Context(), userID, CreateKBReq{
		Name:        req.Name,
		Description: req.Description,
		OwnerType:   req.OwnerType,
		OwnerID:     req.OwnerID,
		WorkspaceID: req.WorkspaceID,
	})
	if err != nil {
		httpx.Error(w, err)
		return
	}
	httpx.OkJson(w, kb)
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(config.UserIDKey).(int64)
	kbs, err := h.svc.ListKBs(r.Context(), userID)
	if err != nil {
		httpx.Error(w, err)
		return
	}
	httpx.OkJson(w, kbs)
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(config.UserIDKey).(int64)
	kbID, _ := strconv.ParseInt(pathvar.Vars(r)["id"], 10, 64)
	kb, err := h.svc.GetKB(r.Context(), userID, kbID)
	if err != nil {
		httpx.Error(w, err)
		return
	}
	httpx.OkJson(w, kb)
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(config.UserIDKey).(int64)
	kbID, _ := strconv.ParseInt(pathvar.Vars(r)["id"], 10, 64)
	if err := h.svc.DeleteKB(r.Context(), userID, kbID); err != nil {
		httpx.Error(w, err)
		return
	}
	httpx.OkJson(w, map[string]string{"status": "ok"})
}

func (h *Handler) SetACL(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(config.UserIDKey).(int64)
	kbID, _ := strconv.ParseInt(pathvar.Vars(r)["id"], 10, 64)
	var req SetACLReq
	if err := httpx.Parse(r, &req); err != nil {
		httpx.Error(w, err)
		return
	}
	if err := h.svc.SetACL(r.Context(), userID, kbID, req.ACLs); err != nil {
		httpx.Error(w, err)
		return
	}
	httpx.OkJson(w, map[string]string{"status": "ok"})
}

func (h *Handler) UploadDocument(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(config.UserIDKey).(int64)
	kbID, _ := strconv.ParseInt(pathvar.Vars(r)["id"], 10, 64)

	file, header, err := r.FormFile("file")
	if err != nil {
		httpx.Error(w, err)
		return
	}
	defer file.Close()

	if err := h.svc.UploadDocument(r.Context(), userID, kbID, header.Filename, file); err != nil {
		httpx.Error(w, err)
		return
	}
	httpx.OkJson(w, map[string]string{"status": "processing"})
}

func (h *Handler) ListDocuments(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(config.UserIDKey).(int64)
	kbID, _ := strconv.ParseInt(pathvar.Vars(r)["id"], 10, 64)
	docs, err := h.svc.ListDocuments(r.Context(), userID, kbID)
	if err != nil {
		httpx.Error(w, err)
		return
	}
	httpx.OkJson(w, docs)
}

func (h *Handler) Search(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(config.UserIDKey).(int64)
	kbID, _ := strconv.ParseInt(pathvar.Vars(r)["id"], 10, 64)
	var req SearchReq
	if err := httpx.Parse(r, &req); err != nil {
		httpx.Error(w, err)
		return
	}
	if req.TopK == 0 {
		req.TopK = 5
	}
	chunks, err := h.svc.Search(r.Context(), userID, kbID, req.Query, req.TopK)
	if err != nil {
		httpx.Error(w, err)
		return
	}
	httpx.OkJson(w, chunks)
}
