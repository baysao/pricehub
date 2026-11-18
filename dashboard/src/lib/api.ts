// Typed contract client (plan 05-01 task 4, AC-4). Transport rules come from
// CONTRACT.md: one error envelope (section 2), partial success for
// multi-symbol requests (section 4), rate-limit headers on every response and
// Retry-After on 429 (section 5), cursor pagination with opaque cursors and
// server-clamped page-size caps (section 8).
//
// Guide patterns (modern-web-guidance, `js` guide): time-bounded requests use
// AbortSignal.timeout(), combined with the caller's signal through
// AbortSignal.any(); TimeoutError and AbortError are distinguished; the HTTP
// status is checked explicitly. The literal "fetch error handling" guide id
// does not exist in the kit; the `js` guide's fetch section is the
// implemented source.

import {
  type ContractError,
  type Envelope,
  type EnvelopeMeta,
  type ErrorCode,
  type RateLimitHeaders,
  EnvelopeFormatError,
  parseEnvelope,
  readRateLimitHeaders,
} from "./contract-types";

// Deadline for every call. Per-request override via CallOptions.deadlineMs.
const DEFAULT_DEADLINE_MS = 10_000;

// Client-side failures: the request never produced a contract response.
// `kind` distinguishes timeout from caller abort, network failure and a body
// that is not the section 2 envelope.
export class ClientError extends Error {
  readonly kind: "timeout" | "aborted" | "network" | "malformed_response";

  constructor(kind: ClientError["kind"], message: string) {
    super(message);
    this.name = "ClientError";
    this.kind = kind;
  }
}

export interface ApiErrorInit {
  code: ErrorCode;
  status: number;
  errors: ContractError[];
  requestId: string | null;
  rateLimit: RateLimitHeaders | null;
}

// A contract-shaped failure response (4xx/5xx). Branch on `code`, never on
// message text (section 2). `requestId` is the correlation id for reports
// (section 3: internal errors include it in reports).
export class ApiError extends Error {
  readonly code: ErrorCode;
  readonly status: number;
  readonly errors: ContractError[];
  readonly requestId: string | null;
  readonly rateLimit: RateLimitHeaders | null;

  constructor(message: string, init: ApiErrorInit) {
    super(message);
    this.name = "ApiError";
    this.code = init.code;
    this.status = init.status;
    this.errors = init.errors;
    this.requestId = init.requestId;
    this.rateLimit = init.rateLimit;
  }
}

// Section 5: the 429 shape. Carries the rate-limit headers and Retry-After so
// callers can back off without re-reading headers themselves.
export class RateLimitError extends ApiError {
  readonly retryAfterSeconds: number | null;

  constructor(message: string, init: ApiErrorInit) {
    super(message, init);
    this.name = "RateLimitError";
    this.retryAfterSeconds = init.rateLimit?.retryAfterSeconds ?? null;
  }
}

export interface CallOptions {
  /** Base URL to resolve `path` against (required outside the browser). */
  baseUrl?: string;
  method?: string;
  body?: unknown;
  /** Caller cancellation; combined with the deadline via AbortSignal.any(). */
  signal?: AbortSignal;
  deadlineMs?: number;
  /** Test seam: inject a fetch implementation. */
  fetchImpl?: typeof fetch;
}

export interface CallResult<T> {
  /** The section 2 payload; null only on full failure (that throws instead). */
  data: T;
  /** Empty on full success; non-empty here means partial success (section 4). */
  errors: ContractError[];
  /** True when HTTP 200 carries unserved symbols in errors[]. */
  partial: boolean;
  meta: EnvelopeMeta;
  status: number;
  /** Section 5 headers, read on every Market Data response; null fields when absent. */
  rateLimit: RateLimitHeaders | null;
}

// Calls a Market Data endpoint and returns the typed envelope result. Throws
// ApiError / RateLimitError for contract-shaped failures, ClientError for
// transport failures and malformed bodies. Partial success (HTTP 200 with a
// non-empty errors[]) does NOT throw: callers branch on `partial` and `errors`.
export async function call<T>(path: string, options: CallOptions = {}): Promise<CallResult<T>> {
  const impl = options.fetchImpl ?? fetch;
  const deadlineMs = options.deadlineMs ?? DEFAULT_DEADLINE_MS;
  const signal = options.signal
    ? AbortSignal.any([options.signal, AbortSignal.timeout(deadlineMs)])
    : AbortSignal.timeout(deadlineMs);
  const url = options.baseUrl ? new URL(path, options.baseUrl).toString() : path;

  const response = await impl(url, {
    method: options.method ?? "GET",
    headers: options.body === undefined ? undefined : { "content-type": "application/json" },
    body: options.body === undefined ? undefined : JSON.stringify(options.body),
    signal,
  }).catch((error: unknown) => {
    throw toClientError(error);
  });

  const rateLimit = readRateLimitHeaders(response.headers);

  let envelope: Envelope<T>;
  try {
    envelope = parseEnvelope<T>(await response.json());
  } catch (error) {
    if (error instanceof EnvelopeFormatError) {
      throw new ClientError("malformed_response", error.message);
    }
    throw new ClientError("malformed_response", "response body is not JSON");
  }

  if (response.status >= 400) {
    const first = envelope.errors[0];
    const init: ApiErrorInit = {
      code: first?.code ?? "internal",
      status: response.status,
      errors: envelope.errors,
      requestId: envelope.meta.request_id,
      rateLimit,
    };
    if (init.code === "rate_limited" || response.status === 429) {
      throw new RateLimitError(`rate_limited (${response.status})`, init);
    }
    throw new ApiError(`${init.code} (${response.status})`, init);
  }

  return {
    data: envelope.data as T,
    errors: envelope.errors,
    partial: envelope.errors.length > 0,
    meta: envelope.meta,
    status: response.status,
    rateLimit,
  };
}

// Maps a fetch rejection onto ClientError. AbortSignal.timeout() aborts with
// name TimeoutError (not AbortError); a caller abort arrives as AbortError.
function toClientError(error: unknown): ClientError {
  if (error instanceof ClientError) return error;
  const name = (error as { name?: string } | null)?.name;
  if (name === "TimeoutError") {
    return new ClientError("timeout", "request timed out before a response arrived");
  }
  if (name === "AbortError") return new ClientError("aborted", "request aborted by the caller");
  return new ClientError("network", "request failed before a response arrived");
}
