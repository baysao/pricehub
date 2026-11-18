import { defineConfig } from "vitest/config";

// Unit tests only. The Playwright specs live in the same directory but are
// excluded here (vitest's default include would otherwise pick up
// *.spec.ts and try to run them under vitest).
export default defineConfig({
  test: {
    include: ["tests/unit/**/*.test.ts"],
    environment: "node",
  },
});
