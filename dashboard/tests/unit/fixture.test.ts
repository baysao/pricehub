import { describe, expect, it } from "vitest";
import fixture from "../fixtures/workspace.json";
import { formatPrice, parsePrice, formatCalls, formatPercent } from "../../src/lib/format";

// Fixture verification (AC-5, spec item 61): the fixture parses, its schema is
// complete, and the precomputed numbers agree with the spec's fixture table
// (Dashboard screens, Fixture): production-key 12.650 + staging-key 2.450 =
// 15.100 calls this period; XAUUSD 3,021.08 / 3,021.12; BTCUSD 97,412.50 /
// 97,413.10; pinned clock now = 2026-11-17 09:45 Asia/Ho_Chi_Minh.

const MINUTE_S = 60;

describe("fixture schema", () => {
  it("parses and carries every section the view contracts name", () => {
    for (const section of [
      "meta",
      "workspace",
      "period",
      "calls",
      "rate_limit",
      "feeds",
      "prices",
      "billing",
      "admin",
      "variants",
    ]) {
      expect(fixture, section).toHaveProperty(section);
    }
  });

  it("pins the spec clock", () => {
    expect(fixture.meta.now).toBe("2026-11-17T09:45:00+07:00");
  });
});

describe("fixture sums vs the spec table", () => {
  it("workspace total equals the sum of keys: 12.650 + 2.450 = 15.100", () => {
    const prod = fixture.calls.keys.key_prod.calls;
    const stage = fixture.calls.keys.key_stage.calls;
    expect(prod).toBe(12650);
    expect(stage).toBe(2450);
    expect(fixture.calls.this_period_total).toBe(prod + stage);
    expect(fixture.calls.this_period_total).toBe(15100);
  });

  it("displays the spec's vi and en call figures through formatCalls", () => {
    expect(formatCalls(fixture.calls.this_period_total, "vi")).toBe("15.100");
    expect(formatCalls(fixture.calls.this_period_total, "en")).toBe("15,100");
  });

  it("first period has no last-period count (shown as Ky dau tien)", () => {
    expect(fixture.period.first_period).toBe(true);
    expect(fixture.calls.last_period_total).toBeNull();
  });
});

describe("fixture prices vs the spec table", () => {
  it("carries the landing sample set as decimal strings", () => {
    expect(fixture.prices.XAUUSD).toEqual({ bid: "3021.08", ask: "3021.12" });
    expect(fixture.prices.BTCUSD).toEqual({ bid: "97412.50", ask: "97413.10" });
  });

  it("every price round-trips the formatter exactly (no float in between)", () => {
    for (const side of Object.values(fixture.prices)) {
      for (const value of [side.bid, side.ask]) {
        expect(parsePrice(formatPrice(value))).toBe(value);
      }
    }
  });
});

describe("pinned-clock arithmetic", () => {
  it("trial days left round up to 4 of 7 at the pinned clock", () => {
    const now = new Date(fixture.meta.now).getTime();
    const end = new Date(fixture.workspace.trial_end).getTime();
    expect(Number.isFinite(now)).toBe(true);
    expect(Number.isFinite(end)).toBe(true);
    const daysLeft = Math.ceil((end - now) / 86_400_000);
    expect(daysLeft).toBe(fixture.workspace.trial_days_left);
    expect(daysLeft).toBe(4);
    expect(fixture.workspace.trial_days_total).toBe(7);
  });

  it("the QR countdown matches its display (14:32 = 872 s)", () => {
    const { countdown_s, countdown_display } = fixture.billing.awaiting_payment;
    const [minutes, seconds] = countdown_display.split(":").map(Number);
    expect(minutes * MINUTE_S + seconds).toBe(countdown_s);
    expect(countdown_s).toBe(872);
  });

  it("key last-used times match the spec (production 09:41, staging 18:05 +07)", () => {
    expect(fixture.calls.keys.key_prod.last_used_at).toBe("2026-11-17T09:41:00+07:00");
    expect(fixture.calls.keys.key_stage.last_used_at).toBe("2026-11-16T18:05:00+07:00");
  });
});

describe("feeds vs the spec table", () => {
  it("two of two live with the spec's ages, thresholds and generations", () => {
    const feed1 = fixture.feeds["feed-001"];
    const feed2 = fixture.feeds["feed-002"];
    expect(feed1.symbol).toBe("XAUUSD");
    expect(feed1.quote_age_ms).toBe(800);
    expect(feed1.stale_threshold_ms).toBe(5000);
    expect(feed1.route_generation).toBe(3);
    expect(feed1.route_generation_yesterday).toBe(3);
    expect(feed2.symbol).toBe("BTCUSD");
    expect(feed2.quote_age_ms).toBe(1100);
    expect(feed2.stale_threshold_ms).toBe(5000);
    expect(feed2.route_generation).toBe(1);
    expect(feed2.route_generation_yesterday).toBe(1);
    expect(feed1.quote).toBe("available");
    expect(feed2.quote).toBe("available");
  });

  it("rate limit is 6000 per 3600 s per key, zero 429s in the base fixture", () => {
    expect(fixture.rate_limit).toMatchObject({ limit: 6000, window: "3600s", bucket: "per_api_key" });
    expect(fixture.rate_limit.rate429_last_24h).toBe(0);
  });

  it("billing shows no paid invoice, the 750.000 plan, and the awaiting order", () => {
    expect(fixture.billing.invoices).toEqual([]);
    expect(fixture.billing.plan_price_minor).toBe(750000);
    expect(fixture.billing.awaiting_payment.order_code).toBe("PH1-20261117-7F21");
    expect(fixture.billing.awaiting_payment.amount_minor).toBe(750000);
  });

  it("admin sees zero open reconcile items and both collectors connected", () => {
    expect(fixture.admin.reconcile_open).toBe(0);
    expect(fixture.admin.feed_health["feed-001"].collector).toBe("connected");
    expect(fixture.admin.feed_health["feed-002"].collector).toBe("connected");
    expect(fixture.admin.feed_health["feed-001"].last_heartbeat_ms).toBe(2000);
    expect(fixture.admin.feed_health["feed-002"].last_heartbeat_ms).toBe(2000);
  });
});

describe("variants V1 to V8 with precomputed expected answers", () => {
  const names = ["V1", "V2", "V3", "V4", "V5", "V6", "V7", "V8"] as const;

  it("all eight variants exist with overrides and expected answers", () => {
    for (const name of names) {
      const variant = fixture.variants[name];
      expect(variant, name).toBeDefined();
      expect(variant.overrides, `${name} overrides`).toBeDefined();
      expect(variant.expected, `${name} expected`).toBeDefined();
    }
  });

  it("V1: 3 days left drives the Subscribe prompt", () => {
    expect(fixture.variants.V1.overrides.workspace?.trial_days_left).toBe(3);
    expect(fixture.variants.V1.expected.overview?.subscribe_prompt).toBe("Đăng ký");
  });

  it("V2: +800 calls is +5,6% of last period, 72h window minus 30h leaves 42h", () => {
    const delta = fixture.calls.this_period_total - fixture.variants.V2.overrides.calls?.last_period_total!;
    expect(delta).toBe(800);
    const percent = ((delta / fixture.variants.V2.overrides.calls!.last_period_total!) * 100).toFixed(1);
    expect(percent).toBe("5.6");
    expect(formatPercent(percent, "vi")).toBe("5,6%");
    expect(fixture.variants.V2.expected.overview?.calls_delta).toBe("+800");
    expect(fixture.variants.V2.expected.overview?.calls_delta_percent_vi).toBe("+5,6%");
    expect(72 - fixture.variants.V2.overrides.billing?.past_due_entered_hours_ago).toBe(42);
    expect(fixture.variants.V2.expected.overview?.renewal_banner).toBe("42 giờ");
  });

  it("V3: 6,2 s age exceeds the 5 s threshold, so the label is stale", () => {
    const age = fixture.variants.V3.overrides.feeds?.["feed-001"]?.quote_age_ms;
    expect(age).toBeGreaterThan(fixture.feeds["feed-001"].stale_threshold_ms);
    expect(age).toBe(6200);
    expect(fixture.variants.V3.expected.feeds?.["feed-001"]).toBe("Dữ liệu cũ");
  });

  it("V4: 12 rate-limited responses in 24 h against the 6000/h limit", () => {
    expect(fixture.variants.V4.overrides.rate_limit?.rate429_last_24h).toBe(12);
    expect(fixture.variants.V4.expected.usage?.count_429).toBe("12");
    expect(fixture.variants.V4.expected.usage?.limit).toBe("6000");
  });

  it("V5: the oldest open item at 26 h exceeds the 24 h flag threshold", () => {
    expect(fixture.variants.V5.overrides.admin?.reconcile_open).toBe(2);
    expect(fixture.variants.V5.overrides.admin?.oldest_open_hours).toBeGreaterThan(24);
    expect(fixture.variants.V5.expected.admin?.flagged_oldest).toBe("26 h");
  });

  it("V6: a 45 s heartbeat exceeds the 30 s plan-config threshold", () => {
    expect(fixture.variants.V6.overrides.feeds?.["feed-002"]?.last_heartbeat_ms).toBe(45000);
    expect(fixture.variants.V6.expected.admin?.["feed-002"]).toBe("Mất kết nối collector");
  });

  it("V7: the server reporting the intent expired drives the expired copy", () => {
    expect(fixture.variants.V7.overrides.billing?.awaiting_payment?.state).toBe("expired");
    expect(fixture.variants.V7.expected.billing?.qr_expired).toBe("Mã QR đã hết hạn");
    expect(fixture.variants.V7.expected.billing?.action).toBe("Tạo mã mới");
  });

  it("V8: 31 unused days exceeds the 30-day plan-config threshold", () => {
    expect(fixture.variants.V8.overrides.calls?.keys?.key_stage?.unused_days).toBeGreaterThan(30);
    expect(fixture.variants.V8.expected.api_keys?.key_stage).toBe("không dùng 30 ngày");
  });
});
