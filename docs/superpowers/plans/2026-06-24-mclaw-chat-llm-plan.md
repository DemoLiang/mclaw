# mclaw Chat + LLM Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal：** 实现 OpenAI 兼容的 LLM 客户端、会话/消息管理、基于 Agent + 知识库的 SSE 流式对话、RAG prompt 组装。

**Architecture：** `internal/llm` 封装 HTTP 客户端和 embedding；`internal/chat` 处理会话、消息保存、检索上下文、流式输出。

**Tech Stack：** Go, go-zero, PostgreSQL, sqlx, SSE, OpenAI-compatible API

**前置依赖：** foundation、kb、agent 完成

---

## File Structure

```
internal/llm/
├── client.go
├── embedding.go
├── stream.go
└── client_test.go
internal/chat/
├── model.go
├── repo.go
├── service.go
├── handler.go
├── rag.go
└── service_test.go
migrations/
├── 004_chat.up.sql
└── 004_chat.down.sql
```

---

## Task 1: Database Migration for Chat

**Files:**
- Create: `migrations/004_chat.up.sql`
- Create: `migrations/004_chat.down.sql`

- [ ] **Step 1: Create up migration**

```sql
CREATE TABLE conversations (
    id BIGSERIAL PRIMARY KEY,
    conversation_id UUID NOT NULL UNIQUE DEFAULT gen_random_uuid(),
    user_id BIGINT NOT NULL REFERENCES users(id),
    agent_id BIGINT NOT NULL REFERENCES agents(id),
    workspace_id BIGINT NOT NULL REFERENCES workspaces(id),
    title VARCHAR(256),
    last_active_time TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE messages (
    id BIGSERIAL PRIMARY KEY,
    conversation_id UUID NOT NULL REFERENCES conversations(conversation_id) ON DELETE CASCADE,
    role VARCHAR(32) NOT NULL CHECK (role IN ('user', 'assistant', 'system', 'tool')),
    content TEXT,
    content_parts JSONB,
    token_usage INT,
    prompt_tokens INT,
    completion_tokens INT,
    runtime_model VARCHAR(128),
    runtime_provider VARCHAR(128),
    status VARCHAR(32) NOT NULL DEFAULT 'completed' CHECK (status IN ('generating', 'completed', 'stopped', 'failed')),
    metadata JSONB,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_conversations_user ON conversations(user_id);
CREATE INDEX idx_conversations_agent ON conversations(agent_id);
CREATE INDEX idx_messages_conversation ON messages(conversation_id, created_at);
```

- [ ] **Step 2: Create down migration**

```sql
DROP TABLE IF EXISTS messages;
DROP TABLE IF EXISTS conversations;
```

- [ ] **Step 3: Run migration**

```bash
export DB_URL="postgres://mclaw:mclaw@localhost:5432/mclaw?sslmode=disable"
migrate -database "$DB_URL" -path migrations up
```

- [ ] **Step 4: Commit**

```bash
git add migrations/004_chat.up.sql migrations/004_chat.down.sql
git commit -m "feat(db): add conversations and messages tables"
```

---

## Task 2: LLM Client

**Files:**
- Create: `internal/llm/client.go`
- Create: `internal/llm/embedding.go`
- Create: `internal/llm/stream.go`
- Modify: `internal/config/config.go`

- [ ] **Step 1: Add LLM config**

Modify `internal/config/config.go`:
```go
type Config struct {
    rest.RestConf
    Auth struct { ... }
    DB struct { ... }
    LLM LLMConfig
}

type LLMConfig struct {
    BaseURL      string
    APIKey       string
    ChatModel    string
    EmbeddingModel string
    TimeoutSec   int
}
```

Update `etc/mclaw-api.yaml`:
```yaml
LLM:
  BaseURL: "${LLM_BASE_URL:https://api.openai.com/v1}"
  APIKey: "${LLM_API_KEY:}"
  ChatModel: "${LLM_CHAT_MODEL:gpt-3.5-turbo}"
  EmbeddingModel: "${LLM_EMBEDDING_MODEL:text-embedding-3-small}"
  TimeoutSec: 60
```

- [ ] **Step 2: Implement LLM client**

```go
package llm

import (
    "bufio"
    "bytes"
    "context"
    "encoding/json"
    "fmt"
    "io"
    "net/http"
    "time"

    "github.com/DemoLiang/mclaw/internal/config"
)

type Client struct {
    cfg    config.LLMConfig
    client *http.Client
}

func NewClient(cfg config.LLMConfig) *Client {
    return &Client{
        cfg: cfg,
        client: &http.Client{Timeout: time.Duration(cfg.TimeoutSec) * time.Second},
    }
}

type Message struct {
    Role    string `json:"role"`
    Content string `json:"content"`
}

type ChatRequest struct {
    Model    string    `json:"model"`
    Messages []Message `json:"messages"`
    Stream   bool      `json:"stream"`
}

type ChatStreamEvent struct {
    Choices []struct {
        Delta struct {
            Content string `json:"content"`
        } `json:"delta"`
    } `json:"choices"`
}

func (c *Client) ChatStream(ctx context.Context, messages []Message) (chan string, error) {
    reqBody := ChatRequest{
        Model:    c.cfg.ChatModel,
        Messages: messages,
        Stream:   true,
    }
    data, _ := json.Marshal(reqBody)
    req, err := http.NewRequestWithContext(ctx, "POST", c.cfg.BaseURL+"/chat/completions", bytes.NewReader(data))
    if err != nil {
        return nil, err
    }
    req.Header.Set("Authorization", "Bearer "+c.cfg.APIKey)
    req.Header.Set("Content-Type", "application/json")

    resp, err := c.client.Do(req)
    if err != nil {
        return nil, err
    }
    if resp.StatusCode != http.StatusOK {
        body, _ := io.ReadAll(resp.Body)
        resp.Body.Close()
        return nil, fmt.Errorf("llm error %d: %s", resp.StatusCode, string(body))
    }

    out := make(chan string)
    go func() {
        defer close(out)
        defer resp.Body.Close()
        scanner := bufio.NewScanner(resp.Body)
        for scanner.Scan() {
            line := scanner.Text()
            if !strings.HasPrefix(line, "data: ") {
                continue
            }
            data := strings.TrimPrefix(line, "data: ")
            if data == "[DONE]" {
                return
            }
            var event ChatStreamEvent
            if err := json.Unmarshal([]byte(data), &event); err != nil {
                continue
            }
            for _, choice := range event.Choices {
                if choice.Delta.Content != "" {
                    out <- choice.Delta.Content
                }
            }
        }
    }()
    return out, nil
}
```

Add `import "strings"`.

- [ ] **Step 3: Implement embedding client**

```go
package llm

import (
    "bytes"
    "context"
    "encoding/json"
    "fmt"
    "io"
    "net/http"
)

type EmbeddingRequest struct {
    Input []string `json:"input"`
    Model string   `json:"model"`
}

type EmbeddingResponse struct {
    Data []struct {
        Embedding []float32 `json:"embedding"`
    } `json:"data"`
}

func (c *Client) Embed(ctx context.Context, texts []string) ([][]float32, error) {
    reqBody := EmbeddingRequest{Input: texts, Model: c.cfg.EmbeddingModel}
    data, _ := json.Marshal(reqBody)
    req, err := http.NewRequestWithContext(ctx, "POST", c.cfg.BaseURL+"/embeddings", bytes.NewReader(data))
    if err != nil {
        return nil, err
    }
    req.Header.Set("Authorization", "Bearer "+c.cfg.APIKey)
    req.Header.Set("Content-Type", "application/json")

    resp, err := c.client.Do(req)
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()
    if resp.StatusCode != http.StatusOK {
        body, _ := io.ReadAll(resp.Body)
        return nil, fmt.Errorf("embedding error %d: %s", resp.StatusCode, string(body))
    }
    var result EmbeddingResponse
    if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
        return nil, err
    }
    out := make([][]float32, len(result.Data))
    for i, d := range result.Data {
        out[i] = d.Embedding
    }
    return out, nil
}
```

- [ ] **Step 4: Commit**

```bash
git add internal/llm internal/config/config.go etc/mclaw-api.yaml
git commit -m "feat(llm): add openai-compatible chat and embedding client"
```

---

## Task 3: RAG Prompt Assembly

**Files:**
- Create: `internal/chat/rag.go`
- Create: `internal/chat/rag_test.go`

- [ ] **Step 1: Implement RAG assembler**

```go
package chat

import (
    "fmt"
    "strings"

    "github.com/DemoLiang/mclaw/internal/kb"
)

func BuildSystemPrompt(agentSystemPrompt string, chunks []kb.Chunk) string {
    var sb strings.Builder
    sb.WriteString(agentSystemPrompt)
    sb.WriteString("\n\nYou have access to the following reference materials:\n")
    for i, c := range chunks {
        sb.WriteString(fmt.Sprintf("\n[Source %d]:\n%s\n", i+1, c.Content))
    }
    sb.WriteString("\nAnswer based on the above references when relevant. Cite the source number if applicable.")
    return sb.String()
}
```

- [ ] **Step 2: Write test**

```go
package chat

import "testing"

func TestBuildSystemPrompt(t *testing.T) {
    chunks := []kb.Chunk{{Content: "company address is Beijing"}}
    prompt := BuildSystemPrompt("You are helpful.", chunks)
    if !strings.Contains(prompt, "Beijing") {
        t.Fatal("expected reference content in prompt")
    }
}
```

- [ ] **Step 3: Commit**

```bash
git add internal/chat/rag.go internal/chat/rag_test.go
git commit -m "feat(chat): add rag prompt assembler"
```

---

## Task 4: Chat Models and Repository

**Files:**
- Create: `internal/chat/model.go`
- Create: `internal/chat/repo.go`

- [ ] **Step 1: Define models**

```go
package chat

import "time"

type Conversation struct {
    ID            int64     `db:"id"`
    ConversationID string   `db:"conversation_id"`
    UserID        int64     `db:"user_id"`
    AgentID       int64     `db:"agent_id"`
    WorkspaceID   int64     `db:"workspace_id"`
    Title         string    `db:"title"`
    LastActiveTime time.Time `db:"last_active_time"`
    CreatedAt     time.Time `db:"created_at"`
    UpdatedAt     time.Time `db:"updated_at"`
}

type Message struct {
    ID               int64     `db:"id"`
    ConversationID   string    `db:"conversation_id"`
    Role             string    `db:"role"`
    Content          string    `db:"content"`
    ContentParts     map[string]any `db:"content_parts"`
    TokenUsage       int       `db:"token_usage"`
    PromptTokens     int       `db:"prompt_tokens"`
    CompletionTokens int       `db:"completion_tokens"`
    RuntimeModel     string    `db:"runtime_model"`
    RuntimeProvider  string    `db:"runtime_provider"`
    Status           string    `db:"status"`
    Metadata         map[string]any `db:"metadata"`
    CreatedAt        time.Time `db:"created_at"`
    UpdatedAt        time.Time `db:"updated_at"`
}
```

- [ ] **Step 2: Implement repository**

```go
package chat

import (
    "context"

    "github.com/zeromicro/go-zero/core/stores/sqlx"
)

type Repo interface {
    CreateConversation(ctx context.Context, c *Conversation) (int64, error)
    GetConversation(ctx context.Context, conversationID string) (*Conversation, error)
    ListConversations(ctx context.Context, userID int64) ([]Conversation, error)
    UpdateLastActive(ctx context.Context, conversationID string) error

    CreateMessage(ctx context.Context, m *Message) (int64, error)
    UpdateMessage(ctx context.Context, id int64, content, status string, tokenUsage int) error
    ListMessages(ctx context.Context, conversationID string) ([]Message, error)
}

type repo struct {
    conn sqlx.SqlConn
}

func NewRepo(conn sqlx.SqlConn) Repo {
    return &repo{conn: conn}
}

func (r *repo) CreateConversation(ctx context.Context, c *Conversation) (int64, error) {
    query := `INSERT INTO conversations (conversation_id, user_id, agent_id, workspace_id, title, last_active_time)
              VALUES ($1, $2, $3, $4, $5, NOW()) RETURNING id`
    var id int64
    err := r.conn.QueryRowCtx(ctx, &id, query, c.ConversationID, c.UserID, c.AgentID, c.WorkspaceID, c.Title)
    return id, err
}

func (r *repo) GetConversation(ctx context.Context, conversationID string) (*Conversation, error) {
    query := `SELECT id, conversation_id, user_id, agent_id, workspace_id, title, last_active_time, created_at, updated_at
              FROM conversations WHERE conversation_id = $1`
    var c Conversation
    err := r.conn.QueryRowCtx(ctx, &c, query, conversationID)
    if err != nil {
        return nil, err
    }
    return &c, nil
}

func (r *repo) ListConversations(ctx context.Context, userID int64) ([]Conversation, error) {
    query := `SELECT id, conversation_id, user_id, agent_id, workspace_id, title, last_active_time, created_at, updated_at
              FROM conversations WHERE user_id = $1 ORDER BY last_active_time DESC`
    var cs []Conversation
    err := r.conn.QueryRowsCtx(ctx, &cs, query, userID)
    return cs, err
}

func (r *repo) UpdateLastActive(ctx context.Context, conversationID string) error {
    _, err := r.conn.ExecCtx(ctx, "UPDATE conversations SET last_active_time = NOW() WHERE conversation_id = $1", conversationID)
    return err
}

func (r *repo) CreateMessage(ctx context.Context, m *Message) (int64, error) {
    query := `INSERT INTO messages (conversation_id, role, content, status, runtime_model, metadata)
              VALUES ($1, $2, $3, $4, $5, $6) RETURNING id`
    var id int64
    err := r.conn.QueryRowCtx(ctx, &id, query, m.ConversationID, m.Role, m.Content, m.Status, m.RuntimeModel, m.Metadata)
    return id, err
}

func (r *repo) UpdateMessage(ctx context.Context, id int64, content, status string, tokenUsage int) error {
    _, err := r.conn.ExecCtx(ctx,
        "UPDATE messages SET content=$1, status=$2, token_usage=$3, updated_at=NOW() WHERE id=$4",
        content, status, tokenUsage, id)
    return err
}

func (r *repo) ListMessages(ctx context.Context, conversationID string) ([]Message, error) {
    query := `SELECT id, conversation_id, role, content, content_parts, token_usage, prompt_tokens, completion_tokens,
              runtime_model, runtime_provider, status, metadata, created_at, updated_at
              FROM messages WHERE conversation_id = $1 ORDER BY created_at ASC`
    var ms []Message
    err := r.conn.QueryRowsCtx(ctx, &ms, query, conversationID)
    return ms, err
}
```

- [ ] **Step 3: Commit**

```bash
git add internal/chat/model.go internal/chat/repo.go
git commit -m "feat(chat): add chat models and repository"
```

---

## Task 5: Chat Service

**Files:**
- Create: `internal/chat/service.go`

- [ ] **Step 1: Implement service**

```go
package chat

import (
    "context"
    "fmt"
    "strings"
    "time"

    "github.com/DemoLiang/mclaw/internal/agent"
    "github.com/DemoLiang/mclaw/internal/config"
    "github.com/DemoLiang/mclaw/internal/kb"
    "github.com/DemoLiang/mclaw/internal/llm"
    "github.com/DemoLiang/mclaw/internal/user"
    "github.com/DemoLiang/mclaw/pkg/errors"
)

type Service interface {
    CreateConversation(ctx context.Context, userID, agentID int64) (*Conversation, error)
    ListConversations(ctx context.Context, userID int64) ([]Conversation, error)
    ListMessages(ctx context.Context, userID int64, conversationID string) ([]Message, error)
    Chat(ctx context.Context, userID int64, conversationID, userMessage string, onToken func(string)) error
}

type service struct {
    repo      Repo
    agentSvc  agent.Service
    kbSvc     kb.Service
    llmClient *llm.Client
    userSvc   user.Service
}

func NewService(repo Repo, agentSvc agent.Service, kbSvc kb.Service, llmClient *llm.Client, userSvc user.Service) Service {
    return &service{
        repo:      repo,
        agentSvc:  agentSvc,
        kbSvc:     kbSvc,
        llmClient: llmClient,
        userSvc:   userSvc,
    }
}

func (s *service) CreateConversation(ctx context.Context, userID, agentID int64) (*Conversation, error) {
    a, err := s.agentSvc.Get(ctx, userID, agentID)
    if err != nil {
        return nil, err
    }
    conv := &Conversation{
        ConversationID: generateUUID(),
        UserID:         userID,
        AgentID:        agentID,
        WorkspaceID:    a.WorkspaceID,
        Title:          "New Chat",
    }
    id, err := s.repo.CreateConversation(ctx, conv)
    if err != nil {
        return nil, err
    }
    conv.ID = id
    return conv, nil
}

func (s *service) ListConversations(ctx context.Context, userID int64) ([]Conversation, error) {
    return s.repo.ListConversations(ctx, userID)
}

func (s *service) ListMessages(ctx context.Context, userID int64, conversationID string) ([]Message, error) {
    conv, err := s.repo.GetConversation(ctx, conversationID)
    if err != nil || conv.UserID != userID {
        return nil, errors.New("err.chat.not_found", "conversation not found")
    }
    return s.repo.ListMessages(ctx, conversationID)
}

func (s *service) Chat(ctx context.Context, userID int64, conversationID, userMessage string, onToken func(string)) error {
    conv, err := s.repo.GetConversation(ctx, conversationID)
    if err != nil || conv.UserID != userID {
        return errors.New("err.chat.not_found", "conversation not found")
    }
    a, err := s.agentSvc.Get(ctx, userID, conv.AgentID)
    if err != nil {
        return err
    }

    // save user message
    _, _ = s.repo.CreateMessage(ctx, &Message{
        ConversationID: conversationID,
        Role:           "user",
        Content:        userMessage,
        Status:         "completed",
    })

    // retrieve context
    var chunks []kb.Chunk
    if a.PrimaryKBID != nil {
        chunks, _ = s.kbSvc.Search(ctx, userID, *a.PrimaryKBID, userMessage, 5)
    }

    // build messages
    systemPrompt := BuildSystemPrompt(a.SystemPrompt, chunks)
    messages := []llm.Message{{Role: "system", Content: systemPrompt}}
    history, _ := s.repo.ListMessages(ctx, conversationID)
    for _, m := range history {
        if m.Role == "user" || m.Role == "assistant" {
            messages = append(messages, llm.Message{Role: m.Role, Content: m.Content})
        }
    }

    // create assistant message placeholder
    msgID, _ := s.repo.CreateMessage(ctx, &Message{
        ConversationID: conversationID,
        Role:           "assistant",
        Content:        "",
        Status:         "generating",
        RuntimeModel:   a.ModelName,
    })

    // stream
    stream, err := s.llmClient.ChatStream(ctx, messages)
    if err != nil {
        _ = s.repo.UpdateMessage(ctx, msgID, "", "failed", 0)
        return errors.New("err.chat.llm_failed", err.Error())
    }

    var full strings.Builder
    for token := range stream {
        full.WriteString(token)
        if onToken != nil {
            onToken(token)
        }
    }

    content := full.String()
    _ = s.repo.UpdateMessage(ctx, msgID, content, "completed", len(content))
    _ = s.repo.UpdateLastActive(ctx, conversationID)

    // update title on first user message
    if len(history) <= 1 {
        title := userMessage
        if len(title) > 20 {
            title = title[:20]
        }
        _, _ = s.repo.conn.ExecCtx(ctx, "UPDATE conversations SET title = $1 WHERE conversation_id = $2", title, conversationID)
    }

    return nil
}
```

Note: add helper `generateUUID()` using `github.com/google/uuid` or standard. For MVP:

```go
import "github.com/google/uuid"

func generateUUID() string {
    return uuid.New().String()
}
```

- [ ] **Step 2: Commit**

```bash
go get github.com/google/uuid
git add internal/chat/service.go
git commit -m "feat(chat): add chat service with rag and streaming"
```

---

## Task 6: Chat HTTP Handler with SSE

**Files:**
- Create: `internal/chat/handler.go`
- Modify: `internal/handler/routes.go`

- [ ] **Step 1: Implement handler**

```go
package chat

import (
    "fmt"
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

type CreateConversationReq struct {
    AgentID int64 `json:"agentId"`
}

type ChatReq struct {
    ConversationID string `json:"conversationId"`
    Message        string `json:"message"`
}

func (h *Handler) CreateConversation(w http.ResponseWriter, r *http.Request) {
    var req CreateConversationReq
    if err := httpx.Parse(r, &req); err != nil {
        httpx.Error(w, err)
        return
    }
    userID := r.Context().Value(config.UserIDKey).(int64)
    conv, err := h.svc.CreateConversation(r.Context(), userID, req.AgentID)
    if err != nil {
        httpx.Error(w, err)
        return
    }
    httpx.OkJson(w, conv)
}

func (h *Handler) ListConversations(w http.ResponseWriter, r *http.Request) {
    userID := r.Context().Value(config.UserIDKey).(int64)
    convs, err := h.svc.ListConversations(r.Context(), userID)
    if err != nil {
        httpx.Error(w, err)
        return
    }
    httpx.OkJson(w, convs)
}

func (h *Handler) ListMessages(w http.ResponseWriter, r *http.Request) {
    userID := r.Context().Value(config.UserIDKey).(int64)
    convID := r.PathValue("id")
    msgs, err := h.svc.ListMessages(r.Context(), userID, convID)
    if err != nil {
        httpx.Error(w, err)
        return
    }
    httpx.OkJson(w, msgs)
}

func (h *Handler) Chat(w http.ResponseWriter, r *http.Request) {
    var req ChatReq
    if err := httpx.Parse(r, &req); err != nil {
        httpx.Error(w, err)
        return
    }
    userID := r.Context().Value(config.UserIDKey).(int64)

    w.Header().Set("Content-Type", "text/event-stream")
    w.Header().Set("Cache-Control", "no-cache")
    w.Header().Set("Connection", "keep-alive")
    flusher, ok := w.(http.Flusher)
    if !ok {
        httpx.Error(w, fmt.Errorf("streaming not supported"))
        return
    }

    err := h.svc.Chat(r.Context(), userID, req.ConversationID, req.Message, func(token string) {
        fmt.Fprintf(w, "data: %s\n\n", token)
        flusher.Flush()
    })
    if err != nil {
        fmt.Fprintf(w, "event: error\ndata: %s\n\n", err.Error())
        flusher.Flush()
        return
    }
    fmt.Fprintf(w, "data: [DONE]\n\n")
    flusher.Flush()
}
```

- [ ] **Step 2: Register routes**

Modify `internal/handler/routes.go`:
```go
llmClient := llm.NewClient(ctx.Config.LLM)
chatRepo := chat.NewRepo(conn)
chatSvc := chat.NewService(chatRepo, agentSvc, kbSvc, llmClient, userSvc)
chatHandler := chat.NewHandler(chatSvc)

server.AddRoutes(
    []rest.Route{
        {Method: http.MethodPost, Path: "/conversations", Handler: chatHandler.CreateConversation},
        {Method: http.MethodGet, Path: "/conversations", Handler: chatHandler.ListConversations},
        {Method: http.MethodGet, Path: "/conversations/:id/messages", Handler: chatHandler.ListMessages},
        {Method: http.MethodPost, Path: "/chat/completions", Handler: chatHandler.Chat},
    },
    rest.WithMiddlewares([]rest.Middleware{middleware.JWTAuth(ctx.Config.Auth.JWTSecret)}, nil...),
)
```

- [ ] **Step 3: Commit**

```bash
git add internal/chat/handler.go internal/handler/routes.go
git commit -m "feat(chat): add sse chat handler and routes"
```

---

## Task 7: Spec Coverage & Self-Review

- [ ] **Spec coverage:**
  - 对话 / 会话 → Tasks 4, 5, 6
  - 流式返回 → Task 6 SSE
  - RAG → Tasks 3, 5
  - LLM 客户端 → Task 2

- [ ] **Placeholder scan:**
  - No TODO/TBD

- [ ] **Type consistency:**
  - `llm.Message` used in both client and chat service
  - `kb.Chunk` used in RAG and KB search

- [ ] **Final commit**

```bash
git commit --allow-empty -m "feat(chat-llm): complete chat and llm plan"
```

---

## Execution Handoff

Plan complete and saved to `docs/superpowers/plans/2026-06-24-mclaw-chat-llm-plan.md`.

**Execution options:**

1. **Subagent-Driven (recommended)** - Dispatch a fresh subagent per task, review between tasks, fast iteration
2. **Inline Execution** - Execute tasks in this session using executing-plans, batch execution with checkpoints

**Which approach?**
