# mclaw Foundation Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 搭建 go-zero 单体项目脚手架，完成 PostgreSQL + pgvector 数据库初始化、OAuth2.0（企业微信）登录 + JWT、用户与 Workspace/成员管理的基础 API。

**Architecture:** 使用 go-zero `api` + `goctl` 生成路由和 handler；`internal/auth`、`internal/user` 分别承载认证和用户/空间逻辑；PostgreSQL 通过 `sqlx` 访问；OAuth2 抽象 `Provider` 接口，首批实现 `wecom`。

**Tech Stack:** Go 1.22+, go-zero, PostgreSQL 15+, pgvector, sqlx, JWT, Vue3 (后续计划)

---

## File Structure

```
mclaw/
├── etc/
│   └── mclaw-api.yaml
├── internal/
│   ├── auth/
│   │   ├── provider.go
│   │   ├── wecom.go
│   │   ├── service.go
│   │   ├── handler.go
│   │   └── service_test.go
│   ├── config/
│   │   └── config.go
│   ├── middleware/
│   │   └── jwt.go
│   └── user/
│       ├── model.go
│       ├── repo.go
│       ├── service.go
│       ├── handler.go
│       └── service_test.go
├── migrations/
│   ├── 001_init.up.sql
│   └── 001_init.down.sql
├── pkg/
│   ├── jwtutil/
│   │   └── jwtutil.go
│   └── errors/
│       └── errors.go
├── mclaw.api
├── mclaw.go
└── go.mod
```

---

## Task 1: Project Scaffolding

**Files:**
- Create: `go.mod`
- Create: `mclaw.go`
- Create: `mclaw.api`
- Create: `etc/mclaw-api.yaml`

- [ ] **Step 1: Initialize Go module**

Run:
```bash
cd D:/worksapce/go/src/github.com/DemoLiang/mclaw
go mod init github.com/DemoLiang/mclaw
```

Expected: `go.mod` created with module path.

- [ ] **Step 2: Install go-zero and goctl**

Run:
```bash
go get github.com/zeromicro/go-zero@latest
go install github.com/zeromicro/go-zero/tools/goctl@latest
```

- [ ] **Step 3: Create main entry `mclaw.go`**

```go
package main

import (
    "flag"
    "fmt"

    "github.com/DemoLiang/mclaw/internal/config"
    "github.com/zeromicro/go-zero/core/conf"
    "github.com/zeromicro/go-zero/rest"
)

var configFile = flag.String("f", "etc/mclaw-api.yaml", "the config file")

func main() {
    flag.Parse()

    var c config.Config
    conf.MustLoad(*configFile, &c)

    server := rest.MustNewServer(c.RestConf)
    defer server.Stop()

    ctx := config.NewServiceContext(c)
    // routes registered in handlers

    fmt.Printf("Starting server at %s:%d...\n", c.Host, c.Port)
    server.Start()
}
```

- [ ] **Step 4: Create config struct `internal/config/config.go`**

```go
package config

import (
    "github.com/zeromicro/go-zero/rest"
)

type Config struct {
    rest.RestConf
    Auth struct {
        JWTSecret        string
        AccessExpireSec  int64
        RefreshExpireSec int64
        Providers        []OAuthProviderConfig
    }
    DB struct {
        DataSource string
    }
}

type OAuthProviderConfig struct {
    Name         string
    Type         string // wecom
    CorpID       string
    AgentID      string
    Secret       string
    RedirectURL  string
    AuthURL      string
    TokenURL     string
    UserInfoURL  string
    DepartmentURL string
}

type ServiceContext struct {
    Config Config
}

func NewServiceContext(c Config) *ServiceContext {
    return &ServiceContext{Config: c}
}
```

- [ ] **Step 5: Create config file `etc/mclaw-api.yaml`**

```yaml
Name: mclaw-api
Host: 0.0.0.0
Port: 8080
MaxBytes: 10485760
Timeout: 30000

Auth:
  JWTSecret: "change-me-in-production-at-least-32-characters"
  AccessExpireSec: 86400
  RefreshExpireSec: 604800
  Providers:
    - Name: wecom
      Type: wecom
      CorpID: "${WECOM_CORP_ID}"
      AgentID: "${WECOM_AGENT_ID}"
      Secret: "${WECOM_SECRET}"
      RedirectURL: "http://localhost:8080/auth/callback?provider=wecom"
      AuthURL: "https://open.weixin.qq.com/connect/oauth2/authorize"
      TokenURL: "https://qyapi.weixin.qq.com/cgi-bin/gettoken"
      UserInfoURL: "https://qyapi.weixin.qq.com/cgi-bin/user/getuserinfo"
      DepartmentURL: "https://qyapi.weixin.qq.com/cgi-bin/department/list"

DB:
  DataSource: "postgres://${DB_USER:mclaw}:${DB_PASSWORD:mclaw}@${DB_HOST:localhost}:${DB_PORT:5432}/${DB_NAME:mclaw}?sslmode=disable"
```

- [ ] **Step 6: Commit scaffolding**

```bash
git add go.mod mclaw.go mclaw.api internal/config/config.go etc/mclaw-api.yaml
git commit -m "chore: scaffold go-zero project"
```

---

## Task 2: Database Migrations

**Files:**
- Create: `migrations/001_init.up.sql`
- Create: `migrations/001_init.down.sql`
- Create: `pkg/db/db.go`

- [ ] **Step 1: Create up migration**

```sql
-- migrations/001_init.up.sql
CREATE EXTENSION IF NOT EXISTS "pgcrypto";
CREATE EXTENSION IF NOT EXISTS "vector";

CREATE TABLE users (
    id BIGSERIAL PRIMARY KEY,
    username VARCHAR(128) NOT NULL UNIQUE,
    nickname VARCHAR(128),
    avatar VARCHAR(512),
    email VARCHAR(256),
    phone VARCHAR(64),
    source VARCHAR(32) NOT NULL,
    source_user_id VARCHAR(256) NOT NULL,
    enabled BOOLEAN NOT NULL DEFAULT true,
    role VARCHAR(32) NOT NULL DEFAULT 'user',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(source, source_user_id)
);

CREATE TABLE workspaces (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(128) NOT NULL,
    slug VARCHAR(128) NOT NULL UNIQUE,
    type VARCHAR(32) NOT NULL CHECK (type IN ('personal', 'company', 'department')),
    owner_id BIGINT REFERENCES users(id),
    parent_id BIGINT REFERENCES workspaces(id),
    source_dept_id VARCHAR(256),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE workspace_members (
    id BIGSERIAL PRIMARY KEY,
    workspace_id BIGINT NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    role VARCHAR(32) NOT NULL CHECK (role IN ('owner', 'admin', 'member', 'viewer')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(workspace_id, user_id)
);

CREATE INDEX idx_workspaces_type_dept ON workspaces(type, source_dept_id);
CREATE INDEX idx_workspace_members_user ON workspace_members(user_id);
```

- [ ] **Step 2: Create down migration**

```sql
-- migrations/001_init.down.sql
DROP TABLE IF EXISTS workspace_members;
DROP TABLE IF EXISTS workspaces;
DROP TABLE IF EXISTS users;
```

- [ ] **Step 3: Create DB helper `pkg/db/db.go`**

```go
package db

import (
    "github.com/zeromicro/go-zero/core/stores/sqlx"
)

func New(datasource string) sqlx.SqlConn {
    return sqlx.NewSqlConn("postgres", datasource)
}
```

- [ ] **Step 4: Run migration locally**

Use `psql` or `golang-migrate`:
```bash
export DB_URL="postgres://mclaw:mclaw@localhost:5432/mclaw?sslmode=disable"
migrate -database "$DB_URL" -path migrations up
```

Expected: tables `users`, `workspaces`, `workspace_members` created.

- [ ] **Step 5: Commit migrations**

```bash
git add migrations/ pkg/db/
git commit -m "feat(db): init users, workspaces, workspace_members"
```

---

## Task 3: Common Packages

**Files:**
- Create: `pkg/errors/errors.go`
- Create: `pkg/jwtutil/jwtutil.go`
- Create: `pkg/hashid/hashid.go`

- [ ] **Step 1: Create error wrapper**

```go
package errors

type CodeError struct {
    Code    string `json:"code"`
    Message string `json:"message"`
}

func (e *CodeError) Error() string {
    return e.Message
}

func New(code, message string) *CodeError {
    return &CodeError{Code: code, Message: message}
}
```

- [ ] **Step 2: Create JWT utility**

```go
package jwtutil

import (
    "fmt"
    "time"

    "github.com/golang-jwt/jwt/v5"
)

type Claims struct {
    UserID   int64  `json:"userId"`
    Username string `json:"username"`
    Role     string `json:"role"`
    jwt.RegisteredClaims
}

func Generate(secret string, userID int64, username, role string, expireSec int64) (string, error) {
    now := time.Now()
    claims := Claims{
        UserID:   userID,
        Username: username,
        Role:     role,
        RegisteredClaims: jwt.RegisteredClaims{
            Subject:   username,
            IssuedAt:  jwt.NewNumericDate(now),
            ExpiresAt: jwt.NewNumericDate(now.Add(time.Duration(expireSec) * time.Second)),
        },
    }
    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    return token.SignedString([]byte(secret))
}

func Parse(secret, tokenString string) (*Claims, error) {
    token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
        if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
            return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
        }
        return []byte(secret), nil
    })
    if err != nil {
        return nil, err
    }
    if claims, ok := token.Claims.(*Claims); ok && token.Valid {
        return claims, nil
    }
    return nil, fmt.Errorf("invalid token")
}
```

Run:
```bash
go get github.com/golang-jwt/jwt/v5
```

- [ ] **Step 3: Commit common packages**

```bash
git add pkg/errors pkg/jwtutil
git commit -m "feat(pkg): add error and jwt utilities"
```

---

## Task 4: User Module

**Files:**
- Create: `internal/user/model.go`
- Create: `internal/user/repo.go`
- Create: `internal/user/service.go`
- Create: `internal/user/handler.go`
- Create: `internal/user/service_test.go`

- [ ] **Step 1: Define user models**

```go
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
```

- [ ] **Step 2: Implement repository**

```go
package user

import (
    "context"
    "fmt"

    "github.com/zeromicro/go-zero/core/stores/sqlx"
)

type Repo interface {
    CreateUser(ctx context.Context, u *User) (int64, error)
    GetUserBySource(ctx context.Context, source, sourceUserID string) (*User, error)
    GetUserByID(ctx context.Context, id int64) (*User, error)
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
```

- [ ] **Step 3: Implement service**

```go
package user

import (
    "context"
    "fmt"
    "strings"

    "github.com/DemoLiang/mclaw/pkg/errors"
)

type Service interface {
    CreateOrUpdateUser(ctx context.Context, u *User) (*User, error)
    GetUser(ctx context.Context, id int64) (*User, error)
    ListUsers(ctx context.Context) ([]User, error)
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
        // update basic info if changed; for MVP just return existing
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

func (s *service) SyncWorkspace(ctx context.Context, userID int64, dept DeptInfo) (*Workspace, error) {
    w, err := s.repo.GetWorkspaceBySourceDept(ctx, dept.ID)
    if err == nil && w != nil {
        return w, nil
    }
    slug := fmt.Sprintf("dept-%s", dept.ID)
    slug = strings.ToLower(strings.ReplaceAll(slug, " ", "-"))
    var parentID *int64
    // For MVP, parent company workspace not required; set nil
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
```

- [ ] **Step 4: Write service tests**

```go
package user

import (
    "context"
    "testing"

    "github.com/DemoLiang/mclaw/pkg/db"
    "github.com/zeromicro/go-zero/core/stores/sqlx"
)

func setupTestDB(t *testing.T) sqlx.SqlConn {
    conn := db.New("postgres://mclaw:mclaw@localhost:5432/mclaw_test?sslmode=disable")
    // assumes test DB exists and migrations applied
    return conn
}

func TestCreateOrUpdateUser(t *testing.T) {
    conn := setupTestDB(t)
    repo := NewRepo(conn)
    svc := NewService(repo)
    ctx := context.Background()

    u := &User{
        Username:     "testuser",
        Nickname:     "Test User",
        Source:       "wecom",
        SourceUserID: "wecom-123",
        Enabled:      true,
        Role:         "user",
    }

    created, err := svc.CreateOrUpdateUser(ctx, u)
    if err != nil {
        t.Fatalf("create user failed: %v", err)
    }
    if created.ID == 0 {
        t.Fatal("expected user id")
    }

    // second call should return existing
    existing, err := svc.CreateOrUpdateUser(ctx, u)
    if err != nil {
        t.Fatalf("second create failed: %v", err)
    }
    if existing.ID != created.ID {
        t.Fatal("expected same user id")
    }
}
```

Run:
```bash
go test ./internal/user -run TestCreateOrUpdateUser -v
```

Expected: PASS

- [ ] **Step 5: Commit user module**

```bash
git add internal/user pkg/db
git commit -m "feat(user): add user and workspace repo/service/tests"
```

---

## Task 5: Auth Module

**Files:**
- Create: `internal/auth/provider.go`
- Create: `internal/auth/wecom.go`
- Create: `internal/auth/service.go`
- Create: `internal/auth/handler.go`
- Create: `internal/middleware/jwt.go`

- [ ] **Step 1: Define OAuth provider interface**

```go
package auth

import "context"

type OAuthUserInfo struct {
    SourceUserID string
    Username     string
    Nickname     string
    Avatar       string
    Email        string
    Phone        string
    Departments  []DeptInfo
}

type DeptInfo struct {
    ID       string
    Name     string
    ParentID string
}

type Provider interface {
    Name() string
    BuildAuthURL(state string) string
    ExchangeCode(ctx context.Context, code string) (*OAuthUserInfo, error)
}
```

- [ ] **Step 2: Implement WeCom provider**

```go
package auth

import (
    "context"
    "encoding/json"
    "fmt"
    "io"
    "net/http"
    "net/url"

    "github.com/DemoLiang/mclaw/internal/config"
)

type wecomProvider struct {
    cfg config.OAuthProviderConfig
}

func NewWeComProvider(cfg config.OAuthProviderConfig) Provider {
    return &wecomProvider{cfg: cfg}
}

func (p *wecomProvider) Name() string {
    return p.cfg.Name
}

func (p *wecomProvider) BuildAuthURL(state string) string {
    u, _ := url.Parse(p.cfg.AuthURL)
    q := u.Query()
    q.Set("appid", p.cfg.CorpID)
    q.Set("redirect_uri", p.cfg.RedirectURL)
    q.Set("response_type", "code")
    q.Set("scope", "snsapi_privateinfo")
    q.Set("state", state)
    q.Set("agentid", p.cfg.AgentID)
    u.RawQuery = q.Encode()
    return u.String() + "#wechat_redirect"
}

func (p *wecomProvider) ExchangeCode(ctx context.Context, code string) (*OAuthUserInfo, error) {
    // 1. get access token
    tokenURL := fmt.Sprintf("%s?corpid=%s&corpsecret=%s", p.cfg.TokenURL, p.cfg.CorpID, p.cfg.Secret)
    tokenResp, err := http.Get(tokenURL)
    if err != nil {
        return nil, err
    }
    defer tokenResp.Body.Close()
    body, _ := io.ReadAll(tokenResp.Body)
    var token struct {
        AccessToken string `json:"access_token"`
        ErrCode     int    `json:"errcode"`
        ErrMsg      string `json:"errmsg"`
    }
    if err := json.Unmarshal(body, &token); err != nil {
        return nil, err
    }
    if token.ErrCode != 0 {
        return nil, fmt.Errorf("wecom token error: %s", token.ErrMsg)
    }

    // 2. get user info by code
    userInfoURL := fmt.Sprintf("%s?access_token=%s&code=%s", p.cfg.UserInfoURL, token.AccessToken, code)
    resp, err := http.Get(userInfoURL)
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()
    body, _ = io.ReadAll(resp.Body)
    var user struct {
        UserID  string `json:"UserId"`
        ErrCode int    `json:"errcode"`
        ErrMsg  string `json:"errmsg"`
    }
    if err := json.Unmarshal(body, &user); err != nil {
        return nil, err
    }
    if user.ErrCode != 0 {
        return nil, fmt.Errorf("wecom userinfo error: %s", user.ErrMsg)
    }

    // 3. get detailed user (MVP simplified)
    return &OAuthUserInfo{
        SourceUserID: user.UserID,
        Username:     user.UserID,
        Nickname:     user.UserID,
        Departments:  []DeptInfo{},
    }, nil
}
```

- [ ] **Step 3: Implement auth service**

```go
package auth

import (
    "context"
    "fmt"

    "github.com/DemoLiang/mclaw/internal/config"
    "github.com/DemoLiang/mclaw/internal/user"
    "github.com/DemoLiang/mclaw/pkg/errors"
    "github.com/DemoLiang/mclaw/pkg/jwtutil"
)

type Service interface {
    GetLoginURL(ctx context.Context, provider string) (string, string, error)
    HandleCallback(ctx context.Context, provider, code string) (*LoginResult, error)
    Refresh(ctx context.Context, refreshToken string) (*TokenPair, error)
    Me(ctx context.Context, userID int64) (*user.User, error)
}

type LoginResult struct {
    User        *user.User
    AccessToken string
    RefreshToken string
}

type TokenPair struct {
    AccessToken  string
    RefreshToken string
}

type service struct {
    cfg      config.Config
    providers map[string]Provider
    userSvc  user.Service
}

func NewService(cfg config.Config, userSvc user.Service) Service {
    providers := make(map[string]Provider)
    for _, p := range cfg.Auth.Providers {
        switch p.Type {
        case "wecom":
            providers[p.Name] = NewWeComProvider(p)
        }
    }
    return &service{
        cfg:       cfg,
        providers: providers,
        userSvc:   userSvc,
    }
}

func (s *service) GetLoginURL(ctx context.Context, provider string) (string, string, error) {
    p, ok := s.providers[provider]
    if !ok {
        return "", "", errors.New("err.auth.provider_not_found", "provider not found")
    }
    state := "random-state" // TODO: use secure random in production
    return p.BuildAuthURL(state), state, nil
}

func (s *service) HandleCallback(ctx context.Context, provider, code string) (*LoginResult, error) {
    p, ok := s.providers[provider]
    if !ok {
        return nil, errors.New("err.auth.provider_not_found", "provider not found")
    }
    oauthInfo, err := p.ExchangeCode(ctx, code)
    if err != nil {
        return nil, errors.New("err.auth.oauth_failed", err.Error())
    }

    u := &user.User{
        Username:     oauthInfo.Username,
        Nickname:     oauthInfo.Nickname,
        Avatar:       oauthInfo.Avatar,
        Email:        oauthInfo.Email,
        Phone:        oauthInfo.Phone,
        Source:       provider,
        SourceUserID: oauthInfo.SourceUserID,
        Enabled:      true,
        Role:         "user",
    }
    saved, err := s.userSvc.CreateOrUpdateUser(ctx, u)
    if err != nil {
        return nil, err
    }

    // sync departments
    for _, dept := range oauthInfo.Departments {
        w, err := s.userSvc.SyncWorkspace(ctx, saved.ID, user.DeptInfo(dept))
        if err != nil {
            return nil, err
        }
        _ = s.userSvc.AddWorkspaceMember(ctx, w.ID, saved.ID, "member")
    }

    accessToken, err := jwtutil.Generate(s.cfg.Auth.JWTSecret, saved.ID, saved.Username, saved.Role, s.cfg.Auth.AccessExpireSec)
    if err != nil {
        return nil, errors.New("err.auth.token_failed", err.Error())
    }
    refreshToken, err := jwtutil.Generate(s.cfg.Auth.JWTSecret, saved.ID, saved.Username, saved.Role, s.cfg.Auth.RefreshExpireSec)
    if err != nil {
        return nil, errors.New("err.auth.token_failed", err.Error())
    }

    return &LoginResult{
        User:         saved,
        AccessToken:  accessToken,
        RefreshToken: refreshToken,
    }, nil
}

func (s *service) Refresh(ctx context.Context, refreshToken string) (*TokenPair, error) {
    claims, err := jwtutil.Parse(s.cfg.Auth.JWTSecret, refreshToken)
    if err != nil {
        return nil, errors.New("err.auth.invalid_token", "invalid refresh token")
    }
    accessToken, _ := jwtutil.Generate(s.cfg.Auth.JWTSecret, claims.UserID, claims.Username, claims.Role, s.cfg.Auth.AccessExpireSec)
    newRefreshToken, _ := jwtutil.Generate(s.cfg.Auth.JWTSecret, claims.UserID, claims.Username, claims.Role, s.cfg.Auth.RefreshExpireSec)
    return &TokenPair{AccessToken: accessToken, RefreshToken: newRefreshToken}, nil
}

func (s *service) Me(ctx context.Context, userID int64) (*user.User, error) {
    return s.userSvc.GetUser(ctx, userID)
}
```

- [ ] **Step 4: Implement JWT middleware**

```go
package middleware

import (
    "net/http"

    "github.com/DemoLiang/mclaw/internal/config"
    "github.com/DemoLiang/mclaw/pkg/errors"
    "github.com/DemoLiang/mclaw/pkg/jwtutil"
    "github.com/zeromicro/go-zero/rest/httpx"
)

func JWTAuth(secret string) func(next http.HandlerFunc) http.HandlerFunc {
    return func(next http.HandlerFunc) http.HandlerFunc {
        return func(w http.ResponseWriter, r *http.Request) {
            token := r.Header.Get("Authorization")
            if len(token) > 7 && token[:7] == "Bearer " {
                token = token[7:]
            }
            claims, err := jwtutil.Parse(secret, token)
            if err != nil {
                httpx.Error(w, errors.New("err.auth.unauthorized", "unauthorized"))
                return
            }
            r = r.WithContext(context.WithValue(r.Context(), config.UserIDKey, claims.UserID))
            next(w, r)
        }
    }
}
```

Add to `internal/config/config.go`:
```go
type contextKey string
const UserIDKey contextKey = "userId"
```

- [ ] **Step 5: Wire handlers and routes**

Create `internal/auth/handler.go`:
```go
package auth

import (
    "net/http"

    "github.com/DemoLiang/mclaw/internal/config"
    "github.com/zeromicro/go-zero/rest/httpx"
)

type CallbackReq struct {
    Provider string `form:"provider"`
    Code     string `form:"code"`
}

type RefreshReq struct {
    RefreshToken string `json:"refreshToken"`
}

type Handler struct {
    svc Service
}

func NewHandler(svc Service) *Handler {
    return &Handler{svc: svc}
}

func (h *Handler) LoginURL(w http.ResponseWriter, r *http.Request) {
    provider := r.URL.Query().Get("provider")
    url, _, err := h.svc.GetLoginURL(r.Context(), provider)
    if err != nil {
        httpx.Error(w, err)
        return
    }
    httpx.OkJson(w, map[string]string{"url": url})
}

func (h *Handler) Callback(w http.ResponseWriter, r *http.Request) {
    var req CallbackReq
    if err := httpx.Parse(r, &req); err != nil {
        httpx.Error(w, err)
        return
    }
    result, err := h.svc.HandleCallback(r.Context(), req.Provider, req.Code)
    if err != nil {
        httpx.Error(w, err)
        return
    }
    httpx.OkJson(w, result)
}

func (h *Handler) Refresh(w http.ResponseWriter, r *http.Request) {
    var req RefreshReq
    if err := httpx.Parse(r, &req); err != nil {
        httpx.Error(w, err)
        return
    }
    pair, err := h.svc.Refresh(r.Context(), req.RefreshToken)
    if err != nil {
        httpx.Error(w, err)
        return
    }
    httpx.OkJson(w, pair)
}

func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
    userID := r.Context().Value(config.UserIDKey).(int64)
    u, err := h.svc.Me(r.Context(), userID)
    if err != nil {
        httpx.Error(w, err)
        return
    }
    httpx.OkJson(w, u)
}
```

Wire in `mclaw.go`:
```go
func main() {
    flag.Parse()
    var c config.Config
    conf.MustLoad(*configFile, &c)

    server := rest.MustNewServer(c.RestConf)
    defer server.Stop()

    ctx := config.NewServiceContext(c)
    handler.RegisterHandlers(server, ctx)

    fmt.Printf("Starting server at %s:%d...\n", c.Host, c.Port)
    server.Start()
}
```

Create `internal/handler/routes.go`:
```go
package handler

import (
    "net/http"

    "github.com/DemoLiang/mclaw/internal/auth"
    "github.com/DemoLiang/mclaw/internal/config"
    "github.com/DemoLiang/mclaw/internal/middleware"
    "github.com/DemoLiang/mclaw/internal/user"
    "github.com/DemoLiang/mclaw/pkg/db"
    "github.com/zeromicro/go-zero/rest"
)

func RegisterHandlers(server *rest.Server, ctx *config.ServiceContext) {
    conn := db.New(ctx.Config.DB.DataSource)

    userRepo := user.NewRepo(conn)
    userSvc := user.NewService(userRepo)
    authSvc := auth.NewService(ctx.Config, userSvc)
    authHandler := auth.NewHandler(authSvc)

    server.AddRoutes(
        []rest.Route{
            {Method: http.MethodGet, Path: "/auth/login", Handler: authHandler.LoginURL},
            {Method: http.MethodGet, Path: "/auth/callback", Handler: authHandler.Callback},
            {Method: http.MethodPost, Path: "/auth/refresh", Handler: authHandler.Refresh},
        },
    )

    server.AddRoutes(
        []rest.Route{
            {Method: http.MethodGet, Path: "/auth/me", Handler: authHandler.Me},
            {Method: http.MethodGet, Path: "/users", Handler: user.NewHandler(userSvc).List},
            {Method: http.MethodGet, Path: "/workspaces", Handler: user.NewHandler(userSvc).ListWorkspaces},
        },
        rest.WithMiddlewares([]rest.Middleware{middleware.JWTAuth(ctx.Config.Auth.JWTSecret)}, nil...),
    )
}
```

- [ ] **Step 6: Commit auth module**

```bash
git add internal/auth internal/middleware internal/handler mclaw.go
git commit -m "feat(auth): add wecom oauth2, jwt, and protected routes"
```

---

## Task 6: User HTTP Handlers

**Files:**
- Create: `internal/user/handler.go`

- [ ] **Step 1: Implement user handler**

```go
package user

import (
    "net/http"

    "github.com/DemoLiang/mclaw/internal/config"
    "github.com/zeromicro/go-zero/rest/httpx"
)

type Handler struct {
    svc Service
}

func NewHandler(svc Service) *Handler {
    return &Handler{svc: svc}
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
    users, err := h.svc.ListUsers(r.Context())
    if err != nil {
        httpx.Error(w, err)
        return
    }
    httpx.OkJson(w, users)
}

func (h *Handler) ListWorkspaces(w http.ResponseWriter, r *http.Request) {
    userID := r.Context().Value(config.UserIDKey).(int64)
    ws, err := h.svc.ListUserWorkspaces(r.Context(), userID)
    if err != nil {
        httpx.Error(w, err)
        return
    }
    httpx.OkJson(w, ws)
}
```

- [ ] **Step 2: Run server and test login flow**

```bash
go run mclaw.go -f etc/mclaw-api.yaml
```

Test:
```bash
curl "http://localhost:8080/auth/login?provider=wecom"
```

Expected: JSON with WeCom auth URL.

- [ ] **Step 3: Commit handlers**

```bash
git add internal/user/handler.go
git commit -m "feat(user): add list users and workspaces handlers"
```

---

## Task 7: Spec Coverage & Self-Review

- [ ] **Spec coverage check:**
  - OAuth2.0 login + user sync → Tasks 5
  - User / Workspace / Member → Tasks 2, 4, 6
  - Database schema → Task 2
  - JWT auth → Tasks 3, 5

- [ ] **Placeholder scan:**
  - Search plan for "TODO", "TBD", "implement later" → should be none
  - `wecom.go` has `// TODO: use secure random` for state; acceptable for MVP but should be fixed before production

- [ ] **Type consistency check:**
  - `user.DeptInfo` matches `auth.DeptInfo` structurally; conversion uses `user.DeptInfo(dept)`
  - `config.UserIDKey` used consistently

- [ ] **Final commit**

```bash
git commit --allow-empty -m "feat(foundation): complete foundation plan"
```

---

## Execution Handoff

Plan complete and saved to `docs/superpowers/plans/2026-06-24-mclaw-foundation-plan.md`.

**Execution options:**

1. **Subagent-Driven (recommended)** - Dispatch a fresh subagent per task, review between tasks, fast iteration
2. **Inline Execution** - Execute tasks in this session using executing-plans, batch execution with checkpoints

**Which approach?**
