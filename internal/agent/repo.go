package agent

import (
	"context"

	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

type Repo interface {
	Create(ctx context.Context, a *Agent) (int64, error)
	Get(ctx context.Context, id int64) (*Agent, error)
	ListByWorkspace(ctx context.Context, workspaceID int64) ([]Agent, error)
	ListByCreator(ctx context.Context, userID int64) ([]Agent, error)
	Update(ctx context.Context, a *Agent) error
	Delete(ctx context.Context, id int64) error
	BindKB(ctx context.Context, agentID, kbID int64) error
	UnbindKB(ctx context.Context, agentID, kbID int64) error
	ListKBBindings(ctx context.Context, agentID int64) ([]KBBinding, error)
}

type repo struct {
	conn sqlx.SqlConn
}

func NewRepo(conn sqlx.SqlConn) Repo {
	return &repo{conn: conn}
}

func (r *repo) Create(ctx context.Context, a *Agent) (int64, error) {
	query := `INSERT INTO agents (name, description, system_prompt, model_name, creator_user_id, workspace_id, primary_kb_id, enabled)
              VALUES ($1, $2, $3, $4, $5, $6, $7, $8) RETURNING id`
	var id int64
	err := r.conn.QueryRowCtx(ctx, &id, query,
		a.Name, a.Description, a.SystemPrompt, a.ModelName, a.CreatorUserID, a.WorkspaceID, a.PrimaryKBID, a.Enabled)
	return id, err
}

func (r *repo) Get(ctx context.Context, id int64) (*Agent, error) {
	query := `SELECT id, name, description, system_prompt, model_name, creator_user_id, workspace_id, primary_kb_id, enabled, created_at, updated_at
              FROM agents WHERE id = $1`
	var a Agent
	err := r.conn.QueryRowCtx(ctx, &a, query, id)
	if err != nil {
		return nil, err
	}
	return &a, nil
}

func (r *repo) ListByWorkspace(ctx context.Context, workspaceID int64) ([]Agent, error) {
	query := `SELECT id, name, description, system_prompt, model_name, creator_user_id, workspace_id, primary_kb_id, enabled, created_at, updated_at
              FROM agents WHERE workspace_id = $1 AND enabled = true ORDER BY id`
	var agents []Agent
	err := r.conn.QueryRowsCtx(ctx, &agents, query, workspaceID)
	return agents, err
}

func (r *repo) ListByCreator(ctx context.Context, userID int64) ([]Agent, error) {
	query := `SELECT id, name, description, system_prompt, model_name, creator_user_id, workspace_id, primary_kb_id, enabled, created_at, updated_at
              FROM agents WHERE creator_user_id = $1 AND enabled = true ORDER BY id`
	var agents []Agent
	err := r.conn.QueryRowsCtx(ctx, &agents, query, userID)
	return agents, err
}

func (r *repo) Update(ctx context.Context, a *Agent) error {
	_, err := r.conn.ExecCtx(ctx,
		`UPDATE agents SET name=$1, description=$2, system_prompt=$3, model_name=$4, primary_kb_id=$5, enabled=$6, updated_at=NOW() WHERE id=$7`,
		a.Name, a.Description, a.SystemPrompt, a.ModelName, a.PrimaryKBID, a.Enabled, a.ID)
	return err
}

func (r *repo) Delete(ctx context.Context, id int64) error {
	_, err := r.conn.ExecCtx(ctx, "DELETE FROM agents WHERE id = $1", id)
	return err
}

func (r *repo) BindKB(ctx context.Context, agentID, kbID int64) error {
	query := `INSERT INTO agent_kb_bindings (agent_id, kb_id, enabled)
              VALUES ($1, $2, true)
              ON CONFLICT (agent_id, kb_id) DO UPDATE SET enabled = true`
	_, err := r.conn.ExecCtx(ctx, query, agentID, kbID)
	return err
}

func (r *repo) UnbindKB(ctx context.Context, agentID, kbID int64) error {
	_, err := r.conn.ExecCtx(ctx, "DELETE FROM agent_kb_bindings WHERE agent_id = $1 AND kb_id = $2", agentID, kbID)
	return err
}

func (r *repo) ListKBBindings(ctx context.Context, agentID int64) ([]KBBinding, error) {
	query := `SELECT id, agent_id, kb_id, enabled, created_at FROM agent_kb_bindings WHERE agent_id = $1 AND enabled = true`
	var bindings []KBBinding
	err := r.conn.QueryRowsCtx(ctx, &bindings, query, agentID)
	return bindings, err
}
