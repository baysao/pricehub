import { describe, expect, it } from "vitest";
import {
  RateLimitError,
  ApiError,
  ClientError,
  call,
  type CallOptions,
} from "../../src/lib/api";
import { PAGE_SIZE_CAPS, clampLimit, MAX_SYMBOLS } from "../../src/lib/contract-types";

function envelopeJson(data: unknown, errors: unknown[] = []) {
  return {
    data,
    errors,
    meta: { generated_at: "2026-11-17T09:45:00.000Z", request_id: "req_9f2c41e7", next_cursor: null },
  };
}

function jsonResponse(status: number, body: unknown, headers: Record<string, string> = {}) {
  return new Response(JSON.stringify(body), { status, headers });
}

// Test seam: a call() whose transport is a canned Response.
function cannedFetch(status: number, body: unknown, headers: Record<string, string> = {}) {
  const impl: typeof fetch = async () => jsonResponse(status, body, headers);
  return impl;
}

describe("envelope parsing (CONTRACT.md section 2)", () => {
  it("returns data, empty errors and meta on full success", async () => {
    const result = await call<{ period_start: string }>("/v1/usage", {
      baseUrl: "https://api.example.com",
      fetchImpl: cannedFetch(200, envelopeJson({ period_start: "2026-10-31T17:00:00.000Z" })),
    });
    expect(result.status).toBe(200);
    expect(result.errors).toEqual([]);
    expect(result.partial).toBe(false);
    expect(result.data).toEqual({ period_start: "2026-10-31T17:00:00.000Z" });
    expect(result.meta.request_id).toBe("req_9f2c41e7");
  });

  it("parses code, message and details on an error envelope (404)", async () => {
    const impl = cannedFetch(404, envelopeJson(null, [
      { code: "not_found", message: "Resource does not exist.", details: {} },
    ]));
    const error = await call("/v1/feeds/feed_x/status", {
      baseUrl: "https://api.example.com",
      fetchImpl: impl,
    }).catch((e: unknown) => e);
    expect(error).toBeInstanceOf(ApiError);
    const apiError = error as ApiError;
    expect(apiError.code).toBe("not_found");
    expect(apiError.status).toBe(404);
    expect(apiError.errors).toHaveLength(1);
    expect(apiError.errors[0].message).toBe("Resource does not exist.");
    expect(apiError.requestId).toBe("req_9f2c41e7");
  });

  it("marks partial success when HTTP 200 carries unserved symbols (section 4)", async () => {
    const row = { symbol: "XAUUSD", quote: { bid: "3021.08" } };
    const result = await call<typeof row>("/v1/quotes/latest", {
      baseUrl: "https://api.example.com",
      fetchImpl: cannedFetch(200, envelopeJson([row], [
        {
          code: "symbol_not_found",
          message: "Symbol unknown for this feed.",
          details: { symbol: "VNMUSD" },
        },
      ])),
    });
    expect(result.partial).toBe(true);
    expect(result.status).toBe(200);
    expect(result.data).toHaveLength(1);
    expect(result.errors[0].code).toBe("symbol_not_found");
    expect(result.errors[0].details?.symbol).toBe("VNMUSD");
  });

  it("full failure on 200 with no servable symbol still does not throw (section 4)", async () => {
    const result = await call<never[]>("/v1/quotes/latest", {
      baseUrl: "https://api.example.com",
      fetchImpl: cannedFetch(200, envelopeJson([], [
        { code: "symbol_not_found", message: "Symbol unknown for this feed.", details: { symbol: "XAUUSD" } },
      ])),
    });
    expect(result.partial).toBe(true);
    expect(result.data).toEqual([]);
  });

  it("rejects a body that is not the envelope shape", async () => {
    const impl: typeof fetch = async () => jsonResponse(200, { ok: true });
    const error = await call("/v1/usage", { baseUrl: "https://api.example.com", fetchImpl: impl })
      .catch((e: unknown) => e);
    expect(error).toBeInstanceOf(ClientError);
    expect((error as ClientError).kind).toBe("malformed_response");
  });
});

describe("429 headers (CONTRACT.md section 5)", () => {
  it("throws RateLimitError carrying Retry-After and X-RateLimit-*", async () => {
    const impl = cannedFetch(429, envelopeJson(null, [
      { code: "rate_limited", message: "Per-plan rate limit exceeded.", details: {} },
    ]), {
      "x-ratelimit-limit": "6000",
      "x-ratelimit-remaining": "0",
      "x-ratelimit-reset": "1765831200",
      "retry-after": "7",
    });
    const error = await call("/v1/quotes/latest", {
      baseUrl: "https://api.example.com",
      fetchImpl: impl,
    }).catch((e: unknown) => e);
    expect(error).toBeInstanceOf(RateLimitError);
    const rateError = error as RateLimitError;
    expect(rateError.code).toBe("rate_limited");
    expect(rateError.retryAfterSeconds).toBe(7);
    expect(rateError.rateLimit?.limit).toBe(6000);
    expect(rateError.rateLimit?.remaining).toBe(0);
    expect(rateError.rateLimit?.resetEpochSeconds).toBe(1765831200);
  });

  it("reads rate-limit headers on successful responses too (every Market Data response)", async () => {
    const result = await call("/v1/usage", {
      baseUrl: "https://api.example.com",
      fetchImpl: cannedFetch(200, envelopeJson({ counters: [] }), {
        "x-ratelimit-limit": "6000",
        "x-ratelimit-remaining": "5999",
        "x-ratelimit-reset": "1765831200",
      }),
    });
    expect(result.rateLimit?.limit).toBe(6000);
    expect(result.rateLimit?.remaining).toBe(5999);
    // Retry-After is present on 429 only; null elsewhere.
    expect(result.rateLimit?.retryAfterSeconds).toBeNull();
  });

  it("maps a timeout abort to ClientError kind timeout (js guide: TimeoutError, not AbortError)", async () => {
    const impl: typeof fetch = async (_url, init) => {
      // Fire the caller's deadline signal rejection the way a browser would:
      // AbortSignal.timeout aborts with a TimeoutError DOMException.
      const signal = init?.signal;
      if (signal instanceof AbortSignal && signal.aborted && signal.reason?.name === "TimeoutError") {
        return Promise.reject(signal.reason);
      }
      return Promise.reject(new DOMException("timeout", "TimeoutError"));
    };
    const error = await call("/v1/usage", {
      baseUrl: "https://api.example.com",
      fetchImpl: impl,
      deadlineMs: 20,
    }).catch((e: unknown) => e);
    expect(error).toBeInstanceOf(ClientError);
    expect((error as ClientError).kind).toBe("timeout");
  });

  it("maps a caller abort to ClientError kind aborted", async () => {
    const controller = new AbortController();
    const impl: typeof fetch = async () => {
      controller.abort();
      return Promise.reject(new DOMException("aborted", "AbortError"));
    };
    const error = await call("/v1/usage", {
      baseUrl: "https://api.example.com",
      fetchImpl: impl,
      signal: controller.signal,
    }).catch((e: unknown) => e);
    expect(error).toBeInstanceOf(ClientError);
    expect((error as ClientError).kind).toBe("aborted");
  });
});

describe("pagination caps (CONTRACT.md section 8)", () => {
  it("clamps page sizes to the server-clamped caps without erroring", () => {
    expect(PAGE_SIZE_CAPS).toEqual({ feeds: 100, instruments: 500, invoices: 50, usage: 200 });
    expect(clampLimit("feeds", 500)).toBe(100);
    expect(clampLimit("usage", 10)).toBe(10);
    expect(clampLimit("invoices")).toBe(50);
    expect(clampLimit("instruments", 0)).toBe(1);
  });

  it("guards the symbols list at 20 entries", () => {
    expect(MAX_SYMBOLS).toBe(20);
  });
});

describe("call options plumbing", () => {
  it("sends a JSON body with the content-type header on POST", async () => {
    let seen: RequestInit | undefined;
    const impl: typeof fetch = async (_url, init) => {
      seen = init;
      return jsonResponse(200, envelopeJson({ token: "st_1", expires_in: 300, single_use: true, max_sessions: 5 }));
    };
    const result = await call<{ token: string }>("/v1/stream-token", {
      baseUrl: "https://api.example.com",
      method: "POST",
      body: { feed_id: "feed-001", symbols: ["XAUUSD"] },
      fetchImpl: impl,
    });
    expect(seen?.method).toBe("POST");
    expect(seen?.headers).toEqual({ "content-type": "application/json" });
    expect(JSON.parse(String(seen?.body))).toEqual({ feed_id: "feed-001", symbols: ["XAUUSD"] });
    expect(result.data.token).toBe("st_1");
  });

  it("resolves the path against baseUrl", async () => {
    let seenUrl = "";
    const impl: typeof fetch = async (url) => {
      seenUrl = String(url);
      return jsonResponse(200, envelopeJson(null));
    };
    const options: CallOptions = { baseUrl: "https://api.example.com", fetchImpl: impl };
    await call("/v1/usage", options);
    expect(seenUrl).toBe("https://api.example.com/v1/usage");
  });
});
