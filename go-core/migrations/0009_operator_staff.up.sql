-- 0009: operator staff (OQ18). Staff are identified outside workspace
-- memberships, so a workspace Owner is NOT automatically an operator.
-- Seeded via env (OPERATOR_STAFF_EMAILS) or admin bootstrap; the operator
-- email list is an operator input (DEBT row owner=owner).
CREATE TABLE IF NOT EXISTS operator_staff (
    user_id    TEXT PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
