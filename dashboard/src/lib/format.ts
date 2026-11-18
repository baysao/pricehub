// Display formatting for the dashboard. Rule (plan 05-01 task 4, AC-4): a
// price value must NEVER pass through a JS float. Prices arrive as decimal
// strings (CONTRACT.md section 1) and every price operation here is pure
// string manipulation. Counts, ages and percentages are quantities, not
// prices, and use ordinary numeric arithmetic on integers.
//
// Number formats (spec, Dashboard screens > Fixture > Number formats):
// VND amounts use the vi format in both locales; call counts, percentages and
// durations follow the active locale; FX and crypto prices ALWAYS use the en
// format, matching the API's decimal strings.

export type Locale = "vi" | "en";

const GROUP_SEP: Record<Locale, string> = { vi: ".", en: "," };
const DECIMAL_SEP: Record<Locale, string> = { vi: ",", en: "." };
const EN_GROUP_SEP = ",";
const EN_DECIMAL_SEP = ".";

// Splits a decimal string into sign, integer and fraction digits. Returns
// null for anything that is not a plain decimal string (no exponent, no
// separators, no whitespace): the caller gets an error, not a float.
export function splitDecimalString(
  value: string,
): { negative: boolean; int: string; frac: string } | null {
  // A price must arrive as a string. A JS number here would mean the value
  // passed through a float somewhere upstream, which the contract forbids.
  if (typeof value !== "string") return null;
  const match = /^(-?)(\d+)(?:\.(\d+))?$/.exec(value);
  if (!match) return null;
  return { negative: match[1] === "-", int: match[2], frac: match[3] ?? "" };
}

function groupDigits(digits: string, separator: string): string {
  let out = "";
  for (let i = 0; i < digits.length; i += 1) {
    const fromRight = digits.length - i;
    out += digits[i];
    if (fromRight > 1 && (fromRight - 1) % 3 === 0) out += separator;
  }
  return out;
}

// Formats a price decimal string for display. Prices always use the en
// format ("3,021.08"), per the spec's number-format rule. Trailing fraction
// digits are preserved exactly ("3021.120" keeps its final zero).
export function formatPrice(price: string): string {
  const parts = splitDecimalString(price);
  if (!parts) throw new Error(`not a decimal-string price: "${price}"`);
  const sign = parts.negative ? "-" : "";
  const grouped = groupDigits(parts.int, EN_GROUP_SEP);
  return parts.frac ? `${sign}${grouped}${EN_DECIMAL_SEP}${parts.frac}` : `${sign}${grouped}`;
}

// Inverse of formatPrice: strips display grouping and returns the decimal
// string that round-trips exactly to the original API value.
export function parsePrice(formatted: string): string {
  const cleaned = formatted.replaceAll(EN_GROUP_SEP, "").trim();
  if (!splitDecimalString(cleaned)) throw new Error(`not a price display string: "${formatted}"`);
  return cleaned;
}

// Formats an integer count (call counts, key counts). Locale decides the
// grouping separator: vi "15.100", en "15,100". Integers only: never used for
// prices.
export function formatCalls(count: number, locale: Locale): string {
  if (!Number.isInteger(count) || count < 0) {
    throw new Error(`not a non-negative integer count: ${count}`);
  }
  return groupDigits(String(count), GROUP_SEP[locale]);
}

// Formats a signed count delta: "+800", vi grouping follows the locale.
export function formatCallsDelta(delta: number, locale: Locale): string {
  if (!Number.isInteger(delta)) throw new Error(`not an integer delta: ${delta}`);
  const sign = delta < 0 ? "-" : "+";
  return `${sign}${groupDigits(String(Math.abs(delta)), GROUP_SEP[locale])}`;
}

// Formats a percentage given as a decimal STRING ("5.6"), so no ratio ever
// passes through a float either. Sign is preserved; the caller decides the
// sign. vi "5,6%", en "5.6%".
export function formatPercent(percent: string, locale: Locale): string {
  const parts = splitDecimalString(percent);
  if (!parts) throw new Error(`not a decimal-string percent: "${percent}"`);
  const sign = parts.negative ? "-" : "";
  const body = parts.frac
    ? `${parts.int}${DECIMAL_SEP[locale]}${parts.frac}`
    : parts.int;
  return `${sign}${body}%`;
}

// Formats a quote age in milliseconds as seconds with one decimal, matching
// the spec's examples ("0,8 s", "6,2 s" vi; "0.8 s", "6.2 s" en).
export function formatAgeMs(ms: number, locale: Locale): string {
  if (!Number.isFinite(ms) || ms < 0) throw new Error(`not a non-negative age: ${ms}`);
  const seconds = (Math.round(ms / 10) / 100).toFixed(1);
  const [int, frac] = seconds.split(".");
  return `${groupDigits(int, GROUP_SEP[locale])}${DECIMAL_SEP[locale]}${frac} s`;
}

// Formats VND money from integer minor units. Per the spec, VND uses the vi
// format in BOTH locales ("750.000₫"). VND has no fractional minor unit in
// V1; non-VND currencies are out of scope until Phase 3.
export function formatVnd(amountMinor: number | string): string {
  const raw = typeof amountMinor === "number" ? String(amountMinor) : amountMinor;
  if (!/^\d+$/.test(raw)) throw new Error(`not an integer minor-unit amount: ${raw}`);
  return `${groupDigits(raw, GROUP_SEP.vi)}₫`;
}
