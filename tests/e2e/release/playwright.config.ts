import { defineConfig } from "@playwright/test";

process.env.E2E_MAILPIT_URL = `http://127.0.0.1:${process.env.RELEASE_MAIL_PORT ?? 8286}`;

export default defineConfig({
  testDir: ".",
  outputDir: "../.stack/release-results",
  workers: 1,
  timeout: 240_000,
});
