package kb

import (
	"context"
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"time"

	"github.com/DemoLiang/mclaw/internal/user"
	"github.com/DemoLiang/mclaw/pkg/errors"
	"github.com/DemoLiang/mclaw/pkg/filestore"
)

type Service interface {
	CreateKB(ctx context.Context, userID int64, req CreateKBReq) (*KnowledgeBase, error)
	GetKB(ctx context.Context, userID int64, kbID int64) (*KnowledgeBase, error)
	ListKBs(ctx context.Context, userID int64) ([]KnowledgeBase, error)
	DeleteKB(ctx context.Context, userID int64, kbID int64) error
	SetACL(ctx context.Context, userID int64, kbID int64, acls []ACLReq) error
	UploadDocument(ctx context.Context, userID int64, kbID int64, filename string, reader io.Reader) error
	ListDocuments(ctx context.Context, userID int64, kbID int64) ([]Document, error)
	Search(ctx context.Context, userID int64, kbID int64, query string, topK int) ([]Chunk, error)
}

type CreateKBReq struct {
	Name        string
	Description string
	OwnerType   string
	OwnerID     int64
	WorkspaceID int64
}

type ACLReq struct {
	SubjectType string
	SubjectID   string
	Permission  string
}

type service struct {
	repo     Repo
	userSvc  user.Service
	store    filestore.Store
	embedder Embedder
	checker  *ACLChecker
}

func NewService(repo Repo, userSvc user.Service, store filestore.Store, embedder Embedder) Service {
	return &service{
		repo:     repo,
		userSvc:  userSvc,
		store:    store,
		embedder: embedder,
		checker:  NewACLChecker(userSvc),
	}
}

func (s *service) CreateKB(ctx context.Context, userID int64, req CreateKBReq) (*KnowledgeBase, error) {
	kb := &KnowledgeBase{
		Name:        req.Name,
		Description: req.Description,
		OwnerType:   req.OwnerType,
		OwnerID:     req.OwnerID,
		WorkspaceID: req.WorkspaceID,
		Status:      "active",
	}
	if kb.OwnerType == "" {
		kb.OwnerType = "user"
		kb.OwnerID = userID
	}
	id, err := s.repo.CreateKB(ctx, kb)
	if err != nil {
		return nil, errors.New("err.kb.create_failed", err.Error())
	}
	return s.repo.GetKB(ctx, id)
}

func (s *service) GetKB(ctx context.Context, userID int64, kbID int64) (*KnowledgeBase, error) {
	u, _ := s.userSvc.GetUser(ctx, userID)
	kb, err := s.repo.GetKB(ctx, kbID)
	if err != nil {
		return nil, errors.New("err.kb.not_found", "knowledge base not found")
	}
	acls, _ := s.repo.ListACLsByKB(ctx, kbID)
	if !s.checker.CanReadKB(ctx, u, kb, acls) {
		return nil, errors.New("err.kb.forbidden", "no permission")
	}
	return kb, nil
}

func (s *service) ListKBs(ctx context.Context, userID int64) ([]KnowledgeBase, error) {
	ws, err := s.userSvc.ListUserWorkspaces(ctx, userID)
	if err != nil {
		return nil, err
	}
	var result []KnowledgeBase
	u, _ := s.userSvc.GetUser(ctx, userID)
	seen := make(map[int64]bool)
	for _, w := range ws {
		kbs, err := s.repo.ListKBsByWorkspace(ctx, w.ID)
		if err != nil {
			continue
		}
		for _, kb := range kbs {
			if seen[kb.ID] {
				continue
			}
			acls, _ := s.repo.ListACLsByKB(ctx, kb.ID)
			if s.checker.CanReadKB(ctx, u, &kb, acls) {
				seen[kb.ID] = true
				result = append(result, kb)
			}
		}
	}
	return result, nil
}

func (s *service) DeleteKB(ctx context.Context, userID int64, kbID int64) error {
	kb, err := s.GetKB(ctx, userID, kbID)
	if err != nil {
		return err
	}
	u, _ := s.userSvc.GetUser(ctx, userID)
	acls, _ := s.repo.ListACLsByKB(ctx, kbID)
	if !s.checker.CanWriteKB(ctx, u, kb, acls) {
		return errors.New("err.kb.forbidden", "no permission")
	}
	return s.repo.DeleteKB(ctx, kbID)
}

func (s *service) SetACL(ctx context.Context, userID int64, kbID int64, acls []ACLReq) error {
	kb, err := s.GetKB(ctx, userID, kbID)
	if err != nil {
		return err
	}
	u, _ := s.userSvc.GetUser(ctx, userID)
	existing, _ := s.repo.ListACLsByKB(ctx, kbID)
	if !s.checker.CanWriteKB(ctx, u, kb, existing) {
		return errors.New("err.kb.forbidden", "no permission")
	}
	for _, acl := range acls {
		if err := s.repo.CreateACL(ctx, &KBACL{
			KBID:        kbID,
			SubjectType: acl.SubjectType,
			SubjectID:   acl.SubjectID,
			Permission:  acl.Permission,
		}); err != nil {
			return err
		}
	}
	return nil
}

func (s *service) UploadDocument(ctx context.Context, userID int64, kbID int64, filename string, reader io.Reader) error {
	kb, err := s.GetKB(ctx, userID, kbID)
	if err != nil {
		return err
	}
	u, _ := s.userSvc.GetUser(ctx, userID)
	acls, _ := s.repo.ListACLsByKB(ctx, kbID)
	if !s.checker.CanWriteKB(ctx, u, kb, acls) {
		return errors.New("err.kb.forbidden", "no permission")
	}

	if !isAllowedFile(filename) {
		return errors.New("err.kb.invalid_file", "file type not allowed")
	}

	relativePath := fmt.Sprintf("kb/%d/%d-%s", kbID, time.Now().Unix(), filepath.Base(filename))
	fullPath, err := s.store.Save(relativePath, reader)
	if err != nil {
		return errors.New("err.kb.file_save_failed", err.Error())
	}

	docID, err := s.repo.CreateDocument(ctx, &Document{
		KBID:     kbID,
		Filename: filename,
		FilePath: relativePath,
		Status:   "pending",
	})
	if err != nil {
		return err
	}

	go s.processDocument(context.Background(), kbID, docID, fullPath)
	return nil
}

func isAllowedFile(name string) bool {
	ext := strings.ToLower(filepath.Ext(name))
	switch ext {
	case ".txt", ".pdf", ".doc", ".docx", ".md", ".html", ".htm":
		return true
	}
	return false
}

func (s *service) ListDocuments(ctx context.Context, userID int64, kbID int64) ([]Document, error) {
	if _, err := s.GetKB(ctx, userID, kbID); err != nil {
		return nil, err
	}
	return s.repo.ListDocumentsByKB(ctx, kbID)
}

func (s *service) processDocument(ctx context.Context, kbID, docID int64, path string) {
	f, err := s.store.Open(path)
	if err != nil {
		_ = s.repo.UpdateDocumentStatus(ctx, docID, "error")
		return
	}
	defer f.Close()

	text, err := ExtractText(f)
	if err != nil {
		_ = s.repo.UpdateDocumentStatus(ctx, docID, "error")
		return
	}

	chunks := SplitText(text)
	if len(chunks) == 0 {
		_ = s.repo.UpdateDocumentStatus(ctx, docID, "processed")
		return
	}

	embeddings, err := s.embedder.Embed(ctx, chunks)
	if err != nil {
		_ = s.repo.UpdateDocumentStatus(ctx, docID, "error")
		return
	}

	var dbChunks []Chunk
	for i, content := range chunks {
		emb := embeddings[i]
		dbChunks = append(dbChunks, Chunk{
			DocumentID: docID,
			KBID:       kbID,
			Content:    content,
			Embedding:  pgVectorLiteral(emb),
			Metadata:   map[string]any{"index": i},
		})
	}
	if err := s.repo.CreateChunks(ctx, dbChunks); err != nil {
		_ = s.repo.UpdateDocumentStatus(ctx, docID, "error")
		return
	}
	_ = s.repo.UpdateDocumentStatus(ctx, docID, "processed")
}

func (s *service) Search(ctx context.Context, userID int64, kbID int64, query string, topK int) ([]Chunk, error) {
	kb, err := s.GetKB(ctx, userID, kbID)
	if err != nil {
		return nil, err
	}
	embeddings, err := s.embedder.Embed(ctx, []string{query})
	if err != nil {
		return nil, errors.New("err.kb.embed_failed", err.Error())
	}
	return s.repo.SearchChunks(ctx, []int64{kb.ID}, embeddings[0], topK)
}
