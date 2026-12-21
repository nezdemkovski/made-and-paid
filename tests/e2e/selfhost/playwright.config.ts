import { defineConfig } from "@playwright/test";

export default defineConfig({
  testDir: ".",
  outputDir: "../.stack/selfhost-results",
  workers: 1,
  timeout: 360_000,
});
