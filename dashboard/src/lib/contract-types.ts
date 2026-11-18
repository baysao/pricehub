// Typed mirror of the frozen contract annex (CONTRACT.md v0.1.0, reviewed
// 2026-11-16). This file never invents shapes: every type below maps to a
// numbered contract section, noted in its comment. Amendments are
// operator-carried (DEBT-013(c)(d), DEBT-017). Prices are decimal strings,
// never floats (section 1).

// Section 3: the error code vocabulary. Clients branch on code, never on
// message text (section 2).
export type ErrorCode =
  | "unauthenticated"
  | "forbidden"
  | "entitlement_missing"
  | "entitlement_expired"
  | "rate_limited"
  | "invalid_parameter"
  | "symbol_not_found"
  | "feed_unavailable"
  | "not_found"
  | "conflict"
  | "validation_failed"
  | "internal"
  | "slow_consumer";

export interface ContractErrorDetails {
  field?: string;
  symbol?: string;
  feed_id?: string;
  [key: string]: unknown;
}

// Section 2: one error entry. `message` is display-only; branch on `code`.
export interface ContractError {
  code: ErrorCode;
  message: string;
  details?: ContractErrorDetails;
}

// Section 1 and 8: every response carries meta.request_id; list payloads carry
// meta.next_cursor (opaque, null on the last page; clients never parse it).
export interface EnvelopeMeta {
  generated_at: string;
  request_id: string;
  next_cursor?: string | null;
}

// Section 2: one envelope everywhere. `data` is the payload on success and
// null on full failure; `errors` is empty on full success and non-empty on any
// failure (4xx/5xx) and on partial success (section 4).
export interface Envelope<T = unknown> {
  data: T | null;
  errors: ContractError[];
  meta: EnvelopeMeta;
}

// Section 5: headers on every Market Data response (and on 429s from any
// plane). Values are plan configuration, not annex constants.
export interface RateLimitHeaders {
  /** X-RateLimit-Limit: the plan's request cap per window. */
  limit: number | null;
  /** X-RateLimit-Remaining: requests left in the current window. */
  remaining: number | null;
  /** X-RateLimit-Reset: epoch seconds when the window resets. */
  resetEpochSeconds: number | null;
  /** Retry-After: seconds; present on 429 only. */
  retryAfterSeconds: number | null;
}

// Section 7: ONE status object everywhere (quote payloads, feed status
// endpoint, SSE source_status and source_changed events).
export interface QuoteStatus {
  collector: "connected" | "disconnected";
  quote: "available" | "stale" | "unavailable";
  route_generation: number;
  route_active_since: string | null;
  source_instance_id: string | null;
  session_calendar: "open" | "closed";
  stale_threshold_ms: number;
}

// Section 7 quote object: prices are decimal strings (never floats); `last`
// may be null when no trade printed.
export interface Quote {
  bid: string | null;
  ask: string | null;
  last: string | null;
  mid: string | null;
  spread: string | null;
}

// Section 7: the three timestamps every quote carries.
export interface QuoteTimestamps {
  source_time_utc: string;
  observed_at: string;
  received_at: string;
}

// Section 14 `GET /v1/quotes/latest`: one row per served symbol; partial
// success carries one errors[] entry per unserved symbol (section 4).
export interface QuoteRow {
  provider_id: string;
  feed_id: string;
  instrument_id: string;
  symbol: string;
  source_symbol: string;
  asset_class: string;
  instrument_type: string;
  quote: Quote;
  timestamps: QuoteTimestamps;
  age_ms: { observation: number; source_time: number };
  status: QuoteStatus;
  capture_mode: string;
  route: { source_instance_id: string; generation: number };
  quality_flags: string[];
}

// Section 14 `GET /v1/feeds/{feed_id}/status`.
export interface FeedStatusData {
  feed_id: string;
  status: QuoteStatus;
}

// Section 14 `GET /v1/usage` (usage shape; metering is a call counter, OQ7).
export interface UsageCounter {
  api_key_id: string;
  label: string;
  calls: number;
  rate_limit: { limit: number; window: string };
}

export interface UsageData {
  period_start: string;
  metering: string;
  counters: UsageCounter[];
}

// Section 14 `POST /v1/billing/checkout-sessions` and its status polling.
export interface CheckoutSessionData {
  checkout_id: string;
  payment_intent_id: string;
  status: string;
  amount_minor: number;
  currency: string;
  order_code: string;
  expires_at: string;
  qr: { provider: string; render_url: string } | null;
}

// Section 14 `POST /v1/stream-token`: single-use, TTL 300, max 5 sessions per
// workspace. The API key never appears in a stream URL (section 6).
export interface StreamTokenData {
  token: string;
  expires_in: number;
  single_use: boolean;
  max_sessions: number;
}

// Section 8: server-clamped page-size caps (never errored unless above the
// hard cap) and the symbols-list guard. These are client hints only: the
// server clamps and rejects, the client never assumes.
export const PAGE_SIZE_CAPS = {
  feeds: 100,
  instruments: 500,
  invoices: 50,
  usage: 200,
} as const;

export type PageKind = keyof typeof PAGE_SIZE_CAPS;

export const MAX_SYMBOLS = 20;

export function clampLimit(kind: PageKind, requested?: number): number {
  const cap = PAGE_SIZE_CAPS[kind];
  if (requested === undefined) return cap;
  return Math.max(1, Math.min(requested, cap));
}

// Envelope validation: throws EnvelopeFormatError when the body is not the
// section 2 shape. Transport errors are the client's job (api.ts); this only
// guards the payload shape.
export class EnvelopeFormatError extends Error {
  constructor(message: string) {
    super(message);
    this.name = "EnvelopeFormatError";
  }
}

function assertObject(value: unknown, what: string): asserts value is Record<string, unknown> {
  if (typeof value !== "object" || value === null || Array.isArray(value)) {
    throw new EnvelopeFormatError(`envelope ${what} is not an object`);
  }
}

function parseErrorEntry(raw: unknown, index: number): ContractError {
  assertObject(raw, `errors[${index}]`);
  if (typeof raw.code !== "string") {
    throw new EnvelopeFormatError(`errors[${index}].code is not a string`);
  }
  if (typeof raw.message !== "string") {
    throw new EnvelopeFormatError(`errors[${index}].message is not a string`);
  }
  return raw as unknown as ContractError;
}

export function parseEnvelope<T = unknown>(raw: unknown): Envelope<T> {
  assertObject(raw, "body");
  const { data, errors, meta } = raw;
  if (!Array.isArray(errors)) throw new EnvelopeFormatError("envelope errors is not an array");
  for (let i = 0; i < errors.length; i += 1) parseErrorEntry(errors[i], i);
  assertObject(meta, "meta");
  if (typeof meta.request_id !== "string" || typeof meta.generated_at !== "string") {
    throw new EnvelopeFormatError("envelope meta lacks request_id or generated_at");
  }
  if (data === undefined) throw new EnvelopeFormatError("envelope data is missing");
  return raw as unknown as Envelope<T>;
}

// Section 5: header reading. Header names are case-insensitive per the Fetch
// standard; values are counts and epoch seconds, parsed as numbers. A missing
// or non-numeric header reads as null, never as a guess.
export function readRateLimitHeaders(headers: Headers): RateLimitHeaders {
  return {
    limit: readHeaderInt(headers, "x-ratelimit-limit"),
    remaining: readHeaderInt(headers, "x-ratelimit-remaining"),
    resetEpochSeconds: readHeaderInt(headers, "x-ratelimit-reset"),
    retryAfterSeconds: readHeaderInt(headers, "retry-after"),
  };
}

function readHeaderInt(headers: Headers, name: string): number | null {
  const value = headers.get(name);
  if (value === null) return null;
  const parsed = Number(value);
  return Number.isFinite(parsed) ? parsed : null;
}
