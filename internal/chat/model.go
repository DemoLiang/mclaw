package chat

import "time"

type Conversation struct {
	ID             int64     `db:"id"`
	ConversationID string    `db:"conversation_id"`
	UserID         int64     `db:"user_id"`
	AgentID        int64     `db:"agent_id"`
	WorkspaceID    int64     `db:"workspace_id"`
	Title          string    `db:"title"`
	LastActiveTime time.Time `db:"last_active_time"`
	CreatedAt      time.Time `db:"created_at"`
	UpdatedAt      time.Time `db:"updated_at"`
}

type Message struct {
	ID               int64          `db:"id"`
	ConversationID   string         `db:"conversation_id"`
	Role             string         `db:"role"`
	Content          string         `db:"content"`
	ContentParts     map[string]any `db:"content_parts"`
	TokenUsage       int            `db:"token_usage"`
	PromptTokens     int            `db:"prompt_tokens"`
	CompletionTokens int            `db:"completion_tokens"`
	RuntimeModel     string         `db:"runtime_model"`
	RuntimeProvider  string         `db:"runtime_provider"`
	Status           string         `db:"status"`
	Metadata         map[string]any `db:"metadata"`
	CreatedAt        time.Time      `db:"created_at"`
	UpdatedAt        time.Time      `db:"updated_at"`
}
