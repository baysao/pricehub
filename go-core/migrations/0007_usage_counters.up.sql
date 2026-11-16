-- 0007: usage_counters, durable per-key call counts, one row per
-- (api_key_id, period_start). Control-plane data (CONTRACT.md section 11:
-- "usage counters are control-plane data (compliant)"): no market-data columns.
-- period_start is aligned to the key's plan rate-limit window (ratelimit.
-- PeriodStart), so one row is both the metering record and the durable half of
-- the rate-limit bucket: the limiter admits a call and increments through
-- internal/usage (its only writer), which keeps the count correct across
-- restarts and across core instances.
CREATE TABLE usage_counters (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    api_key_id    UUID NOT NULL REFERENCES api_keys (id) ON DELETE CASCADE,
    period_start  TIMESTAMPTZ NOT NULL,
    calls         BIGINT NOT NULL DEFAULT 0,
    UNIQUE (api_key_id, period_start)
);
