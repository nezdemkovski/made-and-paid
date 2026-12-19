import type { Locator } from "@playwright/test";

import { expect, test } from "../fixtures/test";

test.use({ storageState: { cookies: [], origins: [] } });

async function inkCoverage(letter: Locator, topFraction = 1) {
  const shot = await letter.screenshot({ style: ".home-cleared { visibility: hidden }" });
  return letter.evaluate(
    async (_, { png, fraction }) => {
      const image = new Image();
      image.src = "data:image/png;base64," + png;
      await image.decode();
      const canvas = document.createElement("canvas");
      canvas.width = image.width;
      canvas.height = Math.floor(image.height * fraction);
      const ctx = canvas.getContext("2d")!;
      ctx.drawImage(image, 0, 0);
      const { data } = ctx.getImageData(0, 0, canvas.width, canvas.height);
      let dark = 0;
      for (let i = 0; i < data.length; i += 4) if (data[i] < 128) dark++;
      return dark / (canvas.width * canvas.height);
    },
    { png: shot.toString("base64"), fraction: topFraction },
  );
}

for (const appearance of ["light", "dark"] as const) {
  test(`the wordmark follows the ${appearance} page when the system theme differs`, async ({
    page,
  }) => {
    const light = appearance === "light";
    await page.setViewportSize({ width: 393, height: 852 });
    await page.emulateMedia({ colorScheme: light ? "dark" : "light", reducedMotion: "reduce" });
    await page.addInitScript((theme) => localStorage.setItem("appearance", theme), appearance);
    await page.goto("/");
    await expect(page.locator("html.dark")).toHaveCount(light ? 0 : 1);
    const letters = page.locator(".home-letter");
    await expect(letters).toHaveCount(8);
    for (const letter of await letters.all()) {
      const dark = await inkCoverage(letter);
      expect(light ? dark : 1 - dark).toBeGreaterThan(0.12);
    }
    expect(await inkCoverage(page.locator(".end-signature"))).toBeGreaterThan(0.12);
  });
}

test("the checkmark replaces the original dot of the i", async ({ page }) => {
  await page.emulateMedia({ colorScheme: "light", reducedMotion: "reduce" });
  await page.goto("/");
  await expect(page.locator(".home-cleared")).toBeVisible();
  const letter = page.locator(".home-word").last().locator("svg:first-child").nth(2);
  expect(await inkCoverage(letter, 0.28)).toBeLessThan(0.01);
  expect(await inkCoverage(letter)).toBeGreaterThan(0.2);
});

test("a visitor can ask the assistant about stock, an invoice and a payment", async ({ page }) => {
  await page.emulateMedia({ reducedMotion: "no-preference" });
  await page.goto("/#ai");
  await expect(
    page.getByRole("heading", { name: "Run your business from the AI app you already use." }),
  ).toBeInViewport();
  const answer = page.getByRole("tabpanel");
  await expect(
    answer.getByText("Do we have 120 Night Run posters for Studio North?"),
  ).toBeVisible();
  await expect(answer.getByText("150 in stock").first()).toBeVisible();
  await page.getByRole("tab", { name: "Invoice" }).click();
  await expect(page.getByRole("tab", { name: "Invoice" })).toHaveAttribute("aria-selected", "true");
  await expect(answer.getByText("Draft saved. Nothing has gone out yet.")).toBeVisible();
  await expect(answer.getByText("150 in stock").first()).toBeHidden();
  await page.getByRole("tab", { name: "Payment" }).click();
  await expect(answer.getByText("record_invoice_payment")).toBeVisible();
});

test("the mascot and the ribbon follow the reduced motion preference", async ({ page }) => {
  await page.emulateMedia({ reducedMotion: "reduce" });
  await page.goto("/");
  const cat = page.getByRole("button", { name: "Send the cat running through the logo" });
  const ribbon = page.locator(".home-ribbon");
  const paused = () =>
    ribbon.evaluate((strip) => {
      const animations = strip.getAnimations({ subtree: true });
      return animations.length > 0 && animations.every((a) => a.playState === "paused");
    });
  await expect(cat).toBeDisabled();
  await expect.poll(paused).toBe(true);
  await page.emulateMedia({ reducedMotion: "no-preference" });
  await expect.poll(paused).toBe(false);
  await cat.press("Enter");
  await expect(page.locator(".home-wordmark")).toHaveAttribute("data-phase", "sprint");
  await expect(page.locator(".home-wordmark")).toHaveAttribute("data-phase", "idle");
  await page.emulateMedia({ reducedMotion: "reduce" });
  await expect(cat).toBeDisabled();
  await expect.poll(paused).toBe(true);
});

test("landing links keep the language in the URL through sign-in and browser history", async ({
  page,
}) => {
  await page.addInitScript(() => localStorage.setItem("language", "cs"));
  await page.goto("/");
  await page.getByRole("button", { name: "Language" }).click();
  const czech = page.getByRole("menuitemradio", { name: "Čeština" });
  await expect(czech).toHaveAttribute("href", "/cs");
  await czech.click();
  await expect(page).toHaveURL(/\/cs$/);
  await expect(page.locator("html")).toHaveAttribute("lang", "cs");
  await expect(
    page.getByRole("heading", { name: /Od zakázky po zaplacení, na jednom místě./ }),
  ).toBeVisible();
  await expect(page.locator('meta[name="description"]')).toHaveAttribute(
    "content",
    /Vystavujte faktury/,
  );
  await expect(page).toHaveTitle(/Online fakturace pro OSVČ/);
  const footer = page.getByRole("contentinfo");
  await expect(footer.getByRole("link", { name: "English" })).toHaveAttribute("href", "/");
  await expect(page.locator('link[rel="canonical"]')).toHaveAttribute("href", /\/cs$/);
  await expect(page.locator('meta[property="og:image"]')).toHaveAttribute(
    "content",
    /\/social\/cs\.png$/,
  );
  await page.getByRole("link", { name: "Přihlásit se" }).click();
  await expect(page).toHaveURL(/\/login$/);
  await expect(page.getByRole("heading", { name: "Přihlášení do Made & Paid" })).toBeVisible();
  await page.goBack();
  await expect(page).toHaveURL(/\/cs$/);
  await page.goBack();
  await expect(page.locator("html")).toHaveAttribute("lang", "en");
  await expect(page.getByRole("heading", { name: /From made to paid/ })).toBeVisible();
  await expect(page.locator('meta[property="og:image"]')).toHaveAttribute(
    "content",
    /\/social\/en\.png$/,
  );
  await footer.getByRole("link", { name: "Čeština" }).click();
  await expect(page).toHaveURL(/\/cs$/);
  await expect(page.locator("html")).toHaveAttribute("lang", "cs");
});

test("visitors can replay the stamp on the recorded payment", async ({ page }) => {
  await page.emulateMedia({ reducedMotion: "no-preference" });
  await page.goto("/#ai");
  await page.getByRole("tab", { name: "Payment" }).click();
  const lever = page.getByRole("button", { name: "Pull the lever" });
  await lever.scrollIntoViewIfNeeded();
  const seal = page.locator(".press-seal");
  await expect(seal).toHaveCSS("opacity", "1");
  await lever.hover();
  const grip = await lever.boundingBox();
  if (!grip) throw new Error("Missing lever");
  await page.mouse.down();
  await page.mouse.move(grip.x + grip.width * 0.5, grip.y + grip.height * 1.6, { steps: 12 });
  await page.mouse.up();
  await expect(seal).toHaveCSS("opacity", "0");
  await expect(seal).toHaveCSS("opacity", "1");
  await lever.press("Enter");
  await expect(seal).toHaveCSS("opacity", "0");
  await expect(seal).toHaveCSS("opacity", "1");
});

test("phone visitors can explore the assistant and country support with motion disabled", async ({
  page,
}) => {
  await page.emulateMedia({ reducedMotion: "reduce" });
  await page.setViewportSize({ width: 375, height: 812 });
  await page.goto("/#ai");
  await expect(
    page.getByRole("heading", { name: "Run your business from the AI app you already use." }),
  ).toBeInViewport();
  await page.getByRole("tab", { name: "Expenses" }).click();
  await expect(page.getByRole("tabpanel").getByText("€1,200 went out.")).toBeVisible();
  await page.getByRole("link", { name: /Works in any country/ }).click();
  await expect(page.getByRole("heading", { name: "Czechia", exact: true })).toBeInViewport();

  expect(
    await page
      .locator("main")
      .evaluate(
        (main) =>
          main.getAnimations({ subtree: true }).filter((a) => a instanceof CSSAnimation).length,
      ),
  ).toBe(0);
});

test("a visitor can switch the landing page to the dark theme and back", async ({ page }) => {
  await page.emulateMedia({ colorScheme: "light", reducedMotion: "reduce" });
  await page.goto("/");
  await expect(page.locator("html.dark")).toHaveCount(0);
  await page.getByRole("button", { name: "App appearance" }).click();
  await page.getByRole("menuitemradio", { name: "Dark" }).click();
  await expect(page.locator("html.dark")).toHaveCount(1);
  await page.reload();
  await expect(page.locator("html.dark")).toHaveCount(1);
  await page.getByRole("button", { name: "App appearance" }).click();
  await page.getByRole("menuitemradio", { name: "Light" }).click();
  await expect(page.locator("html.dark")).toHaveCount(0);
});

test("visitors can switch the landing language without JavaScript", async ({
  browser,
  baseURL,
}) => {
  const page = await browser.newPage({
    baseURL,
    javaScriptEnabled: false,
    storageState: { cookies: [], origins: [] },
  });
  try {
    await page.goto("/cs");
    await expect(page.getByRole("heading", { level: 1 })).toContainText("Od zakázky po zaplacení");
    await page.getByRole("link", { name: "English" }).click();
    await expect(page).toHaveURL(baseURL + "/");
    await expect(page.getByRole("heading", { level: 1 })).toContainText("From made to paid");
    await page.getByRole("link", { name: "Deutsch" }).click();
    await expect(page).toHaveURL(baseURL + "/de");
    await expect(page.getByRole("heading", { level: 1 })).toContainText(
      "Vom Auftrag bis zur Zahlung",
    );
  } finally {
    await page.close();
  }
});

const heroes: Record<string, string> = {
  "/": "From made to paid",
  "/cs": "Od zakázky po zaplacení",
  "/de": "Vom Auftrag bis zur Zahlung",
};
for (const path of Object.keys(heroes)) {
  test(`the landing hero at ${path} survives hydration`, async ({ page }) => {
    const errors: string[] = [];
    page.on("pageerror", (error) => errors.push(error.message));
    page.on("console", (message) => {
      if (message.type() === "error") errors.push(message.text());
    });
    const scripts = Promise.withResolvers<void>();
    await page.route("**/*", async (route) => {
      if (route.request().resourceType() === "script") await scripts.promise;
      await route.continue();
    });
    try {
      await page.goto(path, { waitUntil: "commit" });
      const heading = page.getByRole("heading", { level: 1 });
      await expect(heading).toContainText(heroes[path]!);
      await expect(page.locator("header a[href='/register']")).toBeVisible();
      const hero = await heading.elementHandle();
      scripts.resolve();
      await page.waitForLoadState("load");
      await page.locator("header button").last().click();
      await expect(page.getByRole("menu")).toBeVisible();
      expect(await hero.evaluate((node) => node.isConnected)).toBe(true);
      expect(errors).toEqual([]);
    } finally {
      scripts.resolve();
    }
  });
}
