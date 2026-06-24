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
