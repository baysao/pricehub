// Known-totals skeleton (plan 05-01 task 4, AC-5). The fixture at
// ./fixtures/workspace.json is the SINGLE source every later view's
// known-totals test extends: each per-view assertion reads
// fixture.variants.<V>.expected, never recomputes answers in view code.
// Plans 05-02 (overview, feeds), 05-03 (api keys, usage, billing) and
// 05-04 (settings, admin) fill the fixme rows in below.
import { test, expect } from "@playwright/test";
import fixture from "./fixtures/workspace.json" with { type: "json" };

// Login smoke: the login route serves (auth entry per AC-3). The login page
// itself is built by task 3 in parallel; if it has not landed when this runs,
// the failure is reported honestly, not papered over.
test("login smoke: the login route serves", async ({ page }) => {
  const response = await page.goto("/login");
  expect(response, "login route responded").not.toBeNull();
  expect(response?.status()).toBe(200);
});

// Base-view smoke: each view serves and renders its fixture numbers.
test("overview view serves", async ({ page }) => {
  const response = await page.goto("/");
  expect(response?.status()).toBe(200);
  await expect(page.getByText("15.100")).toBeVisible();
  await expect(page.getByText("2/2")).toBeVisible();
});

test("feeds view serves", async ({ page }) => {
  const response = await page.goto("/feeds");
  expect(response?.status()).toBe(200);
  await expect(page.getByText("feed-001", { exact: true }).first()).toBeVisible();
  await expect(page.getByText("feed-002", { exact: true }).first()).toBeVisible();
});

test("keys view serves", async ({ page }) => {
  const response = await page.goto("/projects");
  expect(response?.status()).toBe(200);
  await expect(page.getByText("production-key")).toBeVisible();
  await expect(page.getByText("staging-key")).toBeVisible();
});

test("usage view serves", async ({ page }) => {
  const response = await page.goto("/usage");
  expect(response?.status()).toBe(200);
  await expect(page.getByText("12.650")).toBeVisible();
  await expect(page.getByText("2.450")).toBeVisible();
});

// Skeleton rows: one per fixture variant, in view order. Each becomes a real
// known-totals assertion when its view ships.
for (const [variant, definition] of Object.entries(fixture.variants)) {
  test.fixme(`${variant} (${definition.name}): known totals match the fixture expected answers`, () => {
    expect(definition.expected).toBeDefined();
  });
}
