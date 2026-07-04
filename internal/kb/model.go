package kb

import "time"

type KnowledgeBase struct {
	ID             int64     `db:"id" json:"id"`
	Name           string    `db:"name" json:"name"`
	Description    string    `db:"description" json:"description"`
	OwnerType      string    `db:"owner_type" json:"ownerType"`
	OwnerID        int64     `db:"owner_id" json:"ownerId"`
	WorkspaceID    int64     `db:"workspace_id" json:"workspaceId"`
	EmbeddingModel string    `db:"embedding_model" json:"embeddingModel"`
	Status         string    `db:"status" json:"status"`
	CreatedAt      time.Time `db:"created_at" json:"createdAt"`
	UpdatedAt      time.Time `db:"updated_at" json:"updatedAt"`
}

type KBACL struct {
	ID          int64     `db:"id" json:"id"`
	KBID        int64     `db:"kb_id" json:"kbId"`
	SubjectType string    `db:"subject_type" json:"subjectType"`
	SubjectID   string    `db:"subject_id" json:"subjectId"`
	Permission  string    `db:"permission" json:"permission"`
	CreatedAt   time.Time `db:"created_at" json:"createdAt"`
}

type Document struct {
	ID         int64     `db:"id" json:"id"`
	KBID       int64     `db:"kb_id" json:"kbId"`
	Filename   string    `db:"filename" json:"filename"`
	FilePath   string    `db:"file_path" json:"filePath"`
	Status     string    `db:"status" json:"status"`
	TokenCount int       `db:"token_count" json:"tokenCount"`
	CreatedAt  time.Time `db:"created_at" json:"createdAt"`
	UpdatedAt  time.Time `db:"updated_at" json:"updatedAt"`
}

type Chunk struct {
	ID         int64          `db:"id" json:"id"`
	DocumentID int64          `db:"document_id" json:"documentId"`
	KBID       int64          `db:"kb_id" json:"kbId"`
	Content    string         `db:"content" json:"content"`
	Embedding  interface{}    `db:"embedding" json:"embedding,omitempty"`
	Metadata   map[string]any `db:"metadata" json:"metadata,omitempty"`
	CreatedAt  time.Time      `db:"created_at" json:"createdAt"`
}
