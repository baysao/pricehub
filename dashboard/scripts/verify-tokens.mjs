// Asserts dashboard/tailwind.config.ts and dashboard/src/app/tokens.css carry
// exactly the values of the root design-tokens.json (no drift, no hand-copied
// tokens). Run: node scripts/verify-tokens.mjs  (exit 0 = parity)
import { readFileSync } from "node:fs";
import path from "node:path";
import { pathToFileURL, fileURLToPath } from "node:url";

const here = path.dirname(fileURLToPath(import.meta.url));
const dashboardDir = path.resolve(here, "..");
const tokens = JSON.parse(
  readFileSync(path.resolve(dashboardDir, "..", "design-tokens.json"), "utf8")
);

// Node >= 23.6 strips TS types natively, so the generated .ts config imports as-is.
const config = (
  await import(pathToFileURL(path.join(dashboardDir, "tailwind.config.ts")).href)
).default;
const theme = config.theme.extend;

const css = readFileSync(path.join(dashboardDir, "src", "app", "tokens.css"), "utf8");
const cssVars = Object.fromEntries(
  [...css.matchAll(/^\s*--([\w-]+):\s*(.+);$/gm)].map((m) => [m[1], m[2]])
);

const failures = [];
const expectEqual = (label, actual, expected) => {
  if (JSON.stringify(actual) !== JSON.stringify(expected)) {
    failures.push(`${label}: got ${JSON.stringify(actual)}, expected ${JSON.stringify(expected)}`);
  }
};

for (const [k, v] of Object.entries(tokens.color)) {
  expectEqual(`color.${k}`, theme.colors[k], v.$value);
  expectEqual(`css var color-${k}`, cssVars[`color-${k}`], v.$value);
}
for (const [k, v] of Object.entries(tokens.weight)) {
  expectEqual(`weight.${k}`, Number(theme.fontWeight[k]), v.$value);
}
for (const [k, v] of Object.entries(tokens.dimension)) {
  if (k === "radius") expectEqual(`dimension.${k}`, theme.borderRadius.DEFAULT, v.$value);
  else expectEqual(`dimension.${k}`, theme.spacing[k], v.$value);
  expectEqual(`css var dimension-${k}`, cssVars[`dimension-${k}`], v.$value);
}
for (const [k, v] of Object.entries(tokens.typography)) {
  expectEqual(`typography.${k}`, theme.fontSize[k], v.$value);
  expectEqual(`css var typography-${k}`, cssVars[`typography-${k}`], v.$value);
}
for (const [k, v] of Object.entries(tokens.motion)) {
  expectEqual(`motion.${k}`, theme.transitionDuration[k], v.$value);
  expectEqual(`css var motion-${k}`, cssVars[`motion-${k}`], v.$value);
}
// Font family tails must equal the token stacks (leading var() binds next/font).
for (const k of ["display", "body", "mono"]) {
  const tail = theme.fontFamily[k].filter((f) => !f.startsWith("var("));
  expectEqual(`font.${k}`, tail, tokens.font[k].$value);
}

if (failures.length > 0) {
  console.error(`verify-tokens: FAIL (${failures.length})`);
  for (const f of failures) console.error(`  ${f}`);
  process.exit(1);
}
console.log("verify-tokens: PASS (tailwind.config.ts and tokens.css equal design-tokens.json)");
