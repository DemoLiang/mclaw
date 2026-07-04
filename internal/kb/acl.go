package kb

import (
	"context"
	"fmt"

	"github.com/DemoLiang/mclaw/internal/user"
)

type ACLChecker struct {
	userSvc user.Service
}

func NewACLChecker(userSvc user.Service) *ACLChecker {
	return &ACLChecker{userSvc: userSvc}
}

func (c *ACLChecker) CanReadKB(ctx context.Context, u *user.User, kb *KnowledgeBase, acls []KBACL) bool {
	if u.Role == "admin" {
		return true
	}
	if kb.OwnerType == "user" && kb.OwnerID == u.ID {
		return true
	}
	if kb.OwnerType == "workspace" && c.isMember(ctx, u.ID, fmt.Sprintf("%d", kb.OwnerID)) {
		return true
	}
	if kb.OwnerType == "department" && c.isMember(ctx, u.ID, fmt.Sprintf("%d", kb.OwnerID)) {
		return true
	}
	for _, acl := range acls {
		if acl.Permission != "read" && acl.Permission != "write" && acl.Permission != "admin" {
			continue
		}
		switch acl.SubjectType {
		case "user":
			if acl.SubjectID == fmt.Sprintf("%d", u.ID) {
				return true
			}
		case "role":
			if acl.SubjectID == u.Role {
				return true
			}
		case "workspace":
			if c.isMember(ctx, u.ID, acl.SubjectID) {
				return true
			}
		case "department":
			if c.isInDepartment(ctx, u.ID, acl.SubjectID) {
				return true
			}
		}
	}
	return false
}

func (c *ACLChecker) CanWriteKB(ctx context.Context, u *user.User, kb *KnowledgeBase, acls []KBACL) bool {
	if u.Role == "admin" {
		return true
	}
	if kb.OwnerType == "user" && kb.OwnerID == u.ID {
		return true
	}
	if kb.OwnerType == "workspace" && c.isMember(ctx, u.ID, fmt.Sprintf("%d", kb.OwnerID)) {
		return true
	}
	if kb.OwnerType == "department" && c.isMember(ctx, u.ID, fmt.Sprintf("%d", kb.OwnerID)) {
		return true
	}
	for _, acl := range acls {
		if acl.Permission != "write" && acl.Permission != "admin" {
			continue
		}
		switch acl.SubjectType {
		case "user":
			if acl.SubjectID == fmt.Sprintf("%d", u.ID) {
				return true
			}
		}
	}
	return false
}

func (c *ACLChecker) isMember(ctx context.Context, userID int64, workspaceIDStr string) bool {
	ws, err := c.userSvc.ListUserWorkspaces(ctx, userID)
	if err != nil {
		return false
	}
	for _, w := range ws {
		if fmt.Sprintf("%d", w.ID) == workspaceIDStr {
			return true
		}
	}
	return false
}

func (c *ACLChecker) isInDepartment(ctx context.Context, userID int64, deptID string) bool {
	ws, err := c.userSvc.ListUserWorkspaces(ctx, userID)
	if err != nil {
		return false
	}
	for _, w := range ws {
		if w.SourceDeptID == deptID {
			return true
		}
	}
	return false
}
