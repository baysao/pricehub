# pricehub architecture (post-Phase-6)

Redrawn 2026-11-18 (06-03, R1 closure). Supersedes the corrupted design-review
diagram. Placement decisions it encodes (from 06-01/06-03):

- **Alert bot = sidecar** (`go-core/cmd/alertbot`, own container in
  `ops/compose/docker-compose.prod.yml`), not in-core.
- **Reconcile sweep = in-process goroutine** in `go-core/cmd/core` (ticker,
  5-15 min, `billing.SweepExpired`) — not a separate binary, not in the SePay
  box, not a compose service.
- **Status page data path**: `GET /v1/status` reads the in-RAM quote cache +
  route state inside core; no dashboard-to-cache arrow.
- **Usage counters are core-internal**: request path → counter → Postgres. The
  dashboard never writes usage.

```mermaid
flowchart LR
  subgraph VPS["VPS (pricehub.giaodich.online, caddy TLS)"]
    subgraph MT5["MT5 terminals"]
      T1["feed instances (GTC, EXN, VNT, RBF)"]
    end
    COL["collector<br/>(Python mt5api)<br/>collector/"]
    subgraph CORE["core-api (Go, go-core/cmd/core)"]
      ING["/v1/ingest<br/>(internal/ingest)"]
      QC["RAM quote cache<br/>(internal/quotes)"]
      MD["/v1/quotes /v1/stream<br/>(marketdata, sse)"]
      WH["/v1/webhooks/sepay<br/>(billing/sepay)"]
      BM["billing machine<br/>(billing/machine)"]
      SWP["SweepExpired goroutine<br/>(ticker 5-15m)"]
      ST["/v1/status<br/>(RAM cache + route state)"]
      AUTH["auth / sessions / CSRF<br/>(internal/auth)"]
      ADMIN["/v1/admin/*<br/>(billing/admin, authz)"]
      APIK["API-key middleware<br/>(internal/apikeys)"]
      ENT["entitlement resolver<br/>(internal/entitlement)"]
      UC["usage counter<br/>(internal/usage)"]
    end
    ALERT["alert-bot sidecar<br/>(go-core/cmd/alertbot)"]
    PG[("Postgres<br/>control-plane tables only<br/>(no market-data payloads)")]
  end
  SEPAY["SePay (VietQR)"]
  TG["Telegram"]
  users["operators"]
  browsers["browsers (dashboard, Next.js)"]

  T1 --> COL
  COL -- "POST batches (bid/ask decimal strings)" --> ING
  ING --> QC
  QC --> MD
  QC --> ST
  MD --> APIK --> ENT --> UC --> PG
  SEPAY -- "webhook (signed)" --> WH
  WH --> BM --> PG
  SWP -- "expired intents → reconcile queue" --> BM
  ADMIN --> BM
  users -- "admin plane (operator staff, CSRF)" --> ADMIN
  browsers -- "session plane (OIDC JWT)" --> AUTH
  AUTH --> ENT
  AUTH --> MD
  ALERT -- "SQL: alert rules + queue" --> PG
  ALERT -- "alerts" --> TG
  CORE --> PG
```

Data-handling invariant (CONTRACT.md §11): the only market-data payloads
(bid/ask) live in the RAM quote cache and in-flight HTTP bodies. Every durable
store (Postgres, collector logs) holds control-plane data only — asserted by
`go-core/internal/storage/policy_test.go` `TestStoragePolicy` plus the
collector grep evidence in `13-ACCEPTANCE.md`.
