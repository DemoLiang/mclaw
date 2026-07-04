package user

import (
	"context"

	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

type Repo interface {
	CreateUser(ctx context.Context, u *User) (int64, error)
	GetUserBySource(ctx context.Context, source, sourceUserID string) (*User, error)
	GetUserByID(ctx context.Context, id int64) (*User, error)
	UpdateUser(ctx context.Context, u *User) error
	ListUsers(ctx context.Context) ([]User, error)
	CreateWorkspace(ctx context.Context, w *Workspace) (int64, error)
	GetWorkspaceBySourceDept(ctx context.Context, sourceDeptID string) (*Workspace, error)
	UpsertWorkspaceMember(ctx context.Context, m *WorkspaceMember) error
	ListWorkspacesByUser(ctx context.Context, userID int64) ([]Workspace, error)
}

type repo struct {
	conn sqlx.SqlConn
}

func NewRepo(conn sqlx.SqlConn) Repo {
	return &repo{conn: conn}
}

func (r *repo) CreateUser(ctx context.Context, u *User) (int64, error) {
	query := `INSERT INTO users (username, nickname, avatar, email, phone, source, source_user_id, enabled, role)
			  VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9) RETURNING id`
	var id int64
	err := r.conn.QueryRowCtx(ctx, &id, query,
		u.Username, u.Nickname, u.Avatar, u.Email, u.Phone, u.Source, u.SourceUserID, u.Enabled, u.Role)
	return id, err
}

func (r *repo) GetUserBySource(ctx context.Context, source, sourceUserID string) (*User, error) {
	query := `SELECT id, username, nickname, avatar, email, phone, source, source_user_id, enabled, role, created_at, updated_at
			  FROM users WHERE source = $1 AND source_user_id = $2`
	var u User
	err := r.conn.QueryRowCtx(ctx, &u, query, source, sourceUserID)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *repo) GetUserByID(ctx context.Context, id int64) (*User, error) {
	query := `SELECT id, username, nickname, avatar, email, phone, source, source_user_id, enabled, role, created_at, updated_at
			  FROM users WHERE id = $1`
	var u User
	err := r.conn.QueryRowCtx(ctx, &u, query, id)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *repo) UpdateUser(ctx context.Context, u *User) error {
	query := `UPDATE users SET nickname = $1, avatar = $2, email = $3, phone = $4, updated_at = NOW() WHERE id = $5`
	_, err := r.conn.ExecCtx(ctx, query, u.Nickname, u.Avatar, u.Email, u.Phone, u.ID)
	return err
}

func (r *repo) ListUsers(ctx context.Context) ([]User, error) {
	query := `SELECT id, username, nickname, avatar, email, phone, source, source_user_id, enabled, role, created_at, updated_at
			  FROM users WHERE enabled = true ORDER BY id`
	var users []User
	err := r.conn.QueryRowsCtx(ctx, &users, query)
	return users, err
}

func (r *repo) CreateWorkspace(ctx context.Context, w *Workspace) (int64, error) {
	query := `INSERT INTO workspaces (name, slug, type, owner_id, parent_id, source_dept_id)
			  VALUES ($1, $2, $3, $4, $5, $6) RETURNING id`
	var id int64
	err := r.conn.QueryRowCtx(ctx, &id, query, w.Name, w.Slug, w.Type, w.OwnerID, w.ParentID, w.SourceDeptID)
	return id, err
}

func (r *repo) GetWorkspaceBySourceDept(ctx context.Context, sourceDeptID string) (*Workspace, error) {
	query := `SELECT id, name, slug, type, owner_id, parent_id, source_dept_id, created_at, updated_at
			  FROM workspaces WHERE source_dept_id = $1`
	var w Workspace
	err := r.conn.QueryRowCtx(ctx, &w, query, sourceDeptID)
	if err != nil {
		return nil, err
	}
	return &w, nil
}

func (r *repo) UpsertWorkspaceMember(ctx context.Context, m *WorkspaceMember) error {
	query := `INSERT INTO workspace_members (workspace_id, user_id, role)
			  VALUES ($1, $2, $3)
			  ON CONFLICT (workspace_id, user_id) DO UPDATE SET role = EXCLUDED.role, updated_at = NOW()`
	_, err := r.conn.ExecCtx(ctx, query, m.WorkspaceID, m.UserID, m.Role)
	return err
}

func (r *repo) ListWorkspacesByUser(ctx context.Context, userID int64) ([]Workspace, error) {
	query := `SELECT w.id, w.name, w.slug, w.type, w.owner_id, w.parent_id, w.source_dept_id, w.created_at, w.updated_at
			  FROM workspaces w
			  JOIN workspace_members wm ON w.id = wm.workspace_id
			  WHERE wm.user_id = $1
			  ORDER BY w.id`
	var ws []Workspace
	err := r.conn.QueryRowsCtx(ctx, &ws, query, userID)
	return ws, err
}
