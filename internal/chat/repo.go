package chat

import (
	"context"

	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

type Repo interface {
	CreateConversation(ctx context.Context, c *Conversation) (int64, error)
	GetConversation(ctx context.Context, conversationID string) (*Conversation, error)
	ListConversations(ctx context.Context, userID int64) ([]Conversation, error)
	UpdateLastActive(ctx context.Context, conversationID string) error
	UpdateTitle(ctx context.Context, conversationID, title string) error

	CreateMessage(ctx context.Context, m *Message) (int64, error)
	UpdateMessage(ctx context.Context, id int64, content, status string, tokenUsage int) error
	ListMessages(ctx context.Context, conversationID string) ([]Message, error)
}

type repo struct {
	conn sqlx.SqlConn
}

func NewRepo(conn sqlx.SqlConn) Repo {
	return &repo{conn: conn}
}

func (r *repo) CreateConversation(ctx context.Context, c *Conversation) (int64, error) {
	query := `INSERT INTO conversations (conversation_id, user_id, agent_id, workspace_id, title, last_active_time)
              VALUES ($1, $2, $3, $4, $5, NOW()) RETURNING id`
	var id int64
	err := r.conn.QueryRowCtx(ctx, &id, query, c.ConversationID, c.UserID, c.AgentID, c.WorkspaceID, c.Title)
	return id, err
}

func (r *repo) GetConversation(ctx context.Context, conversationID string) (*Conversation, error) {
	query := `SELECT id, conversation_id, user_id, agent_id, workspace_id, title, last_active_time, created_at, updated_at
              FROM conversations WHERE conversation_id = $1`
	var c Conversation
	err := r.conn.QueryRowCtx(ctx, &c, query, conversationID)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *repo) ListConversations(ctx context.Context, userID int64) ([]Conversation, error) {
	query := `SELECT id, conversation_id, user_id, agent_id, workspace_id, title, last_active_time, created_at, updated_at
              FROM conversations WHERE user_id = $1 ORDER BY last_active_time DESC`
	var cs []Conversation
	err := r.conn.QueryRowsCtx(ctx, &cs, query, userID)
	return cs, err
}

func (r *repo) UpdateLastActive(ctx context.Context, conversationID string) error {
	_, err := r.conn.ExecCtx(ctx, "UPDATE conversations SET last_active_time = NOW() WHERE conversation_id = $1", conversationID)
	return err
}

func (r *repo) UpdateTitle(ctx context.Context, conversationID, title string) error {
	_, err := r.conn.ExecCtx(ctx, "UPDATE conversations SET title = $1 WHERE conversation_id = $2", title, conversationID)
	return err
}

func (r *repo) CreateMessage(ctx context.Context, m *Message) (int64, error) {
	query := `INSERT INTO messages (conversation_id, role, content, status, runtime_model, metadata)
              VALUES ($1, $2, $3, $4, $5, $6) RETURNING id`
	var id int64
	err := r.conn.QueryRowCtx(ctx, &id, query, m.ConversationID, m.Role, m.Content, m.Status, m.RuntimeModel, m.Metadata)
	return id, err
}

func (r *repo) UpdateMessage(ctx context.Context, id int64, content, status string, tokenUsage int) error {
	_, err := r.conn.ExecCtx(ctx,
		"UPDATE messages SET content=$1, status=$2, token_usage=$3, updated_at=NOW() WHERE id=$4",
		content, status, tokenUsage, id)
	return err
}

func (r *repo) ListMessages(ctx context.Context, conversationID string) ([]Message, error) {
	query := `SELECT id, conversation_id, role, content, content_parts, token_usage, prompt_tokens, completion_tokens,
              runtime_model, runtime_provider, status, metadata, created_at, updated_at
              FROM messages WHERE conversation_id = $1 ORDER BY created_at ASC`
	var ms []Message
	err := r.conn.QueryRowsCtx(ctx, &ms, query, conversationID)
	return ms, err
}
