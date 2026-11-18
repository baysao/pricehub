-- 0008: user consent to the current ToS/privacy versions (plan 05-01 T3).
-- accepted_tos_version holds the server-side version constant that was shown
-- and accepted; accepted_tos_at is the latest acceptance click (refreshed on
-- re-acceptance). Rows default to empty: users who logged in before the
-- consent flow exist are treated as not consented until they click through.
ALTER TABLE users ADD COLUMN accepted_tos_version TEXT NOT NULL DEFAULT '';
ALTER TABLE users ADD COLUMN accepted_tos_at TIMESTAMPTZ;
