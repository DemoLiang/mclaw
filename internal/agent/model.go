package agent

import "time"

type Agent struct {
	ID            int64     `db:"id"`
	Name          string    `db:"name"`
	Description   string    `db:"description"`
	SystemPrompt  string    `db:"system_prompt"`
	ModelName     string    `db:"model_name"`
	CreatorUserID int64     `db:"creator_user_id"`
	WorkspaceID   int64     `db:"workspace_id"`
	PrimaryKBID   *int64    `db:"primary_kb_id"`
	Enabled       bool      `db:"enabled"`
	CreatedAt     time.Time `db:"created_at"`
	UpdatedAt     time.Time `db:"updated_at"`
}

type KBBinding struct {
	ID        int64     `db:"id"`
	AgentID   int64     `db:"agent_id"`
	KBID      int64     `db:"kb_id"`
	Enabled   bool      `db:"enabled"`
	CreatedAt time.Time `db:"created_at"`
}
