package agent

import "time"

type Agent struct {
	ID            int64     `db:"id" json:"id"`
	Name          string    `db:"name" json:"name"`
	Description   string    `db:"description" json:"description"`
	SystemPrompt  string    `db:"system_prompt" json:"systemPrompt"`
	ModelName     string    `db:"model_name" json:"modelName"`
	CreatorUserID int64     `db:"creator_user_id" json:"creatorUserId"`
	WorkspaceID   int64     `db:"workspace_id" json:"workspaceId"`
	PrimaryKBID   *int64    `db:"primary_kb_id" json:"primaryKbId,omitempty"`
	Enabled       bool      `db:"enabled" json:"enabled"`
	CreatedAt     time.Time `db:"created_at" json:"createdAt"`
	UpdatedAt     time.Time `db:"updated_at" json:"updatedAt"`
}

type KBBinding struct {
	ID        int64     `db:"id" json:"id"`
	AgentID   int64     `db:"agent_id" json:"agentId"`
	KBID      int64     `db:"kb_id" json:"kbId"`
	Enabled   bool      `db:"enabled" json:"enabled"`
	CreatedAt time.Time `db:"created_at" json:"createdAt"`
}
