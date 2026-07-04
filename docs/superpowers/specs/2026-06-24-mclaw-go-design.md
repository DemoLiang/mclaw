# mclaw Go 版 MVP 设计文档

## 1. 背景与目标

参考 [MateClaw](https://github.com/mateaix/mateclaw) 的功能设计，用 Go 重新实现一个最小可用的企业 AI 助手平台。MVP 覆盖：

- 员工通过 OAuth2.0（首批企业微信）登录并同步用户信息
- 每个用户有独立空间，员工可拥有多个数字员工（Agent）
- 每个员工有私有知识库
- 多个公共知识库，支持公司级 / 部门级权限划分
- 基于 Agent + 知识库的流式对话

## 2. 范围边界

### 2.1 本期实现（MVP）

- 后端：单体 go-zero API 服务
- 前端：Vue3 + TypeScript 管理台
- 数据库：PostgreSQL + pgvector
- LLM：OpenAI 兼容接口
- 认证：可插拔 OAuth2.0，首批实现企业微信

### 2.2 本期不实现

- 多厂商 LLM 故障转移
- 工具调用 / MCP / ACP
- 工作流编排、触发器
- IM 渠道接入（钉钉、飞书、企业微信机器人等）
- 审批流、审计日志完整事件流
- 桌面端、嵌入 WebChat
- 多模态（图片、语音、视频）

## 3. 总体架构

```
┌─────────────────────────────────────┐
│           Vue3 Admin SPA            │
│   (login / agents / kb / chat)      │
└─────────────┬───────────────────────┘
              │ HTTP / SSE
┌─────────────▼───────────────────────┐
│      go-zero API 单体服务            │
│  auth │ user │ kb │ agent │ chat   │
└─────────────┬───────────────────────┘
              │ SQL + vector
┌─────────────▼───────────────────────┐
│    PostgreSQL + pgvector            │
│  + 本地文件存储（文档/头像）          │
└─────────────────────────────────────┘
```

## 4. 技术栈

| 层次 | 选型 | 说明 |
|---|---|---|
| 后端框架 | go-zero | API 定义、路由、配置、日志、限流、JWT 鉴权 |
| 数据库 | PostgreSQL 15+ | 业务数据 |
| 向量扩展 | pgvector | 存储文档 chunk 的 embedding |
| 数据访问 | sqlx | go-zero 推荐，参数化防注入 |
| 文件存储 | 本地磁盘 | MVP 用本地路径，配置白名单 |
| LLM 接入 | OpenAI 兼容 HTTP 客户端 | /chat/completions + /embeddings |
| 前端 | Vue3 + TypeScript + Element Plus | 管理台 SPA |
| 鉴权 | JWT + OAuth2.0 | Access Token + Refresh Token |

## 5. 关键约定

1. **Workspace 是租户隔离单元**：每个用户默认有一个个人空间；公司 / 部门维度通过 `workspace.type` 区分（`personal` / `company` / `department`）。
2. **Agent 属于 User**：Agent 挂在 workspace 下，但 `creator_user_id` 标识归属员工；员工可创建多个 Agent。
3. **KB 权限独立于 Workspace**：通过 `kb_acl` 表显式授权，避免把权限和 tenancy 混在一起。
4. **OAuth2 可插拔**：框架抽象 `OAuthProvider` 接口，首批实现 `wecom`，后续可扩展 `feishu`、`dingtalk`、通用 OIDC。

## 6. 数据模型

### 6.1 实体关系

```
User (1) ──────< (N) WorkspaceMember >────── (N) Workspace
 │                    │
 │                    └─ role: owner/admin/member/viewer
 │
 ├─< (N) Agent
 │      └─ primary_kb_id
 │
 ├─< (N) Conversation
 │      └─ agent_id
 │
 └─< (N) KnowledgeBase  (owner_type='user' 表示私有)
        └─ KB ACL >──── (N) 可见范围
```

### 6.2 表结构

#### users

| 字段 | 类型 | 说明 |
|---|---|---|
| id | bigint PK | |
| username | varchar | 登录名 |
| nickname | varchar | 显示名 |
| avatar | varchar | 头像 URL |
| email | varchar | |
| phone | varchar | |
| source | varchar | `wecom` / `oidc` |
| source_user_id | varchar | 上游系统用户 ID |
| enabled | bool | |
| role | varchar | `admin` / `user` |
| created_at / updated_at | timestamptz | |

#### workspaces

| 字段 | 类型 | 说明 |
|---|---|---|
| id | bigint PK | |
| name | varchar | |
| slug | varchar | URL 友好标识 |
| type | varchar | `personal` / `company` / `department` |
| owner_id | bigint | 负责人 |
| parent_id | bigint | 部门的上级公司 |
| source_dept_id | varchar | 上游部门 ID |
| created_at / updated_at | timestamptz | |

#### workspace_members

| 字段 | 类型 | 说明 |
|---|---|---|
| id | bigint PK | |
| workspace_id | bigint | |
| user_id | bigint | |
| role | varchar | `owner` / `admin` / `member` / `viewer` |

#### agents

| 字段 | 类型 | 说明 |
|---|---|---|
| id | bigint PK | |
| name | varchar | |
| description | text | |
| system_prompt | text | |
| model_name | varchar | 如 `deepseek-chat` |
| creator_user_id | bigint | 创建者 |
| workspace_id | bigint | 所属空间 |
| primary_kb_id | bigint | 默认知识库 |
| enabled | bool | |

#### knowledge_bases

| 字段 | 类型 | 说明 |
|---|---|---|
| id | bigint PK | |
| name | varchar | |
| description | text | |
| owner_type | varchar | `user` / `workspace` |
| owner_id | bigint | 用户 ID 或 workspace ID |
| workspace_id | bigint | 所属空间 |
| embedding_model | varchar | |
| status | varchar | `active` / `processing` / `error` |

#### kb_acls

| 字段 | 类型 | 说明 |
|---|---|---|
| id | bigint PK | |
| kb_id | bigint | |
| subject_type | varchar | `user` / `workspace` / `department` / `role` |
| subject_id | varchar | |
| permission | varchar | `read` / `write` / `admin` |

#### kb_documents

| 字段 | 类型 | 说明 |
|---|---|---|
| id | bigint PK | |
| kb_id | bigint | |
| filename | varchar | |
| file_path | varchar | 本地存储路径 |
| status | varchar | `pending` / `processed` / `error` |
| token_count | int | |

#### kb_chunks

| 字段 | 类型 | 说明 |
|---|---|---|
| id | bigint PK | |
| document_id | bigint | |
| kb_id | bigint | |
| content | text | |
| embedding | vector(N) | pgvector；维度根据 embedding_model 配置动态建表或统一用 1536/3072 等可配置维度 |
| metadata | jsonb | 如页码、标题 |

#### conversations

| 字段 | 类型 | 说明 |
|---|---|---|
| id | bigint PK | |
| conversation_id | uuid | 前端会话标识 |
| user_id | bigint | |
| agent_id | bigint | |
| workspace_id | bigint | |
| title | varchar | |
| last_active_time | timestamptz | |

#### messages

| 字段 | 类型 | 说明 |
|---|---|---|
| id | bigint PK | |
| conversation_id | uuid | |
| role | varchar | user / assistant / system / tool |
| content | text | |
| content_parts | jsonb | 结构化内容 |
| token_usage | int | |
| status | varchar | `generating` / `completed` / `stopped` / `failed` |
| metadata | jsonb | tool calls、引用来源等 |

### 6.3 关键索引

- `users(source, source_user_id)` 唯一
- `workspaces(type, source_dept_id)`
- `kb_chunks(kb_id)` + `embedding` 上的 ivfflat/hnsw 索引
- `messages(conversation_id, created_at)`

## 7. 模块设计

| 模块 | 职责 | 包路径 |
|---|---|---|
| auth | OAuth2.0 登录、JWT 签发、用户同步、Refresh Token | `internal/auth` |
| user | 用户、Workspace、成员关系 | `internal/user` |
| kb | 知识库 CRUD、文档上传、分块、embedding、ACL | `internal/kb` |
| agent | 数字员工 CRUD、模型配置、KB 绑定 | `internal/agent` |
| chat | 会话、消息、SSE 流式对话、RAG 检索 | `internal/chat` |
| llm | OpenAI 兼容客户端封装 | `internal/llm` |

## 8. 关键流程

### 8.1 OAuth2 登录 + 同步（企业微信）

1. 前端跳转 `/auth/login?provider=wecom`
2. 后端生成 state，重定向到 WeCom 授权页
3. 用户授权后回调 `/auth/callback?code=xxx&state=xxx`
4. 用 code 换 access_token，再拉取用户详情
5. 根据 `source_user_id` 查找或创建 `users` 记录
6. 调用 WeCom 部门接口，同步到 `workspaces`（`type=company/department`）
7. 创建 / 更新 `workspace_members`，用户加入公司和部门空间
8. 生成 JWT（access + refresh）返回前端

### 8.2 RAG 对话流程

1. 用户发送消息到 `POST /chat/completions`
2. 校验用户对该 Agent 的访问权限
3. 根据 Agent 的 `primary_kb_id` + 用户可见 KB 列表，检索 top-K chunks
4. 拼接 system prompt + 历史消息 + retrieved context
5. 流式调用 LLM，通过 SSE 返回
6. 保存 user message 和 assistant message（流结束后更新）

### 8.3 知识库权限判定

```go
func CanReadKB(user User, kb KB) bool {
    if kb.OwnerType == "user" && kb.OwnerID == user.ID {
        return true
    }
    if user.Role == "admin" {
        return true
    }
    // 检查 kb_acls：直接 user、所属 workspace、所属 department、role
    return acl.Check(user, kb, "read")
}
```

## 9. API 概览

### auth.api

- `GET /auth/login?provider=wecom`：发起 OAuth 登录
- `GET /auth/callback?code=&state=`：OAuth 回调
- `POST /auth/refresh`：刷新 JWT
- `GET /auth/me`：当前用户信息

### user.api

- `GET /users`：用户列表（admin）
- `GET /workspaces`：我的空间列表
- `POST /workspaces`：创建空间（admin）
- `POST /workspaces/:id/members`：添加成员

### kb.api

- `GET /kbs`：我可访问的知识库
- `POST /kbs`：创建知识库
- `GET /kbs/:id`：知识库详情
- `POST /kbs/:id/documents`：上传文档
- `GET /kbs/:id/documents`：文档列表
- `POST /kbs/:id/search`：向量检索
- `POST /kbs/:id/acls`：设置 ACL

### agent.api

- `GET /agents`：Agent 列表
- `POST /agents`：创建 Agent
- `GET /agents/:id`：Agent 详情
- `PUT /agents/:id`：更新 Agent
- `POST /agents/:id/bind-kbs`：绑定知识库

### chat.api

- `GET /conversations`：会话列表
- `POST /conversations`：创建会话
- `GET /conversations/:id/messages`：历史消息
- `POST /chat/completions`：流式对话（SSE）

## 10. 安全、错误与测试

### 10.1 安全

- JWT Secret 可配置，默认仅开发使用
- OAuth state 防 CSRF
- 文件上传限制扩展名、大小，存储路径必须在白名单内
- SQL 注入通过 sqlx 参数化查询防护
- 跨工作区访问在 service 层统一校验

### 10.2 错误处理

- 统一错误响应：`{ "code": "err.xxx", "message": "..." }`
- 错误码按模块前缀划分：`err.auth.*`、`err.kb.*`、`err.agent.*`、`err.chat.*`
- 前端根据 code 做国际化提示

### 10.3 测试

- 各模块 service 层写单元测试
- 权限判定、RAG prompt 组装、OAuth 用户同步等核心逻辑必须有测试
- 使用 go-zero 生成的 handler 测试做接口契约验证

## 11. 目录结构（计划生成）

```
mclaw/
├── etc/
│   └── mclaw-api.yaml          # go-zero 配置文件
├── internal/
│   ├── auth/
│   ├── user/
│   ├── kb/
│   ├── agent/
│   ├── chat/
│   └── llm/
├── pkg/
│   ├── jwt/
│   ├── password/
│   └── vector/
├── web/                         # Vue3 管理台
│   └── admin/
├── mclaw.api                    # go-zero 主 API 定义
├── mclaw.go
└── go.mod
```

## 12. 后续可扩展点

- 接入飞书、钉钉、通用 OIDC
- 多 LLM 厂商路由与故障转移
- Agent 工具调用（MCP / function calling）
- 审批流与审计日志
- IM 渠道接入
- 嵌入 WebChat 组件
