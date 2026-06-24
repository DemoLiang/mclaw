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
