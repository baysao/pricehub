-- 0004: billing storage — plans/versions, subscriptions, payment intents/events,
-- unmatched transactions, entitlements, invoice skeleton, audit events.
-- Money: integer minor units + currency locked at intent creation. Control-plane
-- data only (CONTRACT.md section 11: no market-data payloads).

CREATE TABLE plans (
    id                 UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    code               TEXT NOT NULL UNIQUE,
    current_version_id UUID,
    created_at         TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE plan_versions (
    id                         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    plan_id                    UUID NOT NULL REFERENCES plans(id),
    version                    INT NOT NULL,
    amount_minor               BIGINT NOT NULL,
    currency                   TEXT NOT NULL,
    cycle                      TEXT NOT NULL DEFAULT 'monthly',
    trial_days                 INT NOT NULL DEFAULT 0,
    feeds_scope                TEXT NOT NULL DEFAULT 'all',
    rate_limit_requests        INT NOT NULL,
    rate_limit_window_seconds  INT NOT NULL,
    created_at                 TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (plan_id, version)
);

ALTER TABLE plans ADD CONSTRAINT fk_plan_current_version
    FOREIGN KEY (current_version_id) REFERENCES plan_versions(id);

CREATE TABLE subscriptions (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    workspace_id        UUID NOT NULL UNIQUE REFERENCES workspaces(id) ON DELETE CASCADE,
    plan_id             UUID NOT NULL REFERENCES plans(id),
    plan_version_id     UUID NOT NULL REFERENCES plan_versions(id),
    status              TEXT NOT NULL CHECK (status IN
        ('trialing', 'active', 'past_due', 'suspended', 'cancelled', 'expired')),
    current_period_end  TIMESTAMPTZ,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE payment_intents (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    workspace_id     UUID NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    plan_version_id  UUID NOT NULL REFERENCES plan_versions(id),
    amount_minor     BIGINT NOT NULL,
    currency         TEXT NOT NULL,
    order_code       TEXT NOT NULL UNIQUE,
    status           TEXT NOT NULL CHECK (status IN
        ('created', 'pending', 'paid', 'expired', 'failed', 'cancelled',
         'needs_reconciliation', 'refund_pending', 'refunded')),
    provider         TEXT NOT NULL DEFAULT 'sepay',
    expires_at       TIMESTAMPTZ NOT NULL,
    idempotency_key  TEXT,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_payment_intents_workspace ON payment_intents(workspace_id);
CREATE INDEX idx_payment_intents_status ON payment_intents(status) WHERE status IN ('pending', 'needs_reconciliation');

CREATE TABLE payment_events (
    id                      UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    payment_intent_id       UUID REFERENCES payment_intents(id),
    provider_transaction_id TEXT UNIQUE,
    raw_payload             JSONB NOT NULL,
    signature_ok            BOOLEAN NOT NULL,
    processed_at            TIMESTAMPTZ,
    result                  TEXT NOT NULL,
    created_at              TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE unmatched_transactions (
    id                      UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    provider_transaction_id TEXT NOT NULL UNIQUE,
    raw_payload             JSONB NOT NULL,
    received_at             TIMESTAMPTZ NOT NULL DEFAULT now(),
    disposition             TEXT
);

-- D-004: the all-feeds grant is a workspace-level row checked at request time;
-- feed_id '*' is the sentinel (real feed ids materialize only if a ruling ever
-- switches to per-feed grants).
CREATE TABLE entitlements (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    workspace_id UUID NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    feed_id      TEXT NOT NULL DEFAULT '*',
    capability   TEXT NOT NULL DEFAULT 'quotes',
    region       TEXT NOT NULL DEFAULT 'VN',
    granted_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    revoked_at   TIMESTAMPTZ,
    UNIQUE (workspace_id, feed_id, capability, region)
);

CREATE SEQUENCE IF NOT EXISTS inv_seq;

CREATE TABLE invoices (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    workspace_id      UUID NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    number            TEXT NOT NULL UNIQUE DEFAULT ('INV-' || nextval('inv_seq')),
    issue_date        DATE NOT NULL DEFAULT CURRENT_DATE,
    buyer_name        TEXT,
    buyer_tax_code    TEXT,
    payment_intent_id UUID REFERENCES payment_intents(id),
    created_at        TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE audit_events (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    actor_user_id UUID REFERENCES users(id),
    action        TEXT NOT NULL,
    target        TEXT NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Seed: the D-004 flat plan. Data migration, idempotent. Two statements: the
-- UPDATE must run AFTER the INSERT commits its rows in-statement (a single
-- WITH chain cannot see sibling-CTE inserts in the UPDATE's snapshot).
INSERT INTO plans (code) VALUES ('flat-monthly') ON CONFLICT (code) DO NOTHING;

INSERT INTO plan_versions (plan_id, version, amount_minor, currency, cycle,
                           trial_days, feeds_scope, rate_limit_requests,
                           rate_limit_window_seconds)
SELECT p.id, 1, 750000, 'VND', 'monthly', 7, 'all', 6000, 3600
FROM plans p
WHERE p.code = 'flat-monthly'
  AND NOT EXISTS (SELECT 1 FROM plan_versions pv WHERE pv.plan_id = p.id AND pv.version = 1);

UPDATE plans SET current_version_id = pv.id
FROM plan_versions pv
WHERE plans.id = pv.plan_id
  AND plans.code = 'flat-monthly'
  AND pv.version = 1
  AND plans.current_version_id IS NULL;
