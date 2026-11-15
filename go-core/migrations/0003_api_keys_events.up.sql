-- 0003: API keys (hashed, shown once) + the activation-funnel event table (G3).
-- No market-data payloads: keys and event kinds are control-plane data only
-- (CONTRACT.md section 11).
CREATE TABLE api_keys (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id   UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    workspace_id UUID NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    keyid        TEXT NOT NULL UNIQUE,
    secret_hash  TEXT NOT NULL,
    prefix       TEXT NOT NULL,
    label        TEXT NOT NULL DEFAULT '',
    scope        TEXT NOT NULL DEFAULT 'quotes:read',
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    last_used_at TIMESTAMPTZ,
    revoked_at   TIMESTAMPTZ
);

CREATE INDEX idx_api_keys_workspace ON api_keys(workspace_id);

CREATE TABLE events (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    workspace_id UUID NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    api_key_id   UUID REFERENCES api_keys(id) ON DELETE SET NULL,
    kind         TEXT NOT NULL CHECK (kind IN ('signup', 'first_api_call')),
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (workspace_id, kind)
);
