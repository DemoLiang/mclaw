# mclaw Knowledge Base Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 实现知识库（Knowledge Base）的完整生命周期：CRUD、文档上传与解析、文本分块、embedding 写入 pgvector、向量检索、ACL 权限控制。

**Architecture：** 在 go-zero 单体服务中新增 `internal/kb` 模块；文档存储用本地磁盘；分块与 embedding 通过 `internal/llm` 的 embedding 客户端完成；权限通过 `kb_acls` 表 + service 层统一判定。

**Tech Stack：** Go, go-zero, PostgreSQL + pgvector, sqlx, OpenAI-compatible embedding API

**前置依赖：** foundation 计划完成（users, workspaces 表已存在，JWT 中间件可用）

---

## File Structure

```
internal/kb/
├── model.go
├── repo.go
├── acl.go
├── service.go
├── handler.go
├── document.go
├── chunk.go
└── service_test.go
pkg/filestore/
├── filestore.go
└── local.go
migrations/
├── 002_kb.up.sql
└── 002_kb.down.sql
```

---

## Task 1: Database Migration for KB

**Files:**
- Create: `migrations/002_kb.up.sql`
- Create: `migrations/002_kb.down.sql`

- [ ] **Step 1: Create up migration**

```sql
CREATE TABLE knowledge_bases (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(128) NOT NULL,
    description TEXT,
    owner_type VARCHAR(32) NOT NULL CHECK (owner_type IN ('user', 'workspace')),
    owner_id BIGINT NOT NULL,
    workspace_id BIGINT NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    embedding_model VARCHAR(128) NOT NULL DEFAULT 'text-embedding-3-small',
    status VARCHAR(32) NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'processing', 'error')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE kb_acls (
    id BIGSERIAL PRIMARY KEY,
    kb_id BIGINT NOT NULL REFERENCES knowledge_bases(id) ON DELETE CASCADE,
    subject_type VARCHAR(32) NOT NULL CHECK (subject_type IN ('user', 'workspace', 'department', 'role')),
    subject_id VARCHAR(256) NOT NULL,
    permission VARCHAR(32) NOT NULL CHECK (permission IN ('read', 'write', 'admin')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(kb_id, subject_type, subject_id, permission)
);

CREATE TABLE kb_documents (
    id BIGSERIAL PRIMARY KEY,
    kb_id BIGINT NOT NULL REFERENCES knowledge_bases(id) ON DELETE CASCADE,
    filename VARCHAR(256) NOT NULL,
    file_path VARCHAR(512) NOT NULL,
    status VARCHAR(32) NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'processed', 'error')),
    token_count INT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE kb_chunks (
    id BIGSERIAL PRIMARY KEY,
    document_id BIGINT NOT NULL REFERENCES kb_documents(id) ON DELETE CASCADE,
    kb_id BIGINT NOT NULL REFERENCES knowledge_bases(id) ON DELETE CASCADE,
    content TEXT NOT NULL,
    embedding vector(1536),
    metadata JSONB,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_kb_owner ON knowledge_bases(owner_type, owner_id);
CREATE INDEX idx_kb_workspace ON knowledge_bases(workspace_id);
CREATE INDEX idx_kb_acl_kb ON kb_acls(kb_id);
CREATE INDEX idx_kb_chunks_kb ON kb_chunks(kb_id);
CREATE INDEX idx_kb_chunks_document ON kb_chunks(document_id);
```

- [ ] **Step 2: Create down migration**

```sql
DROP TABLE IF EXISTS kb_chunks;
DROP TABLE IF EXISTS kb_documents;
DROP TABLE IF EXISTS kb_acls;
DROP TABLE IF EXISTS knowledge_bases;
```

- [ ] **Step 3: Run migration**

```bash
export DB_URL="postgres://mclaw:mclaw@localhost:5432/mclaw?sslmode=disable"
migrate -database "$DB_URL" -path migrations up
```

- [ ] **Step 4: Commit**

```bash
git add migrations/002_kb.up.sql migrations/002_kb.down.sql
git commit -m "feat(db): add knowledge base tables"
```

---

## Task 2: File Store Package

**Files:**
- Create: `pkg/filestore/filestore.go`
- Create: `pkg/filestore/local.go`

- [ ] **Step 1: Define interface**

```go
package filestore

import "io"

type Store interface {
    Save(path string, reader io.Reader) (string, error)
    Open(path string) (io.ReadCloser, error)
}
```

- [ ] **Step 2: Implement local store**

```go
package filestore

import (
    "fmt"
    "io"
    "os"
    "path/filepath"
    "strings"
)

type LocalStore struct {
    BaseDir string
}

func NewLocalStore(baseDir string) *LocalStore {
    return &LocalStore{BaseDir: baseDir}
}

func (s *LocalStore) Save(relativePath string, reader io.Reader) (string, error) {
    if strings.Contains(relativePath, "..") {
        return "", fmt.Errorf("invalid path")
    }
    fullPath := filepath.Join(s.BaseDir, relativePath)
    dir := filepath.Dir(fullPath)
    if err := os.MkdirAll(dir, 0755); err != nil {
        return "", err
    }
    f, err := os.Create(fullPath)
    if err != nil {
        return "", err
    }
    defer f.Close()
    _, err = io.Copy(f, reader)
    return fullPath, err
}

func (s *LocalStore) Open(relativePath string) (io.ReadCloser, error) {
    if strings.Contains(relativePath, "..") {
        return nil, fmt.Errorf("invalid path")
    }
    fullPath := filepath.Join(s.BaseDir, relativePath)
    return os.Open(fullPath)
}
```

- [ ] **Step 3: Commit**

```bash
git add pkg/filestore
git commit -m "feat(filestore): add local file store"
```

---

## Task 3: KB Models and Repository

**Files:**
- Create: `internal/kb/model.go`
- Create: `internal/kb/repo.go`

- [ ] **Step 1: Define models**

```go
package kb

import "time"

type KnowledgeBase struct {
    ID             int64     `db:"id"`
    Name           string    `db:"name"`
    Description    string    `db:"description"`
    OwnerType      string    `db:"owner_type"`
    OwnerID        int64     `db:"owner_id"`
    WorkspaceID    int64     `db:"workspace_id"`
    EmbeddingModel string    `db:"embedding_model"`
    Status         string    `db:"status"`
    CreatedAt      time.Time `db:"created_at"`
    UpdatedAt      time.Time `db:"updated_at"`
}

type KBACL struct {
    ID           int64     `db:"id"`
    KBID         int64     `db:"kb_id"`
    SubjectType  string    `db:"subject_type"`
    SubjectID    string    `db:"subject_id"`
    Permission   string    `db:"permission"`
    CreatedAt    time.Time `db:"created_at"`
}

type Document struct {
    ID         int64     `db:"id"`
    KBID       int64     `db:"kb_id"`
    Filename   string    `db:"filename"`
    FilePath   string    `db:"file_path"`
    Status     string    `db:"status"`
    TokenCount int       `db:"token_count"`
    CreatedAt  time.Time `db:"created_at"`
    UpdatedAt  time.Time `db:"updated_at"`
}

type Chunk struct {
    ID         int64           `db:"id"`
    DocumentID int64           `db:"document_id"`
    KBID       int64           `db:"kb_id"`
    Content    string          `db:"content"`
    Embedding  interface{}     `db:"embedding"` // scan as string or []float32
    Metadata   map[string]any  `db:"metadata"`
    CreatedAt  time.Time       `db:"created_at"`
}
```

- [ ] **Step 2: Implement repository**

```go
package kb

import (
    "context"
    "fmt"
    "strings"

    "github.com/zeromicro/go-zero/core/stores/sqlx"
)

type Repo interface {
    CreateKB(ctx context.Context, kb *KnowledgeBase) (int64, error)
    GetKB(ctx context.Context, id int64) (*KnowledgeBase, error)
    ListKBsByWorkspace(ctx context.Context, workspaceID int64) ([]KnowledgeBase, error)
    DeleteKB(ctx context.Context, id int64) error

    CreateACL(ctx context.Context, acl *KBACL) error
    ListACLsByKB(ctx context.Context, kbID int64) ([]KBACL, error)
    DeleteACL(ctx context.Context, id int64) error

    CreateDocument(ctx context.Context, doc *Document) (int64, error)
    UpdateDocumentStatus(ctx context.Context, id int64, status string) error
    ListDocumentsByKB(ctx context.Context, kbID int64) ([]Document, error)

    CreateChunks(ctx context.Context, chunks []Chunk) error
    SearchChunks(ctx context.Context, kbIDs []int64, embedding []float32, limit int) ([]Chunk, error)
}

type repo struct {
    conn sqlx.SqlConn
}

func NewRepo(conn sqlx.SqlConn) Repo {
    return &repo{conn: conn}
}

func (r *repo) CreateKB(ctx context.Context, kb *KnowledgeBase) (int64, error) {
    query := `INSERT INTO knowledge_bases (name, description, owner_type, owner_id, workspace_id, embedding_model, status)
              VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING id`
    var id int64
    err := r.conn.QueryRowCtx(ctx, &id, query,
        kb.Name, kb.Description, kb.OwnerType, kb.OwnerID, kb.WorkspaceID, kb.EmbeddingModel, kb.Status)
    return id, err
}

func (r *repo) GetKB(ctx context.Context, id int64) (*KnowledgeBase, error) {
    query := `SELECT id, name, description, owner_type, owner_id, workspace_id, embedding_model, status, created_at, updated_at
              FROM knowledge_bases WHERE id = $1`
    var kb KnowledgeBase
    err := r.conn.QueryRowCtx(ctx, &kb, query, id)
    if err != nil {
        return nil, err
    }
    return &kb, nil
}

func (r *repo) ListKBsByWorkspace(ctx context.Context, workspaceID int64) ([]KnowledgeBase, error) {
    query := `SELECT id, name, description, owner_type, owner_id, workspace_id, embedding_model, status, created_at, updated_at
              FROM knowledge_bases WHERE workspace_id = $1 ORDER BY id`
    var kbs []KnowledgeBase
    err := r.conn.QueryRowsCtx(ctx, &kbs, query, workspaceID)
    return kbs, err
}

func (r *repo) DeleteKB(ctx context.Context, id int64) error {
    // cascade deletes chunks/docs/acls via FK
    _, err := r.conn.ExecCtx(ctx, "DELETE FROM knowledge_bases WHERE id = $1", id)
    return err
}

func (r *repo) CreateACL(ctx context.Context, acl *KBACL) error {
    query := `INSERT INTO kb_acls (kb_id, subject_type, subject_id, permission)
              VALUES ($1, $2, $3, $4)
              ON CONFLICT (kb_id, subject_type, subject_id, permission) DO NOTHING`
    _, err := r.conn.ExecCtx(ctx, query, acl.KBID, acl.SubjectType, acl.SubjectID, acl.Permission)
    return err
}

func (r *repo) ListACLsByKB(ctx context.Context, kbID int64) ([]KBACL, error) {
    query := `SELECT id, kb_id, subject_type, subject_id, permission, created_at FROM kb_acls WHERE kb_id = $1`
    var acls []KBACL
    err := r.conn.QueryRowsCtx(ctx, &acls, query, kbID)
    return acls, err
}

func (r *repo) DeleteACL(ctx context.Context, id int64) error {
    _, err := r.conn.ExecCtx(ctx, "DELETE FROM kb_acls WHERE id = $1", id)
    return err
}

func (r *repo) CreateDocument(ctx context.Context, doc *Document) (int64, error) {
    query := `INSERT INTO kb_documents (kb_id, filename, file_path, status, token_count)
              VALUES ($1, $2, $3, $4, $5) RETURNING id`
    var id int64
    err := r.conn.QueryRowCtx(ctx, &id, query, doc.KBID, doc.Filename, doc.FilePath, doc.Status, doc.TokenCount)
    return id, err
}

func (r *repo) UpdateDocumentStatus(ctx context.Context, id int64, status string) error {
    _, err := r.conn.ExecCtx(ctx, "UPDATE kb_documents SET status = $1, updated_at = NOW() WHERE id = $2", status, id)
    return err
}

func (r *repo) ListDocumentsByKB(ctx context.Context, kbID int64) ([]Document, error) {
    query := `SELECT id, kb_id, filename, file_path, status, token_count, created_at, updated_at
              FROM kb_documents WHERE kb_id = $1 ORDER BY id DESC`
    var docs []Document
    err := r.conn.QueryRowsCtx(ctx, &docs, query, kbID)
    return docs, err
}

func (r *repo) CreateChunks(ctx context.Context, chunks []Chunk) error {
    if len(chunks) == 0 {
        return nil
    }
    values := make([]string, 0, len(chunks))
    args := make([]interface{}, 0, len(chunks)*4)
    for i, c := range chunks {
        values = append(values, fmt.Sprintf("($%d, $%d, $%d, $%d)", i*4+1, i*4+2, i*4+3, i*4+4))
        args = append(args, c.DocumentID, c.KBID, c.Content, c.Embedding)
    }
    query := "INSERT INTO kb_chunks (document_id, kb_id, content, embedding) VALUES " + strings.Join(values, ",")
    _, err := r.conn.ExecCtx(ctx, query, args...)
    return err
}

func (r *repo) SearchChunks(ctx context.Context, kbIDs []int64, embedding []float32, limit int) ([]Chunk, error) {
    if len(kbIDs) == 0 {
        return nil, nil
    }
    placeholders := make([]string, len(kbIDs))
    args := make([]interface{}, 0, len(kbIDs)+1)
    for i, id := range kbIDs {
        placeholders[i] = fmt.Sprintf("$%d", i+1)
        args = append(args, id)
    }
    args = append(args, pgVectorLiteral(embedding))
    query := fmt.Sprintf(`SELECT id, document_id, kb_id, content, metadata, created_at
        FROM kb_chunks
        WHERE kb_id IN (%s)
        ORDER BY embedding <-> $%d
        LIMIT $%d`, strings.Join(placeholders, ","), len(kbIDs)+1, len(kbIDs)+2)
    args = append(args, limit)
    var chunks []Chunk
    err := r.conn.QueryRowsCtx(ctx, &chunks, query, args...)
    return chunks, err
}

func pgVectorLiteral(v []float32) string {
    parts := make([]string, len(v))
    for i, f := range v {
        parts[i] = fmt.Sprintf("%f", f)
    }
    return "[" + strings.Join(parts, ",") + "]"
}
```

- [ ] **Step 3: Commit**

```bash
git add internal/kb/model.go internal/kb/repo.go
git commit -m "feat(kb): add kb models and repository"
```

---

## Task 4: ACL Permission Logic

**Files:**
- Create: `internal/kb/acl.go`
- Create: `internal/kb/acl_test.go`

- [ ] **Step 1: Implement ACL checker**

```go
package kb

import (
    "context"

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
            // check if user is member of workspace
            if c.isMember(ctx, u.ID, acl.SubjectID) {
                return true
            }
        case "department":
            // check if user belongs to department workspace with source_dept_id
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
```

Note: add `import "fmt"` and helper methods `isMember`, `isInDepartment` by querying user service. For MVP, simplify:

```go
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
```

- [ ] **Step 2: Write ACL tests**

```go
package kb

import (
    "context"
    "testing"

    "github.com/DemoLiang/mclaw/internal/user"
)

type mockUserService struct{}

func (m *mockUserService) CreateOrUpdateUser(ctx context.Context, u *user.User) (*user.User, error) { return nil, nil }
func (m *mockUserService) GetUser(ctx context.Context, id int64) (*user.User, error) { return nil, nil }
func (m *mockUserService) ListUsers(ctx context.Context) ([]user.User, error) { return nil, nil }
func (m *mockUserService) SyncWorkspace(ctx context.Context, userID int64, dept user.DeptInfo) (*user.Workspace, error) { return nil, nil }
func (m *mockUserService) AddWorkspaceMember(ctx context.Context, workspaceID, userID int64, role string) error { return nil }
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
    if checker.CanReadKB(ctx, u, kb, acls2) {
        t.Fatal("expected cannot read")
    }
}
```

- [ ] **Step 3: Run tests**

```bash
go test ./internal/kb -run TestCanReadKB -v
```

Expected: PASS

- [ ] **Step 4: Commit**

```bash
git add internal/kb/acl.go internal/kb/acl_test.go
git commit -m "feat(kb): add kb acl checker and tests"
```

---

## Task 5: Document Parsing and Chunking

**Files:**
- Create: `internal/kb/document.go`
- Create: `internal/kb/chunk.go`

- [ ] **Step 1: Implement text extraction**

```go
package kb

import (
    "bufio"
    "io"
    "strings"
)

func ExtractText(reader io.Reader) (string, error) {
    // MVP: plain text only. PDF/DOCX parsing added later.
    var sb strings.Builder
    scanner := bufio.NewScanner(reader)
    scanner.Split(bufio.ScanLines)
    for scanner.Scan() {
        sb.WriteString(scanner.Text())
        sb.WriteString("\n")
    }
    return sb.String(), scanner.Err()
}
```

- [ ] **Step 2: Implement chunking**

```go
package kb

import "strings"

const (
    ChunkSize    = 500
    ChunkOverlap = 50
)

func SplitText(text string) []string {
    text = strings.TrimSpace(text)
    if text == "" {
        return nil
    }
    var chunks []string
    runes := []rune(text)
    for i := 0; i < len(runes); i += ChunkSize - ChunkOverlap {
        end := i + ChunkSize
        if end > len(runes) {
            end = len(runes)
        }
        chunks = append(chunks, string(runes[i:end]))
        if end == len(runes) {
            break
        }
    }
    return chunks
}
```

- [ ] **Step 3: Write chunking test**

```go
package kb

import "testing"

func TestSplitText(t *testing.T) {
    text := strings.Repeat("a", 1200)
    chunks := SplitText(text)
    if len(chunks) < 3 {
        t.Fatalf("expected at least 3 chunks, got %d", len(chunks))
    }
}
```

- [ ] **Step 4: Commit**

```bash
git add internal/kb/document.go internal/kb/chunk.go
git commit -m "feat(kb): add text extraction and chunking"
```

---

## Task 6: KB Service

**Files:**
- Create: `internal/kb/service.go`
- Create: `internal/kb/service_test.go`

- [ ] **Step 1: Define embedding client interface**

```go
package kb

import "context"

type Embedder interface {
    Embed(ctx context.Context, texts []string) ([][]float32, error)
}
```

- [ ] **Step 2: Implement service**

```go
package kb

import (
    "context"
    "fmt"
    "io"
    "path/filepath"
    "time"

    "github.com/DemoLiang/mclaw/internal/user"
    "github.com/DemoLiang/mclaw/pkg/errors"
    "github.com/DemoLiang/mclaw/pkg/filestore"
)

type Service interface {
    CreateKB(ctx context.Context, userID int64, req CreateKBReq) (*KnowledgeBase, error)
    GetKB(ctx context.Context, userID int64, kbID int64) (*KnowledgeBase, error)
    ListKBs(ctx context.Context, userID int64) ([]KnowledgeBase, error)
    DeleteKB(ctx context.Context, userID int64, kbID int64) error
    SetACL(ctx context.Context, userID int64, kbID int64, acls []ACLReq) error
    UploadDocument(ctx context.Context, userID int64, kbID int64, filename string, reader io.Reader) error
    Search(ctx context.Context, userID int64, kbID int64, query string, topK int) ([]Chunk, error)
}

type CreateKBReq struct {
    Name        string
    Description string
    OwnerType   string
    OwnerID     int64
    WorkspaceID int64
}

type ACLReq struct {
    SubjectType string
    SubjectID   string
    Permission  string
}

type service struct {
    repo      Repo
    userSvc   user.Service
    store     filestore.Store
    embedder  Embedder
    checker   *ACLChecker
}

func NewService(repo Repo, userSvc user.Service, store filestore.Store, embedder Embedder) Service {
    return &service{
        repo:     repo,
        userSvc:  userSvc,
        store:    store,
        embedder: embedder,
        checker:  NewACLChecker(userSvc),
    }
}

func (s *service) CreateKB(ctx context.Context, userID int64, req CreateKBReq) (*KnowledgeBase, error) {
    kb := &KnowledgeBase{
        Name:        req.Name,
        Description: req.Description,
        OwnerType:   req.OwnerType,
        OwnerID:     req.OwnerID,
        WorkspaceID: req.WorkspaceID,
        Status:      "active",
    }
    if kb.OwnerType == "" {
        kb.OwnerType = "user"
        kb.OwnerID = userID
    }
    id, err := s.repo.CreateKB(ctx, kb)
    if err != nil {
        return nil, errors.New("err.kb.create_failed", err.Error())
    }
    return s.repo.GetKB(ctx, id)
}

func (s *service) GetKB(ctx context.Context, userID int64, kbID int64) (*KnowledgeBase, error) {
    u, _ := s.userSvc.GetUser(ctx, userID)
    kb, err := s.repo.GetKB(ctx, kbID)
    if err != nil {
        return nil, errors.New("err.kb.not_found", "knowledge base not found")
    }
    acls, _ := s.repo.ListACLsByKB(ctx, kbID)
    if !s.checker.CanReadKB(ctx, u, kb, acls) {
        return nil, errors.New("err.kb.forbidden", "no permission")
    }
    return kb, nil
}

func (s *service) ListKBs(ctx context.Context, userID int64) ([]KnowledgeBase, error) {
    // MVP: list all KBs in user's workspaces, then filter by ACL
    ws, err := s.userSvc.ListUserWorkspaces(ctx, userID)
    if err != nil {
        return nil, err
    }
    var result []KnowledgeBase
    u, _ := s.userSvc.GetUser(ctx, userID)
    for _, w := range ws {
        kbs, err := s.repo.ListKBsByWorkspace(ctx, w.ID)
        if err != nil {
            continue
        }
        for _, kb := range kbs {
            acls, _ := s.repo.ListACLsByKB(ctx, kb.ID)
            if s.checker.CanReadKB(ctx, u, &kb, acls) {
                result = append(result, kb)
            }
        }
    }
    // also include user's private KBs
    privateKBs, _ := s.repo.ListKBsByWorkspace(ctx, 0) // if workspace_id=0 means personal? simplify later
    _ = privateKBs
    return result, nil
}

func (s *service) DeleteKB(ctx context.Context, userID int64, kbID int64) error {
    kb, err := s.GetKB(ctx, userID, kbID)
    if err != nil {
        return err
    }
    u, _ := s.userSvc.GetUser(ctx, userID)
    acls, _ := s.repo.ListACLsByKB(ctx, kbID)
    if !s.checker.CanWriteKB(ctx, u, kb, acls) {
        return errors.New("err.kb.forbidden", "no permission")
    }
    return s.repo.DeleteKB(ctx, kbID)
}

func (s *service) SetACL(ctx context.Context, userID int64, kbID int64, acls []ACLReq) error {
    kb, err := s.GetKB(ctx, userID, kbID)
    if err != nil {
        return err
    }
    u, _ := s.userSvc.GetUser(ctx, userID)
    existing, _ := s.repo.ListACLsByKB(ctx, kbID)
    if !s.checker.CanWriteKB(ctx, u, kb, existing) {
        return errors.New("err.kb.forbidden", "no permission")
    }
    // simple replace: delete all and recreate
    // MVP: just insert; duplicates ignored
    for _, acl := range acls {
        if err := s.repo.CreateACL(ctx, &KBACL{
            KBID:        kbID,
            SubjectType: acl.SubjectType,
            SubjectID:   acl.SubjectID,
            Permission:  acl.Permission,
        }); err != nil {
            return err
        }
    }
    return nil
}

func (s *service) UploadDocument(ctx context.Context, userID int64, kbID int64, filename string, reader io.Reader) error {
    kb, err := s.GetKB(ctx, userID, kbID)
    if err != nil {
        return err
    }
    u, _ := s.userSvc.GetUser(ctx, userID)
    acls, _ := s.repo.ListACLsByKB(ctx, kbID)
    if !s.checker.CanWriteKB(ctx, u, kb, acls) {
        return errors.New("err.kb.forbidden", "no permission")
    }

    relativePath := fmt.Sprintf("kb/%d/%d-%s", kbID, time.Now().Unix(), filepath.Base(filename))
    fullPath, err := s.store.Save(relativePath, reader)
    if err != nil {
        return errors.New("err.kb.file_save_failed", err.Error())
    }

    docID, err := s.repo.CreateDocument(ctx, &Document{
        KBID:     kbID,
        Filename: filename,
        FilePath: relativePath,
        Status:   "pending",
    })
    if err != nil {
        return err
    }

    // process in goroutine (MVP); production should use async queue
    go s.processDocument(context.Background(), kbID, docID, fullPath)
    return nil
}

func (s *service) processDocument(ctx context.Context, kbID, docID int64, path string) {
    f, err := s.store.Open(path)
    if err != nil {
        _ = s.repo.UpdateDocumentStatus(ctx, docID, "error")
        return
    }
    defer f.Close()

    text, err := ExtractText(f)
    if err != nil {
        _ = s.repo.UpdateDocumentStatus(ctx, docID, "error")
        return
    }

    chunks := SplitText(text)
    if len(chunks) == 0 {
        _ = s.repo.UpdateDocumentStatus(ctx, docID, "processed")
        return
    }

    embeddings, err := s.embedder.Embed(ctx, chunks)
    if err != nil {
        _ = s.repo.UpdateDocumentStatus(ctx, docID, "error")
        return
    }

    var dbChunks []Chunk
    for i, content := range chunks {
        emb := embeddings[i]
        dbChunks = append(dbChunks, Chunk{
            DocumentID: docID,
            KBID:       kbID,
            Content:    content,
            Embedding:  pgVectorLiteral(emb),
            Metadata:   map[string]any{"index": i},
        })
    }
    if err := s.repo.CreateChunks(ctx, dbChunks); err != nil {
        _ = s.repo.UpdateDocumentStatus(ctx, docID, "error")
        return
    }
    _ = s.repo.UpdateDocumentStatus(ctx, docID, "processed")
}

func (s *service) Search(ctx context.Context, userID int64, kbID int64, query string, topK int) ([]Chunk, error) {
    kb, err := s.GetKB(ctx, userID, kbID)
    if err != nil {
        return nil, err
    }
    embeddings, err := s.embedder.Embed(ctx, []string{query})
    if err != nil {
        return nil, errors.New("err.kb.embed_failed", err.Error())
    }
    return s.repo.SearchChunks(ctx, []int64{kb.ID}, embeddings[0], topK)
}
```

- [ ] **Step 3: Commit service**

```bash
git add internal/kb/service.go
git commit -m "feat(kb): add kb service with acl and document processing"
```

---

## Task 7: KB HTTP Handlers and Routes

**Files:**
- Create: `internal/kb/handler.go`
- Modify: `internal/handler/routes.go`

- [ ] **Step 1: Implement handler**

```go
package kb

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

type CreateKBReq struct {
    Name        string `json:"name"`
    Description string `json:"description"`
    OwnerType   string `json:"ownerType"`
    OwnerID     int64  `json:"ownerId"`
    WorkspaceID int64  `json:"workspaceId"`
}

type SetACLReq struct {
    ACLs []ACLReq `json:"acls"`
}

type SearchReq struct {
    Query string `json:"query"`
    TopK  int    `json:"topK,optional"`
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
    var req CreateKBReq
    if err := httpx.Parse(r, &req); err != nil {
        httpx.Error(w, err)
        return
    }
    userID := r.Context().Value(config.UserIDKey).(int64)
    kb, err := h.svc.CreateKB(r.Context(), userID, req)
    if err != nil {
        httpx.Error(w, err)
        return
    }
    httpx.OkJson(w, kb)
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
    userID := r.Context().Value(config.UserIDKey).(int64)
    kbs, err := h.svc.ListKBs(r.Context(), userID)
    if err != nil {
        httpx.Error(w, err)
        return
    }
    httpx.OkJson(w, kbs)
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
    userID := r.Context().Value(config.UserIDKey).(int64)
    kbID, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
    kb, err := h.svc.GetKB(r.Context(), userID, kbID)
    if err != nil {
        httpx.Error(w, err)
        return
    }
    httpx.OkJson(w, kb)
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
    userID := r.Context().Value(config.UserIDKey).(int64)
    kbID, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
    if err := h.svc.DeleteKB(r.Context(), userID, kbID); err != nil {
        httpx.Error(w, err)
        return
    }
    httpx.OkJson(w, map[string]string{"status": "ok"})
}

func (h *Handler) SetACL(w http.ResponseWriter, r *http.Request) {
    userID := r.Context().Value(config.UserIDKey).(int64)
    kbID, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
    var req SetACLReq
    if err := httpx.Parse(r, &req); err != nil {
        httpx.Error(w, err)
        return
    }
    if err := h.svc.SetACL(r.Context(), userID, kbID, req.ACLs); err != nil {
        httpx.Error(w, err)
        return
    }
    httpx.OkJson(w, map[string]string{"status": "ok"})
}

func (h *Handler) UploadDocument(w http.ResponseWriter, r *http.Request) {
    userID := r.Context().Value(config.UserIDKey).(int64)
    kbID, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)

    file, header, err := r.FormFile("file")
    if err != nil {
        httpx.Error(w, err)
        return
    }
    defer file.Close()

    if err := h.svc.UploadDocument(r.Context(), userID, kbID, header.Filename, file); err != nil {
        httpx.Error(w, err)
        return
    }
    httpx.OkJson(w, map[string]string{"status": "processing"})
}

func (h *Handler) Search(w http.ResponseWriter, r *http.Request) {
    userID := r.Context().Value(config.UserIDKey).(int64)
    kbID, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
    var req SearchReq
    if err := httpx.Parse(r, &req); err != nil {
        httpx.Error(w, err)
        return
    }
    if req.TopK == 0 {
        req.TopK = 5
    }
    chunks, err := h.svc.Search(r.Context(), userID, kbID, req.Query, req.TopK)
    if err != nil {
        httpx.Error(w, err)
        return
    }
    httpx.OkJson(w, chunks)
}
```

Add `import "strconv"` to handler.go.

- [ ] **Step 2: Register routes**

Modify `internal/handler/routes.go`:
```go
kbRepo := kb.NewRepo(conn)
kbSvc := kb.NewService(kbRepo, userSvc, filestore.NewLocalStore("data/files"), llm.NewEmbedder(c.LLM))
kbHandler := kb.NewHandler(kbSvc)

server.AddRoutes(
    []rest.Route{
        {Method: http.MethodPost, Path: "/kbs", Handler: kbHandler.Create},
        {Method: http.MethodGet, Path: "/kbs", Handler: kbHandler.List},
        {Method: http.MethodGet, Path: "/kbs/:id", Handler: kbHandler.Get},
        {Method: http.MethodDelete, Path: "/kbs/:id", Handler: kbHandler.Delete},
        {Method: http.MethodPost, Path: "/kbs/:id/acls", Handler: kbHandler.SetACL},
        {Method: http.MethodPost, Path: "/kbs/:id/documents", Handler: kbHandler.UploadDocument},
        {Method: http.MethodPost, Path: "/kbs/:id/search", Handler: kbHandler.Search},
    },
    rest.WithMiddlewares([]rest.Middleware{middleware.JWTAuth(ctx.Config.Auth.JWTSecret)}, nil...),
)
```

- [ ] **Step 3: Commit**

```bash
git add internal/kb/handler.go internal/handler/routes.go
git commit -m "feat(kb): add kb http handlers and routes"
```

---

## Task 8: Spec Coverage & Self-Review

- [ ] **Spec coverage:**
  - 知识库 CRUD → Tasks 3, 7
  - 文档上传/分块/embedding → Tasks 5, 6
  - 向量检索 → Task 6
  - ACL 权限 → Tasks 4, 6

- [ ] **Placeholder scan:**
  - Search `TODO`, `TBD` → none except production notes
  - `processDocument` uses goroutine; acceptable for MVP but should note async queue for production

- [ ] **Type consistency:**
  - `ACLReq` used in service and handler matches
  - `Chunk.Embedding` uses `interface{}` for pgvector literal string insertion

- [ ] **Final commit**

```bash
git commit --allow-empty -m "feat(kb): complete knowledge base plan"
```

---

## Execution Handoff

Plan complete and saved to `docs/superpowers/plans/2026-06-24-mclaw-kb-plan.md`.

**Execution options:**

1. **Subagent-Driven (recommended)** - Dispatch a fresh subagent per task, review between tasks, fast iteration
2. **Inline Execution** - Execute tasks in this session using executing-plans, batch execution with checkpoints

**Which approach?**
