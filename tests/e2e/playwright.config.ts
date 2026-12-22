import { availableParallelism } from "node:os";
import { join } from "node:path";
import { defineConfig, devices } from "@playwright/test";

import { artifactsDir, authFile, webUrl } from "./scripts/stack.ts";

export default defineConfig({
  testDir: "./tests",
  outputDir: join(artifactsDir, "test-results"),
  globalSetup: "./global-setup.ts",
  fullyParallel: true,
  workers: Math.min(availableParallelism(), 12),
  forbidOnly: !!process.env.CI,
  retries: process.env.CI ? 1 : 0,
  reporter: [
    [process.env.CI ? "github" : "list"],
    ["html", { open: "never", outputFolder: join(artifactsDir, "playwright-report") }],
  ],
  use: {
    baseURL: webUrl,
    locale: "en-GB",
    timezoneId: "Europe/Prague",
    trace: "retain-on-failure",
    screenshot: "only-on-failure",
  },
  projects: [
    {
      name: "chromium",
      use: {
        ...devices["Desktop Chrome"],
        storageState: authFile,
      },
    },
  ],
  webServer: [
    {
      command: "node scripts/start-app.ts",
      url: `${webUrl}/up`,
      reuseExistingServer: false,
      timeout: 60_000,
      gracefulShutdown: { signal: "SIGTERM", timeout: 10_000 },
    },
  ],
});
