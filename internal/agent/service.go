package agent

import (
	"context"

	"github.com/DemoLiang/mclaw/internal/kb"
	"github.com/DemoLiang/mclaw/internal/user"
	"github.com/DemoLiang/mclaw/pkg/errors"
)

type Service interface {
	Create(ctx context.Context, userID int64, req CreateReq) (*Agent, error)
	Get(ctx context.Context, userID, agentID int64) (*Agent, error)
	List(ctx context.Context, userID int64) ([]Agent, error)
	Update(ctx context.Context, userID int64, req UpdateReq) error
	Delete(ctx context.Context, userID, agentID int64) error
	BindKBs(ctx context.Context, userID, agentID int64, kbIDs []int64) error
	GetKBBindings(ctx context.Context, userID, agentID int64) ([]int64, error)
}

type CreateReq struct {
	Name         string
	Description  string
	SystemPrompt string
	ModelName    string
	WorkspaceID  int64
	PrimaryKBID  *int64
}

type UpdateReq struct {
	ID           int64
	Name         string
	Description  string
	SystemPrompt string
	ModelName    string
	PrimaryKBID  *int64
	Enabled      bool
}

type service struct {
	repo    Repo
	userSvc user.Service
	kbSvc   kb.Service
}

func NewService(repo Repo, userSvc user.Service, kbSvc kb.Service) Service {
	return &service{repo: repo, userSvc: userSvc, kbSvc: kbSvc}
}

func (s *service) Create(ctx context.Context, userID int64, req CreateReq) (*Agent, error) {
	ws, err := s.userSvc.ListUserWorkspaces(ctx, userID)
	if err != nil {
		return nil, err
	}
	found := false
	for _, w := range ws {
		if w.ID == req.WorkspaceID {
			found = true
			break
		}
	}
	if !found {
		return nil, errors.New("err.agent.forbidden", "no access to workspace")
	}

	a := &Agent{
		Name:          req.Name,
		Description:   req.Description,
		SystemPrompt:  req.SystemPrompt,
		ModelName:     req.ModelName,
		CreatorUserID: userID,
		WorkspaceID:   req.WorkspaceID,
		PrimaryKBID:   req.PrimaryKBID,
		Enabled:       true,
	}
	if a.SystemPrompt == "" {
		a.SystemPrompt = "You are a helpful assistant."
	}
	if a.ModelName == "" {
		a.ModelName = "deepseek-chat"
	}
	id, err := s.repo.Create(ctx, a)
	if err != nil {
		return nil, errors.New("err.agent.create_failed", err.Error())
	}
	return s.repo.Get(ctx, id)
}

func (s *service) Get(ctx context.Context, userID, agentID int64) (*Agent, error) {
	a, err := s.repo.Get(ctx, agentID)
	if err != nil {
		return nil, errors.New("err.agent.not_found", "agent not found")
	}
	if !s.canAccess(ctx, userID, a) {
		return nil, errors.New("err.agent.forbidden", "no permission")
	}
	return a, nil
}

func (s *service) List(ctx context.Context, userID int64) ([]Agent, error) {
	byCreator, _ := s.repo.ListByCreator(ctx, userID)
	ws, _ := s.userSvc.ListUserWorkspaces(ctx, userID)
	var result []Agent
	seen := make(map[int64]bool)
	for _, a := range byCreator {
		seen[a.ID] = true
		result = append(result, a)
	}
	for _, w := range ws {
		agents, _ := s.repo.ListByWorkspace(ctx, w.ID)
		for _, a := range agents {
			if !seen[a.ID] {
				seen[a.ID] = true
				result = append(result, a)
			}
		}
	}
	return result, nil
}

func (s *service) Update(ctx context.Context, userID int64, req UpdateReq) error {
	a, err := s.repo.Get(ctx, req.ID)
	if err != nil {
		return errors.New("err.agent.not_found", "agent not found")
	}
	if a.CreatorUserID != userID && !s.isAdmin(ctx, userID) {
		return errors.New("err.agent.forbidden", "no permission")
	}
	a.Name = req.Name
	a.Description = req.Description
	a.SystemPrompt = req.SystemPrompt
	a.ModelName = req.ModelName
	a.PrimaryKBID = req.PrimaryKBID
	a.Enabled = req.Enabled
	return s.repo.Update(ctx, a)
}

func (s *service) Delete(ctx context.Context, userID, agentID int64) error {
	a, err := s.repo.Get(ctx, agentID)
	if err != nil {
		return errors.New("err.agent.not_found", "agent not found")
	}
	if a.CreatorUserID != userID && !s.isAdmin(ctx, userID) {
		return errors.New("err.agent.forbidden", "no permission")
	}
	return s.repo.Delete(ctx, agentID)
}

func (s *service) BindKBs(ctx context.Context, userID, agentID int64, kbIDs []int64) error {
	a, err := s.Get(ctx, userID, agentID)
	if err != nil {
		return err
	}
	if a.CreatorUserID != userID && !s.isAdmin(ctx, userID) {
		return errors.New("err.agent.forbidden", "no permission")
	}
	existing, _ := s.repo.ListKBBindings(ctx, agentID)
	for _, b := range existing {
		_ = s.repo.UnbindKB(ctx, agentID, b.KBID)
	}
	for _, kbID := range kbIDs {
		if _, err := s.kbSvc.GetKB(ctx, userID, kbID); err != nil {
			return err
		}
		if err := s.repo.BindKB(ctx, agentID, kbID); err != nil {
			return err
		}
	}
	return nil
}

func (s *service) GetKBBindings(ctx context.Context, userID, agentID int64) ([]int64, error) {
	_, err := s.Get(ctx, userID, agentID)
	if err != nil {
		return nil, err
	}
	bindings, err := s.repo.ListKBBindings(ctx, agentID)
	if err != nil {
		return nil, err
	}
	var ids []int64
	for _, b := range bindings {
		ids = append(ids, b.KBID)
	}
	return ids, nil
}

func (s *service) canAccess(ctx context.Context, userID int64, a *Agent) bool {
	if a.CreatorUserID == userID {
		return true
	}
	if s.isAdmin(ctx, userID) {
		return true
	}
	ws, _ := s.userSvc.ListUserWorkspaces(ctx, userID)
	for _, w := range ws {
		if w.ID == a.WorkspaceID {
			return true
		}
	}
	return false
}

func (s *service) isAdmin(ctx context.Context, userID int64) bool {
	u, err := s.userSvc.GetUser(ctx, userID)
	if err != nil {
		return false
	}
	return u.Role == "admin"
}
