package user

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/DemoLiang/mclaw/pkg/errors"
)

type Service interface {
	CreateOrUpdateUser(ctx context.Context, u *User) (*User, error)
	GetUser(ctx context.Context, id int64) (*User, error)
	ListUsers(ctx context.Context) ([]User, error)
	UpdateUser(ctx context.Context, u *User) error
	CreateWorkspace(ctx context.Context, userID int64, name, slug, wsType string) (*Workspace, error)
	SyncWorkspace(ctx context.Context, userID int64, dept DeptInfo) (*Workspace, error)
	AddWorkspaceMember(ctx context.Context, workspaceID, userID int64, role string) error
	ListUserWorkspaces(ctx context.Context, userID int64) ([]Workspace, error)
}

type DeptInfo struct {
	ID       string
	Name     string
	ParentID string
}

type service struct {
	repo Repo
}

func NewService(repo Repo) Service {
	return &service{repo: repo}
}

func (s *service) CreateOrUpdateUser(ctx context.Context, u *User) (*User, error) {
	existing, err := s.repo.GetUserBySource(ctx, u.Source, u.SourceUserID)
	if err == nil && existing != nil {
		if u.Nickname != "" || u.Avatar != "" || u.Email != "" || u.Phone != "" {
			existing.Nickname = coalesce(u.Nickname, existing.Nickname)
			existing.Avatar = coalesce(u.Avatar, existing.Avatar)
			existing.Email = coalesce(u.Email, existing.Email)
			existing.Phone = coalesce(u.Phone, existing.Phone)
			if err := s.repo.UpdateUser(ctx, existing); err != nil {
				return nil, errors.New("err.user.update_failed", err.Error())
			}
		}
		return existing, nil
	}
	id, err := s.repo.CreateUser(ctx, u)
	if err != nil {
		return nil, errors.New("err.user.create_failed", err.Error())
	}
	return s.repo.GetUserByID(ctx, id)
}

func (s *service) GetUser(ctx context.Context, id int64) (*User, error) {
	u, err := s.repo.GetUserByID(ctx, id)
	if err != nil {
		return nil, errors.New("err.user.not_found", "user not found")
	}
	return u, nil
}

func (s *service) ListUsers(ctx context.Context) ([]User, error) {
	return s.repo.ListUsers(ctx)
}

func (s *service) UpdateUser(ctx context.Context, u *User) error {
	return s.repo.UpdateUser(ctx, u)
}

func (s *service) CreateWorkspace(ctx context.Context, userID int64, name, slug, wsType string) (*Workspace, error) {
	if name == "" {
		return nil, errors.New("err.workspace.invalid_name", "workspace name is required")
	}
	if slug == "" {
		slug = fmt.Sprintf("ws-%d", time.Now().Unix())
	}
	slug = strings.ToLower(strings.ReplaceAll(slug, " ", "-"))
	if wsType == "" {
		wsType = "company"
	}
	w := &Workspace{
		Name:    name,
		Slug:    slug,
		Type:    wsType,
		OwnerID: userID,
	}
	id, err := s.repo.CreateWorkspace(ctx, w)
	if err != nil {
		return nil, errors.New("err.workspace.create_failed", err.Error())
	}
	w.ID = id
	now := time.Now()
	w.CreatedAt = now
	w.UpdatedAt = now
	_ = s.repo.UpsertWorkspaceMember(ctx, &WorkspaceMember{
		WorkspaceID: id,
		UserID:      userID,
		Role:        "owner",
	})
	return w, nil
}

func (s *service) SyncWorkspace(ctx context.Context, userID int64, dept DeptInfo) (*Workspace, error) {
	w, err := s.repo.GetWorkspaceBySourceDept(ctx, dept.ID)
	if err == nil && w != nil {
		return w, nil
	}
	slug := fmt.Sprintf("dept-%s", dept.ID)
	slug = strings.ToLower(strings.ReplaceAll(slug, " ", "-"))
	var parentID *int64
	newW := &Workspace{
		Name:         dept.Name,
		Slug:         slug,
		Type:         "department",
		OwnerID:      userID,
		ParentID:     parentID,
		SourceDeptID: dept.ID,
	}
	id, err := s.repo.CreateWorkspace(ctx, newW)
	if err != nil {
		return nil, errors.New("err.workspace.create_failed", err.Error())
	}
	newW.ID = id
	return newW, nil
}

func (s *service) AddWorkspaceMember(ctx context.Context, workspaceID, userID int64, role string) error {
	return s.repo.UpsertWorkspaceMember(ctx, &WorkspaceMember{
		WorkspaceID: workspaceID,
		UserID:      userID,
		Role:        role,
	})
}

func (s *service) ListUserWorkspaces(ctx context.Context, userID int64) ([]Workspace, error) {
	return s.repo.ListWorkspacesByUser(ctx, userID)
}

func coalesce(newVal, oldVal string) string {
	if newVal != "" {
		return newVal
	}
	return oldVal
}
