import { expect, test as base } from "@playwright/test";

import { workerApiAuthFile, workerAuthFile } from "../scripts/stack";

export const test = base.extend<{ failOnServerErrors: void }>({
  // oxlint-disable-next-line no-empty-pattern -- Playwright reads a fixture's dependencies from this pattern
  storageState: async ({}, use, testInfo) => {
    await use(workerAuthFile(testInfo.parallelIndex));
  },
  request: async ({ playwright, baseURL, storageState }, use, testInfo) => {
    const own = storageState === workerAuthFile(testInfo.parallelIndex);
    const request = await playwright.request.newContext({
      baseURL,
      storageState: own ? workerApiAuthFile(testInfo.parallelIndex) : storageState,
    });
    await use(request);
    await request.dispose();
  },
  failOnServerErrors: [
    async ({ context }, use) => {
      const errors: string[] = [];
      context.on("response", (res) => {
        if (res.status() >= 500)
          errors.push(`${res.status()} ${res.request().method()} ${res.url()}`);
      });
      context.on("weberror", (e) => errors.push(`page error: ${e.error().message}`));
      await use();
      expect(errors, "server errors and uncaught page errors").toEqual([]);
    },
    { auto: true },
  ],
});

export { expect };
