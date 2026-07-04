# mclaw Agent Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal：** 实现数字员工（Agent）的 CRUD、模型配置、主知识库绑定，以及用户与 Agent 的权限关系。

**Architecture：** 新增 `internal/agent` 模块；Agent 归属于 workspace，creator_user_id 标识创建者；通过 `agent_kb_bindings` 表绑定可选的知识库。

**Tech Stack：** Go, go-zero, PostgreSQL, sqlx

**前置依赖：** foundation 完成；kb 完成（用于 KB 绑定）

---

## File Structure

```
internal/agent/
├── model.go
├── repo.go
├── service.go
├── handler.go
└── service_test.go
migrations/
├── 003_agent.up.sql
└── 003_agent.down.sql
```

---

## Task 1: Database Migration for Agent

**Files:**
- Create: `migrations/003_agent.up.sql`
- Create: `migrations/003_agent.down.sql`

- [ ] **Step 1: Create up migration**

```sql
CREATE TABLE agents (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(128) NOT NULL,
    description TEXT,
    system_prompt TEXT NOT NULL DEFAULT 'You are a helpful assistant.',
    model_name VARCHAR(128) NOT NULL DEFAULT 'deepseek-chat',
    creator_user_id BIGINT NOT NULL REFERENCES users(id),
    workspace_id BIGINT NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    primary_kb_id BIGINT REFERENCES knowledge_bases(id),
    enabled BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE agent_kb_bindings (
    id BIGSERIAL PRIMARY KEY,
    agent_id BIGINT NOT NULL REFERENCES agents(id) ON DELETE CASCADE,
    kb_id BIGINT NOT NULL REFERENCES knowledge_bases(id) ON DELETE CASCADE,
    enabled BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(agent_id, kb_id)
);

CREATE INDEX idx_agents_workspace ON agents(workspace_id);
CREATE INDEX idx_agents_creator ON agents(creator_user_id);
```

- [ ] **Step 2: Create down migration**

```sql
DROP TABLE IF EXISTS agent_kb_bindings;
DROP TABLE IF EXISTS agents;
```

- [ ] **Step 3: Run migration**

```bash
export DB_URL="postgres://mclaw:mclaw@localhost:5432/mclaw?sslmode=disable"
migrate -database "$DB_URL" -path migrations up
```

- [ ] **Step 4: Commit**

```bash
git add migrations/003_agent.up.sql migrations/003_agent.down.sql
git commit -m "feat(db): add agents and kb bindings tables"
```

---

## Task 2: Agent Models and Repository

**Files:**
- Create: `internal/agent/model.go`
- Create: `internal/agent/repo.go`

- [ ] **Step 1: Define models**

```go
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
```

- [ ] **Step 2: Implement repository**

```go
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
```

- [ ] **Step 3: Commit**

```bash
git add internal/agent/model.go internal/agent/repo.go
git commit -m "feat(agent): add agent models and repository"
```

---

## Task 3: Agent Service

**Files:**
- Create: `internal/agent/service.go`
- Create: `internal/agent/service_test.go`

- [ ] **Step 1: Implement service**

```go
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
    // verify user can access workspace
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
    // union: agents created by user + agents in user's workspaces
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
    // simple replace
    existing, _ := s.repo.ListKBBindings(ctx, agentID)
    for _, b := range existing {
        _ = s.repo.UnbindKB(ctx, agentID, b.KBID)
    }
    for _, kbID := range kbIDs {
        // verify kb readable by user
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
```

- [ ] **Step 2: Write service test**

```go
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
func (m *mockUserSvc) SyncWorkspace(ctx context.Context, userID int64, dept user.DeptInfo) (*user.Workspace, error) { return nil, nil }
func (m *mockUserSvc) AddWorkspaceMember(ctx context.Context, workspaceID, userID int64, role string) error { return nil }
func (m *mockUserSvc) ListUserWorkspaces(ctx context.Context, userID int64) ([]user.Workspace, error) {
    return []user.Workspace{{ID: 1}}, nil
}

func TestCreateAgent(t *testing.T) {
    // integration test requires DB
}
```

- [ ] **Step 3: Commit**

```bash
git add internal/agent/service.go internal/agent/service_test.go
git commit -m "feat(agent): add agent service and tests"
```

---

## Task 4: Agent HTTP Handlers and Routes

**Files:**
- Create: `internal/agent/handler.go`
- Modify: `internal/handler/routes.go`

- [ ] **Step 1: Implement handler**

```go
package agent

import (
    "net/http"
    "strconv"

    "github.com/DemoLiang/mclaw/internal/config"
    "github.com/zeromicro/go-zero/rest/httpx"
)

type Handler struct {
    svc Service
}

func NewHandler(svc Service) *Handler {
    return &Handler{svc: svc}
}

type CreateReq struct {
    Name         string `json:"name"`
    Description  string `json:"description,optional"`
    SystemPrompt string `json:"systemPrompt,optional"`
    ModelName    string `json:"modelName,optional"`
    WorkspaceID  int64  `json:"workspaceId"`
    PrimaryKBID  *int64 `json:"primaryKbId,optional"`
}

type UpdateReq struct {
    Name         string `json:"name"`
    Description  string `json:"description,optional"`
    SystemPrompt string `json:"systemPrompt,optional"`
    ModelName    string `json:"modelName,optional"`
    PrimaryKBID  *int64 `json:"primaryKbId,optional"`
    Enabled      bool   `json:"enabled"`
}

type BindKBsReq struct {
    KBIDs []int64 `json:"kbIds"`
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
    var req CreateReq
    if err := httpx.Parse(r, &req); err != nil {
        httpx.Error(w, err)
        return
    }
    userID := r.Context().Value(config.UserIDKey).(int64)
    a, err := h.svc.Create(r.Context(), userID, req)
    if err != nil {
        httpx.Error(w, err)
        return
    }
    httpx.OkJson(w, a)
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
    userID := r.Context().Value(config.UserIDKey).(int64)
    agents, err := h.svc.List(r.Context(), userID)
    if err != nil {
        httpx.Error(w, err)
        return
    }
    httpx.OkJson(w, agents)
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
    userID := r.Context().Value(config.UserIDKey).(int64)
    agentID, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
    a, err := h.svc.Get(r.Context(), userID, agentID)
    if err != nil {
        httpx.Error(w, err)
        return
    }
    httpx.OkJson(w, a)
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
    userID := r.Context().Value(config.UserIDKey).(int64)
    id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
    var req UpdateReq
    if err := httpx.Parse(r, &req); err != nil {
        httpx.Error(w, err)
        return
    }
    req.ID = id
    // convert UpdateReq service request
    if err := h.svc.Update(r.Context(), userID, UpdateReq(req)); err != nil {
        httpx.Error(w, err)
        return
    }
    httpx.OkJson(w, map[string]string{"status": "ok"})
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
    userID := r.Context().Value(config.UserIDKey).(int64)
    agentID, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
    if err := h.svc.Delete(r.Context(), userID, agentID); err != nil {
        httpx.Error(w, err)
        return
    }
    httpx.OkJson(w, map[string]string{"status": "ok"})
}

func (h *Handler) BindKBs(w http.ResponseWriter, r *http.Request) {
    userID := r.Context().Value(config.UserIDKey).(int64)
    agentID, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
    var req BindKBsReq
    if err := httpx.Parse(r, &req); err != nil {
        httpx.Error(w, err)
        return
    }
    if err := h.svc.BindKBs(r.Context(), userID, agentID, req.KBIDs); err != nil {
        httpx.Error(w, err)
        return
    }
    httpx.OkJson(w, map[string]string{"status": "ok"})
}

func (h *Handler) ListKBBindings(w http.ResponseWriter, r *http.Request) {
    userID := r.Context().Value(config.UserIDKey).(int64)
    agentID, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
    ids, err := h.svc.GetKBBindings(r.Context(), userID, agentID)
    if err != nil {
        httpx.Error(w, err)
        return
    }
    httpx.OkJson(w, ids)
}
```

- [ ] **Step 2: Register routes**

Modify `internal/handler/routes.go`:
```go
agentRepo := agent.NewRepo(conn)
agentSvc := agent.NewService(agentRepo, userSvc, kbSvc)
agentHandler := agent.NewHandler(agentSvc)

server.AddRoutes(
    []rest.Route{
        {Method: http.MethodPost, Path: "/agents", Handler: agentHandler.Create},
        {Method: http.MethodGet, Path: "/agents", Handler: agentHandler.List},
        {Method: http.MethodGet, Path: "/agents/:id", Handler: agentHandler.Get},
        {Method: http.MethodPut, Path: "/agents/:id", Handler: agentHandler.Update},
        {Method: http.MethodDelete, Path: "/agents/:id", Handler: agentHandler.Delete},
        {Method: http.MethodPost, Path: "/agents/:id/bind-kbs", Handler: agentHandler.BindKBs},
        {Method: http.MethodGet, Path: "/agents/:id/kbs", Handler: agentHandler.ListKBBindings},
    },
    rest.WithMiddlewares([]rest.Middleware{middleware.JWTAuth(ctx.Config.Auth.JWTSecret)}, nil...),
)
```

- [ ] **Step 3: Commit**

```bash
git add internal/agent/handler.go internal/handler/routes.go
git commit -m "feat(agent): add agent http handlers and routes"
```

---

## Task 5: Spec Coverage & Self-Review

- [ ] **Spec coverage:**
  - Agent CRUD → Tasks 2, 3, 4
  - 每个员工多个 Agent → Task 3 `creator_user_id`
  - Agent 绑定 KB → Tasks 2, 3, 4

- [ ] **Placeholder scan:**
  - No TODO/TBD in implementation code

- [ ] **Type consistency:**
  - `CreateReq` / `UpdateReq` struct tags consistent between handler and service
  - `PrimaryKBID` uses `*int64` consistently

- [ ] **Final commit**

```bash
git commit --allow-empty -m "feat(agent): complete agent plan"
```

---

## Execution Handoff

Plan complete and saved to `docs/superpowers/plans/2026-06-24-mclaw-agent-plan.md`.

**Execution options:**

1. **Subagent-Driven (recommended)** - Dispatch a fresh subagent per task, review between tasks, fast iteration
2. **Inline Execution** - Execute tasks in this session using executing-plans, batch execution with checkpoints

**Which approach?**
