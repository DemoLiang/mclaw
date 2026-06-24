package agent

import (
	"context"
	"testing"

	"github.com/DemoLiang/mclaw/internal/user"
)

type mockUserSvc struct{}

func (m *mockUserSvc) CreateOrUpdateUser(ctx context.Context, u *user.User) (*user.User, error) { return nil, nil }
func (m *mockUserSvc) GetUser(ctx context.Context, id int64) (*user.User, error) {
	return &user.User{ID: id, Role: "user"}, nil
}
func (m *mockUserSvc) ListUsers(ctx context.Context) ([]user.User, error) { return nil, nil }
func (m *mockUserSvc) SyncWorkspace(ctx context.Context, userID int64, dept user.DeptInfo) (*user.Workspace, error) {
	return nil, nil
}
func (m *mockUserSvc) AddWorkspaceMember(ctx context.Context, workspaceID, userID int64, role string) error {
	return nil
}
func (m *mockUserSvc) ListUserWorkspaces(ctx context.Context, userID int64) ([]user.Workspace, error) {
	return []user.Workspace{{ID: 1}}, nil
}

func TestCreateAgent(t *testing.T) {
	// integration test requires DB
}
