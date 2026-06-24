package user

import "time"

type User struct {
	ID           int64     `db:"id"`
	Username     string    `db:"username"`
	Nickname     string    `db:"nickname"`
	Avatar       string    `db:"avatar"`
	Email        string    `db:"email"`
	Phone        string    `db:"phone"`
	Source       string    `db:"source"`
	SourceUserID string    `db:"source_user_id"`
	Enabled      bool      `db:"enabled"`
	Role         string    `db:"role"`
	CreatedAt    time.Time `db:"created_at"`
	UpdatedAt    time.Time `db:"updated_at"`
}

type Workspace struct {
	ID           int64     `db:"id"`
	Name         string    `db:"name"`
	Slug         string    `db:"slug"`
	Type         string    `db:"type"`
	OwnerID      int64     `db:"owner_id"`
	ParentID     *int64    `db:"parent_id"`
	SourceDeptID string    `db:"source_dept_id"`
	CreatedAt    time.Time `db:"created_at"`
	UpdatedAt    time.Time `db:"updated_at"`
}

type WorkspaceMember struct {
	ID          int64     `db:"id"`
	WorkspaceID int64     `db:"workspace_id"`
	UserID      int64     `db:"user_id"`
	Role        string    `db:"role"`
	CreatedAt   time.Time `db:"created_at"`
	UpdatedAt   time.Time `db:"updated_at"`
}
