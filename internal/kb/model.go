package kb

import "time"

type KnowledgeBase struct {
	ID             int64     `db:"id"`
	Name           string    `db:"name"`
	Description    string    `db:"description"`
	OwnerType      string    `db:"owner_type"`
	OwnerID        int64     `db:"owner_id"`
	WorkspaceID    int64     `db:"workspace_id"`
	EmbeddingModel string    `db:"embedding_model"`
	Status         string    `db:"status"`
	CreatedAt      time.Time `db:"created_at"`
	UpdatedAt      time.Time `db:"updated_at"`
}

type KBACL struct {
	ID          int64     `db:"id"`
	KBID        int64     `db:"kb_id"`
	SubjectType string    `db:"subject_type"`
	SubjectID   string    `db:"subject_id"`
	Permission  string    `db:"permission"`
	CreatedAt   time.Time `db:"created_at"`
}

type Document struct {
	ID         int64     `db:"id"`
	KBID       int64     `db:"kb_id"`
	Filename   string    `db:"filename"`
	FilePath   string    `db:"file_path"`
	Status     string    `db:"status"`
	TokenCount int       `db:"token_count"`
	CreatedAt  time.Time `db:"created_at"`
	UpdatedAt  time.Time `db:"updated_at"`
}

type Chunk struct {
	ID         int64          `db:"id"`
	DocumentID int64          `db:"document_id"`
	KBID       int64          `db:"kb_id"`
	Content    string         `db:"content"`
	Embedding  interface{}    `db:"embedding"`
	Metadata   map[string]any `db:"metadata"`
	CreatedAt  time.Time      `db:"created_at"`
}
