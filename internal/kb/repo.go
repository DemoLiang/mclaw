package kb

import (
	"context"
	"fmt"
	"strings"

	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

type Repo interface {
	CreateKB(ctx context.Context, kb *KnowledgeBase) (int64, error)
	GetKB(ctx context.Context, id int64) (*KnowledgeBase, error)
	ListKBsByWorkspace(ctx context.Context, workspaceID int64) ([]KnowledgeBase, error)
	DeleteKB(ctx context.Context, id int64) error

	CreateACL(ctx context.Context, acl *KBACL) error
	ListACLsByKB(ctx context.Context, kbID int64) ([]KBACL, error)
	DeleteACL(ctx context.Context, id int64) error

	CreateDocument(ctx context.Context, doc *Document) (int64, error)
	UpdateDocumentStatus(ctx context.Context, id int64, status string) error
	ListDocumentsByKB(ctx context.Context, kbID int64) ([]Document, error)

	CreateChunks(ctx context.Context, chunks []Chunk) error
	SearchChunks(ctx context.Context, kbIDs []int64, embedding []float32, limit int) ([]Chunk, error)
}

type repo struct {
	conn sqlx.SqlConn
}

func NewRepo(conn sqlx.SqlConn) Repo {
	return &repo{conn: conn}
}

func (r *repo) CreateKB(ctx context.Context, kb *KnowledgeBase) (int64, error) {
	query := `INSERT INTO knowledge_bases (name, description, owner_type, owner_id, workspace_id, embedding_model, status)
              VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING id`
	var id int64
	err := r.conn.QueryRowCtx(ctx, &id, query,
		kb.Name, kb.Description, kb.OwnerType, kb.OwnerID, kb.WorkspaceID, kb.EmbeddingModel, kb.Status)
	return id, err
}

func (r *repo) GetKB(ctx context.Context, id int64) (*KnowledgeBase, error) {
	query := `SELECT id, name, description, owner_type, owner_id, workspace_id, embedding_model, status, created_at, updated_at
              FROM knowledge_bases WHERE id = $1`
	var kb KnowledgeBase
	err := r.conn.QueryRowCtx(ctx, &kb, query, id)
	if err != nil {
		return nil, err
	}
	return &kb, nil
}

func (r *repo) ListKBsByWorkspace(ctx context.Context, workspaceID int64) ([]KnowledgeBase, error) {
	query := `SELECT id, name, description, owner_type, owner_id, workspace_id, embedding_model, status, created_at, updated_at
              FROM knowledge_bases WHERE workspace_id = $1 ORDER BY id`
	var kbs []KnowledgeBase
	err := r.conn.QueryRowsCtx(ctx, &kbs, query, workspaceID)
	return kbs, err
}

func (r *repo) DeleteKB(ctx context.Context, id int64) error {
	_, err := r.conn.ExecCtx(ctx, "DELETE FROM knowledge_bases WHERE id = $1", id)
	return err
}

func (r *repo) CreateACL(ctx context.Context, acl *KBACL) error {
	query := `INSERT INTO kb_acls (kb_id, subject_type, subject_id, permission)
              VALUES ($1, $2, $3, $4)
              ON CONFLICT (kb_id, subject_type, subject_id, permission) DO NOTHING`
	_, err := r.conn.ExecCtx(ctx, query, acl.KBID, acl.SubjectType, acl.SubjectID, acl.Permission)
	return err
}

func (r *repo) ListACLsByKB(ctx context.Context, kbID int64) ([]KBACL, error) {
	query := `SELECT id, kb_id, subject_type, subject_id, permission, created_at FROM kb_acls WHERE kb_id = $1`
	var acls []KBACL
	err := r.conn.QueryRowsCtx(ctx, &acls, query, kbID)
	return acls, err
}

func (r *repo) DeleteACL(ctx context.Context, id int64) error {
	_, err := r.conn.ExecCtx(ctx, "DELETE FROM kb_acls WHERE id = $1", id)
	return err
}

func (r *repo) CreateDocument(ctx context.Context, doc *Document) (int64, error) {
	query := `INSERT INTO kb_documents (kb_id, filename, file_path, status, token_count)
              VALUES ($1, $2, $3, $4, $5) RETURNING id`
	var id int64
	err := r.conn.QueryRowCtx(ctx, &id, query, doc.KBID, doc.Filename, doc.FilePath, doc.Status, doc.TokenCount)
	return id, err
}

func (r *repo) UpdateDocumentStatus(ctx context.Context, id int64, status string) error {
	_, err := r.conn.ExecCtx(ctx, "UPDATE kb_documents SET status = $1, updated_at = NOW() WHERE id = $2", status, id)
	return err
}

func (r *repo) ListDocumentsByKB(ctx context.Context, kbID int64) ([]Document, error) {
	query := `SELECT id, kb_id, filename, file_path, status, token_count, created_at, updated_at
              FROM kb_documents WHERE kb_id = $1 ORDER BY id DESC`
	var docs []Document
	err := r.conn.QueryRowsCtx(ctx, &docs, query, kbID)
	return docs, err
}

func (r *repo) CreateChunks(ctx context.Context, chunks []Chunk) error {
	if len(chunks) == 0 {
		return nil
	}
	values := make([]string, 0, len(chunks))
	args := make([]interface{}, 0, len(chunks)*4)
	for i, c := range chunks {
		values = append(values, fmt.Sprintf("($%d, $%d, $%d, $%d)", i*4+1, i*4+2, i*4+3, i*4+4))
		args = append(args, c.DocumentID, c.KBID, c.Content, c.Embedding)
	}
	query := "INSERT INTO kb_chunks (document_id, kb_id, content, embedding) VALUES " + strings.Join(values, ",")
	_, err := r.conn.ExecCtx(ctx, query, args...)
	return err
}

func (r *repo) SearchChunks(ctx context.Context, kbIDs []int64, embedding []float32, limit int) ([]Chunk, error) {
	if len(kbIDs) == 0 {
		return nil, nil
	}
	placeholders := make([]string, len(kbIDs))
	args := make([]interface{}, 0, len(kbIDs)+2)
	for i, id := range kbIDs {
		placeholders[i] = fmt.Sprintf("$%d", i+1)
		args = append(args, id)
	}
	args = append(args, pgVectorLiteral(embedding))
	query := fmt.Sprintf(`SELECT id, document_id, kb_id, content, metadata, created_at
        FROM kb_chunks
        WHERE kb_id IN (%s)
        ORDER BY embedding <-> $%d
        LIMIT $%d`, strings.Join(placeholders, ","), len(kbIDs)+1, len(kbIDs)+2)
	args = append(args, limit)
	var chunks []Chunk
	err := r.conn.QueryRowsCtx(ctx, &chunks, query, args...)
	return chunks, err
}

func pgVectorLiteral(v []float32) string {
	parts := make([]string, len(v))
	for i, f := range v {
		parts[i] = fmt.Sprintf("%f", f)
	}
	return "[" + strings.Join(parts, ",") + "]"
}
