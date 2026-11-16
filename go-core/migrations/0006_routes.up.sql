-- 0006: route processing (CONTRACT.md section 7 status schema): which collector
-- instance serves each feed and its monotonic route generation, plus the append-only
-- rotation event log. Control-plane metadata only: NO quote columns, no prices
-- (storage invariant, internal/storage/policy_test.go).
CREATE TABLE route_states (
    feed_id            TEXT PRIMARY KEY,
    source_instance_id TEXT NOT NULL,
    generation         INT NOT NULL DEFAULT 1,
    active_since       TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE route_change_events (
    id              BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    feed_id         TEXT NOT NULL,
    from_instance   TEXT NOT NULL,
    to_instance     TEXT NOT NULL,
    from_generation INT NOT NULL,
    to_generation   INT NOT NULL,
    reason_code     TEXT NOT NULL CHECK (reason_code IN ('primary_up', 'failover', 'operator_reset')),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_route_change_events_feed ON route_change_events(feed_id);
