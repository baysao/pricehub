import { defineConfig, devices } from "@playwright/test";

// Runs against the production build (plan verification: Node + Chrome), not
// the dev server. Start it with `npm run build && npm run start` and point
// DASHBOARD_URL at it; the default is the local production port.
const baseURL = process.env.DASHBOARD_URL ?? "http://127.0.0.1:3000";

export default defineConfig({
  testDir: ".",
  testMatch: /.*\.spec\.ts$/,
  timeout: 30_000,
  expect: { timeout: 5_000 },
  use: {
    ...devices["Desktop Chrome"],
    baseURL,
    channel: "chrome",
  },
});
