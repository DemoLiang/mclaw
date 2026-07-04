package user

import "time"

type User struct {
	ID           int64     `db:"id" json:"id"`
	Username     string    `db:"username" json:"username"`
	Nickname     string    `db:"nickname" json:"nickname"`
	Avatar       string    `db:"avatar" json:"avatar"`
	Email        string    `db:"email" json:"email"`
	Phone        string    `db:"phone" json:"phone"`
	Source       string    `db:"source" json:"source"`
	SourceUserID string    `db:"source_user_id" json:"sourceUserId"`
	Enabled      bool      `db:"enabled" json:"enabled"`
	Role         string    `db:"role" json:"role"`
	CreatedAt    time.Time `db:"created_at" json:"createdAt"`
	UpdatedAt    time.Time `db:"updated_at" json:"updatedAt"`
}

type Workspace struct {
	ID           int64     `db:"id" json:"id"`
	Name         string    `db:"name" json:"name"`
	Slug         string    `db:"slug" json:"slug"`
	Type         string    `db:"type" json:"type"`
	OwnerID      int64     `db:"owner_id" json:"ownerId"`
	ParentID     *int64    `db:"parent_id" json:"parentId,omitempty"`
	SourceDeptID string    `db:"source_dept_id" json:"sourceDeptId"`
	CreatedAt    time.Time `db:"created_at" json:"createdAt"`
	UpdatedAt    time.Time `db:"updated_at" json:"updatedAt"`
}

type WorkspaceMember struct {
	ID          int64     `db:"id" json:"id"`
	WorkspaceID int64     `db:"workspace_id" json:"workspaceId"`
	UserID      int64     `db:"user_id" json:"userId"`
	Role        string    `db:"role" json:"role"`
	CreatedAt   time.Time `db:"created_at" json:"createdAt"`
	UpdatedAt   time.Time `db:"updated_at" json:"updatedAt"`
}
