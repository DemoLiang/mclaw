package chat

import "time"

type Conversation struct {
	ID             int64     `db:"id" json:"id"`
	ConversationID string    `db:"conversation_id" json:"conversationId"`
	UserID         int64     `db:"user_id" json:"userId"`
	AgentID        int64     `db:"agent_id" json:"agentId"`
	WorkspaceID    int64     `db:"workspace_id" json:"workspaceId"`
	Title          string    `db:"title" json:"title"`
	LastActiveTime time.Time `db:"last_active_time" json:"lastActiveTime"`
	CreatedAt      time.Time `db:"created_at" json:"createdAt"`
	UpdatedAt      time.Time `db:"updated_at" json:"updatedAt"`
}

type Message struct {
	ID               int64          `db:"id" json:"id"`
	ConversationID   string         `db:"conversation_id" json:"conversationId"`
	Role             string         `db:"role" json:"role"`
	Content          string         `db:"content" json:"content"`
	ContentParts     map[string]any `db:"content_parts" json:"contentParts,omitempty"`
	TokenUsage       int            `db:"token_usage" json:"tokenUsage"`
	PromptTokens     int            `db:"prompt_tokens" json:"promptTokens"`
	CompletionTokens int            `db:"completion_tokens" json:"completionTokens"`
	RuntimeModel     string         `db:"runtime_model" json:"runtimeModel"`
	RuntimeProvider  string         `db:"runtime_provider" json:"runtimeProvider"`
	Status           string         `db:"status" json:"status"`
	Metadata         map[string]any `db:"metadata" json:"metadata,omitempty"`
	CreatedAt        time.Time      `db:"created_at" json:"createdAt"`
	UpdatedAt        time.Time      `db:"updated_at" json:"updatedAt"`
}
