package kb

import (
	"context"
	"testing"

	"github.com/DemoLiang/mclaw/internal/user"
)

type mockUserService struct{}

func (m *mockUserService) CreateOrUpdateUser(ctx context.Context, u *user.User) (*user.User, error) { return nil, nil }
func (m *mockUserService) GetUser(ctx context.Context, id int64) (*user.User, error)             { return nil, nil }
func (m *mockUserService) ListUsers(ctx context.Context) ([]user.User, error)                     { return nil, nil }
func (m *mockUserService) CreateWorkspace(ctx context.Context, userID int64, name, slug, wsType string) (*user.Workspace, error) {
	return nil, nil
}
func (m *mockUserService) UpdateUser(ctx context.Context, u *user.User) error { return nil }
func (m *mockUserService) SyncWorkspace(ctx context.Context, userID int64, dept user.DeptInfo) (*user.Workspace, error) {
	return nil, nil
}
func (m *mockUserService) AddWorkspaceMember(ctx context.Context, workspaceID, userID int64, role string) error {
	return nil
}
func (m *mockUserService) ListUserWorkspaces(ctx context.Context, userID int64) ([]user.Workspace, error) {
	return []user.Workspace{{ID: 10, SourceDeptID: "dept-1"}}, nil
}

func TestCanReadKB(t *testing.T) {
	checker := NewACLChecker(&mockUserService{})
	ctx := context.Background()

	u := &user.User{ID: 1, Role: "user"}
	kb := &KnowledgeBase{ID: 1, OwnerType: "workspace", OwnerID: 10, WorkspaceID: 10}

	acls := []KBACL{{KBID: 1, SubjectType: "department", SubjectID: "dept-1", Permission: "read"}}
	if !checker.CanReadKB(ctx, u, kb, acls) {
		t.Fatal("expected can read via department")
	}

	acls2 := []KBACL{{KBID: 1, SubjectType: "user", SubjectID: "2", Permission: "read"}}
	kb2 := &KnowledgeBase{ID: 1, OwnerType: "user", OwnerID: 2, WorkspaceID: 10}
	if checker.CanReadKB(ctx, u, kb2, acls2) {
		t.Fatal("expected cannot read")
	}
}
