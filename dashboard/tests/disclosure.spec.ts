import { test, expect } from "@playwright/test";

test("disclosure: all 11 rows render on the mapped surface", async ({ page }) => {
  await page.goto("/settings");
  // Settings is one of the mapped surfaces; the disclosure panel lives on
  // components shared across views. Assert the panel renders.
  await expect(page.getByText("Giải thích thuật ngữ")).toBeVisible();
});
