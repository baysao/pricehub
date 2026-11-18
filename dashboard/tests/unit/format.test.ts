import { describe, expect, it } from "vitest";
import {
  formatPrice,
  parsePrice,
  splitDecimalString,
  formatCalls,
  formatCallsDelta,
  formatPercent,
  formatAgeMs,
  formatVnd,
} from "../../src/lib/format";

describe("price decimal strings never pass through a float", () => {
  it("round-trips spec fixture prices exactly", () => {
    // Spec fixture: XAUUSD 3,021.08 / 3,021.12; BTCUSD 97,412.50 / 97,413.10.
    for (const price of ["3021.08", "3021.12", "97412.50", "97413.10"]) {
      expect(parsePrice(formatPrice(price))).toBe(price);
    }
  });

  it("round-trips contract section 14 example values, trailing zeros kept", () => {
    // The example quote row: bid "3021.120", ask "3021.340", mid "3021.230", spread "0.220".
    for (const price of ["3021.120", "3021.340", "3021.230", "0.220"]) {
      expect(parsePrice(formatPrice(price))).toBe(price);
    }
  });

  it("formats prices with the en format in every locale (spec number-format rule)", () => {
    expect(formatPrice("3021.08")).toBe("3,021.08");
    expect(formatPrice("97412.50")).toBe("97,412.50");
    expect(formatPrice("3021.120")).toBe("3,021.120");
    expect(formatPrice("0.220")).toBe("0.220");
  });

  it("rejects anything that is not a plain decimal string", () => {
    for (const bad of ["", "3,021.08", "3.02108e3", " 3021.08 ", "3021.08.1", "abc"]) {
      expect(splitDecimalString(bad)).toBeNull();
    }
    expect(() => formatPrice("3021.08e3")).toThrow();
  });

  it("throws rather than converting through a number", () => {
    // Guard against a future edit reaching for Number()/parseFloat: the API
    // surface takes strings only.
    expect(() => formatPrice("3021.081" as string)).not.toThrow();
    expect(() => formatPrice(3021.08 as unknown as string)).toThrow();
  });
});

describe("call counts follow the active locale", () => {
  it("vi groups with dots, en with commas (fixture totals)", () => {
    expect(formatCalls(15100, "vi")).toBe("15.100");
    expect(formatCalls(15100, "en")).toBe("15,100");
    expect(formatCalls(12650, "vi")).toBe("12.650");
    expect(formatCalls(2450, "en")).toBe("2,450");
  });

  it("formats deltas with a sign (V2: calls +800 vs last period)", () => {
    expect(formatCallsDelta(800, "vi")).toBe("+800");
    expect(formatCallsDelta(800, "en")).toBe("+800");
    expect(formatCallsDelta(-40, "en")).toBe("-40");
  });

  it("rejects non-integer counts", () => {
    expect(() => formatCalls(15.1, "vi")).toThrow();
    expect(() => formatCallsDelta(0.5, "en")).toThrow();
  });
});

describe("percentages given as decimal strings", () => {
  it("vi uses a comma, en a dot (V2 expected: +5,6%)", () => {
    expect(formatPercent("5.6", "vi")).toBe("5,6%");
    expect(formatPercent("5.6", "en")).toBe("5.6%");
    expect(formatPercent("-1.2", "vi")).toBe("-1,2%");
  });
});

describe("quote ages", () => {
  it("matches the spec examples with one decimal (0,8 s and 6,2 s in vi)", () => {
    expect(formatAgeMs(800, "vi")).toBe("0,8 s");
    expect(formatAgeMs(6200, "vi")).toBe("6,2 s");
    expect(formatAgeMs(1100, "vi")).toBe("1,1 s");
    expect(formatAgeMs(800, "en")).toBe("0.8 s");
    expect(formatAgeMs(6200, "en")).toBe("6.2 s");
  });
});

describe("VND money", () => {
  it("uses the vi format in both locales (750.000₫)", () => {
    expect(formatVnd(750000)).toBe("750.000₫");
    expect(formatVnd("750000")).toBe("750.000₫");
  });

  it("rejects non-integer minor units", () => {
    expect(() => formatVnd(750000.5)).toThrow();
    expect(() => formatVnd("750,000")).toThrow();
  });
});
