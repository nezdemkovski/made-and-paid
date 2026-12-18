import { expect, test } from "../fixtures/test";
import type { APIRequestContext, BrowserContext, Page } from "@playwright/test";

import { createAccount } from "../fixtures/accounts";
import { unique } from "../fixtures/app";
import { createContact } from "../fixtures/contacts";
import { closeDeal, createDeal, createFlow } from "../fixtures/deals";
import { line } from "../fixtures/documents";
import { createGenerator } from "../fixtures/generators";
import { createInvoice } from "../fixtures/invoices";

const open = async (page: Page, path = "/dashboard") => {
  await page.goto(path);
  await expect(page.getByRole("button", { name: "Quick create" })).toBeVisible();
};

test.describe("navigation", () => {
  test("the create button makes the section's record and its menu every other kind", async ({
    page,
  }) => {
    await open(page);

    const create = page.getByRole("link", { name: "New invoice", exact: true });
    await expect(create).toHaveAttribute("href", "/invoices/create");
    await expect(create).toHaveAttribute("aria-keyshortcuts", "N");
    await expect(create.locator("kbd")).toHaveText("N");
    await page.getByRole("button", { name: "Quick create" }).click();
    const menu = page.getByRole("menu");
    const nouns = [
      "Estimate",
      "Expense",
      "Inbox file",
      "Contact",
      "Template",
      "Recurring invoice",
      "Recurring expense",
      "Deal",
      "Stock item",
      "Price list item",
      "Stock movements",
    ];
    await expect(menu.getByRole("menuitem")).toHaveText(
      nouns.map((n) => new RegExp(`${n}[A-Z]?$`)),
    );
    await expect(menu.getByRole("menuitem", { name: "New estimate" })).toBeVisible();
    await menu.getByRole("menuitem", { name: /New expense/ }).click();

    await expect(page).toHaveURL(/\/expenses\/create$/);
  });

  test("the sidebar follows nested records and their list filters", async ({ page, request }) => {
    const template = await createGenerator(request, {
      name: unique("Template"),
      recurring: false,
      lines: [line(800, "Správa webu")],
    });
    const flow = await createFlow(request);
    const deal = await createDeal(request, { deal_flow_id: flow.id });
    await closeDeal(request, deal.id, "won");
    const item = (name: string) =>
      page.getByRole("navigation", { name: "Main navigation" }).getByRole("link", { name });

    await page.goto(`/generators/${template.id}`);
    await expect(item("Templates")).toHaveAttribute("aria-current", "page");
    await expect(item("Recurring invoices")).not.toHaveAttribute("aria-current", "page");

    await page.goto("/generators?recurring=true&q=hosting");
    await expect(item("Recurring invoices")).toHaveAttribute("aria-current", "page");

    await page.goto(`/deals/${deal.id}`);
    await expect(item("Won")).toHaveAttribute("aria-current", "page");
    await expect(item("Deals")).not.toHaveAttribute("aria-current", "page");
  });

  test("the phone menu opens at the current page and closes on selection", async ({ page }) => {
    await page.setViewportSize({ width: 375, height: 812 });
    await page.goto("/contacts/export");
    await page.getByRole("button", { name: "Menu", exact: true }).click();
    const drawer = page.getByRole("dialog", { name: "Menu" });
    const active = drawer.getByRole("link", { name: "Export", exact: true });
    await expect(active).toHaveAttribute("aria-current", "page");
    await expect(active).toBeInViewport({ ratio: 1 });
    await drawer.getByRole("link", { name: "All contacts" }).click();
    await expect(drawer).toBeHidden();
    await expect(page).toHaveURL(/\/contacts$/);
  });

  test("the launcher jumps to a section", async ({ page }) => {
    await open(page);

    await page.keyboard.press("ControlOrMeta+k");
    const palette = page.getByRole("dialog", { name: "Launcher" });
    await expect(palette).toBeVisible();
    await palette.getByRole("combobox").fill("contac");
    await palette.getByRole("option", { name: /^Contacts/ }).click();

    await expect(page).toHaveURL(/\/contacts\/overview$/);
    await expect(palette).toBeHidden();
  });

  test("phone users can select, act on and open a listed invoice", async ({ page, request }) => {
    const subject = await createContact(request);
    const invoice = await createInvoice(request, { contact_id: subject.id });
    await page.setViewportSize({ width: 375, height: 812 });
    await page.goto("/invoices?q=" + encodeURIComponent(invoice.number!));
    const checkbox = page.getByRole("checkbox", {
      name: `Select ${invoice.number} for a bulk action`,
    });
    await expect(checkbox).toBeVisible();
    await checkbox.click();
    await expect(checkbox).toBeChecked();
    const toolbar = page.getByRole("toolbar", { name: "1 selected" });
    for (const action of ["Send", "Paid", "Print", "Tags", "More actions", "Clear selection"]) {
      await expect(toolbar.getByRole("button", { name: action })).toBeInViewport({ ratio: 1 });
    }
    await toolbar.getByRole("button", { name: "More actions" }).click();
    await expect(page.getByRole("menuitem", { name: "Export" })).toBeVisible();
    await page.keyboard.press("Escape");
    await toolbar.getByRole("button", { name: "Clear selection" }).click();
    await expect(checkbox).not.toBeChecked();
    await page.getByRole("button", { name: `More actions for ${invoice.number}` }).click();
    await expect(page.getByRole("menu")).toBeVisible();
    await page.keyboard.press("Escape");
    await page.getByRole("link", { name: invoice.number!, exact: true }).click();
    await expect(page).toHaveURL(new RegExp(`/invoices/${invoice.id}$`));
  });

  test("returning from an invoice keeps the search and active status", async ({
    page,
    request,
  }) => {
    const subject = await createContact(request);
    const invoice = await createInvoice(request, { contact_id: subject.id });
    await page.goto("/invoices?filter=unpaid&q=" + encodeURIComponent(invoice.number!));
    const list = page.url();
    await page.getByRole("link", { name: invoice.number!, exact: true }).click();
    await expect(page).toHaveURL(new RegExp(`/invoices/${invoice.id}$`));
    await page
      .getByRole("navigation", { name: "You are here" })
      .getByRole("link", { name: /^Invoices/ })
      .click();
    await expect(page).toHaveURL(list);
    await expect(page.getByRole("searchbox")).toHaveValue(invoice.number!);
  });

  test("a document opened from global search returns to those results", async ({
    page,
    request,
  }) => {
    const contact = await createContact(request);
    const invoice = await createInvoice(request, { contact_id: contact.id });
    await page.goto("/search?q=" + encodeURIComponent(invoice.number!));
    const results = page.url();
    await page.getByRole("link", { name: invoice.number!, exact: true }).click();
    await expect(page).toHaveURL(new RegExp(`/invoices/${invoice.id}$`));
    await page
      .getByRole("navigation", { name: "You are here" })
      .getByRole("link", { name: /Search/ })
      .click();
    await expect(page).toHaveURL(results);
  });

  test("expand inventory without leaving invoices and open the price list", async ({ page }) => {
    await page.goto("/invoices");
    const menu = page.getByRole("navigation", { name: "Main navigation" });
    const toggle = menu.getByRole("button", { name: /Inventory/ });
    await toggle.click();
    await expect(toggle).toHaveAttribute("aria-expanded", "true");
    await expect(page).toHaveURL(/\/invoices$/);
    const priceList = menu.getByRole("link", { name: "Price list", exact: true });
    await priceList.click();
    await expect(page).toHaveURL(/\/inventory-items\?filter=price_list$/);
    await expect(priceList).toHaveAttribute("aria-current", "page");
  });

  test("export forms keep their place under exports", async ({ page }) => {
    await page.goto("/expenses");
    const nav = page.getByRole("navigation", { name: "Main navigation" });
    await nav.getByRole("button", { name: /Exports/ }).click();
    for (const [label, kind] of [
      ["Export expenses", "expenses"],
      ["Export invoices", "invoices"],
      ["Export recurring invoices", "recurring"],
    ] as const) {
      await nav.getByRole("link", { name: label, exact: true }).click();
      await expect(page).toHaveURL(`/exports/create?kind=${kind}`);
      await expect(nav.locator('[aria-current="page"]')).toHaveText(label);
      await expect(
        page
          .getByRole("navigation", { name: "You are here" })
          .getByRole("link", { name: "Exports" }),
      ).toHaveAttribute("href", "/exports");
    }
  });

  test("inventory locations follow the chosen view and browser history", async ({ page }) => {
    await page.goto("/inventory-imports/create");
    const nav = page.getByRole("navigation", { name: "Main navigation" });
    const selection = nav.locator('[aria-current="page"]');
    await expect(selection).toHaveText("Import");
    await nav.getByRole("link", { name: "Stocktake", exact: true }).click();
    await expect(selection).toHaveText("Stocktake");
    await nav.getByRole("link", { name: "Export", exact: true }).click();
    await expect(selection).toHaveText("Export");
    await page.goBack();
    await expect(selection).toHaveText("Stocktake");
    await expect(page.getByRole("navigation", { name: "You are here" })).toContainText("Stocktake");

    await page.goto("/inventory-imports/create#stocktake");
    await expect(selection).toHaveText("Stocktake");
    await page.goto("/inventory-imports/create#export");
    await expect(selection).toHaveText("Export");
    await expect(page.locator("main #export")).toBeVisible();
  });

  test("a direct edit link names both its record and its collection on a phone", async ({
    page,
    request,
  }) => {
    const contact = await createContact(request);
    const invoice = await createInvoice(request, { contact_id: contact.id });
    await page.setViewportSize({ width: 375, height: 812 });
    await page.goto(`/invoices/${invoice.id}/edit`);
    const path = page.getByRole("navigation", { name: "You are here" });
    const invoices = path.getByRole("link", { name: "Invoices" });
    await expect(invoices).toBeVisible();
    await expect(invoices).toHaveAttribute("href", "/invoices");
    await path.getByRole("link", { name: invoice.number!, exact: true }).click();
    await expect(page).toHaveURL(new RegExp(`/invoices/${invoice.id}$`));
  });

  test("the launcher distinguishes contact and inventory imports", async ({ page }) => {
    await open(page);
    await page.keyboard.press("ControlOrMeta+k");
    const palette = page.getByRole("dialog", { name: "Launcher" });
    await palette.getByRole("combobox").fill("import");
    await expect(palette.getByRole("option", { name: /Import.*Contacts/ })).toBeVisible();
    await palette.getByRole("option", { name: /Import.*Inventory/ }).click();
    await expect(page).toHaveURL(/\/inventory-imports\/create$/);
  });

  test("the launcher finds an invoice by its number", async ({ page, request }) => {
    const subject = await createContact(request);
    const invoice = await createInvoice(request, { contact_id: subject.id });
    await open(page);

    await page.keyboard.press("ControlOrMeta+k");
    const palette = page.getByRole("dialog", { name: "Launcher" });
    await palette.getByRole("combobox").fill(invoice.number!);
    await palette.getByRole("option", { name: new RegExp(`^${invoice.number} · `) }).click();

    await expect(page).toHaveURL(new RegExp(`/invoices/${invoice.id}$`));
  });

  test("the launcher searches invoices for the typed text", async ({ page }) => {
    const text = "konzultace";
    await open(page);

    await page.keyboard.press("ControlOrMeta+k");
    const palette = page.getByRole("dialog", { name: "Launcher" });
    await palette.getByRole("combobox").pressSequentially(text);
    await expect(palette.getByRole("option", { name: `All results for “${text}”` })).toBeVisible();
    await palette.getByRole("option", { name: `Search invoices for “${text}”` }).click();

    await expect(page).toHaveURL(`/invoices?q=${text}`);
  });

  test("two-key shortcuts navigate and create", async ({ page }) => {
    await open(page);

    await page.keyboard.press("j");
    await page.keyboard.press("f");
    await expect(page).toHaveURL(/\/invoices$/);

    await page.keyboard.press("x");
    await page.keyboard.press("k");
    await expect(page).toHaveURL(/\/contacts\/create$/);
  });

  test("hints follow the prefix and a completed sequence wins over create", async ({ page }) => {
    await open(page);
    const hints = page.getByRole("status", { name: "Keyboard shortcuts" });
    await page.keyboard.press("x");
    await expect(hints).toContainText("New invoice");
    await page.keyboard.press("Escape");
    await expect(hints).toBeHidden();
    await page.keyboard.press("j");
    await expect(hints).toContainText("Expenses");
    await page.keyboard.press("n");
    await expect(page).toHaveURL(/\/expenses$/);
    await expect(hints).toBeHidden();
    await page.keyboard.press("j");
    await expect(hints).toBeVisible();
    await expect(hints).toBeHidden();
    await page.keyboard.press("n");
    await expect(page).toHaveURL(/\/expenses\/create$/);
  });

  test("list search ignores typing and leaves shortcuts to the open dialog", async ({ page }) => {
    await open(page, "/invoices");
    const search = page.getByRole("searchbox");
    await page.keyboard.press("/");
    await expect(search).toBeFocused();
    await page.keyboard.type("j/n");
    await expect(search).toHaveValue("j/n");
    await page.keyboard.press("ControlOrMeta+k");
    const launcher = page.getByRole("dialog", { name: "Launcher" });
    await expect(launcher).toBeVisible();
    await page.keyboard.press("ControlOrMeta+k");
    await expect(launcher).toBeHidden();
  });

  test("non-Latin keys navigate by position and menu letters stay local", async ({ page }) => {
    await open(page);
    const press = (key: string, code: string) =>
      page.locator("body").dispatchEvent("keydown", { key, code, bubbles: true });
    await press("о", "KeyJ");
    await press("а", "KeyF");
    await expect(page).toHaveURL(/\/invoices$/);
    await page.getByRole("button", { name: "Quick create" }).click();
    await expect(page.getByRole("menu")).toBeVisible();
    await page.keyboard.press("k");
    await expect(page).toHaveURL(/\/contacts\/create$/);
  });

  test("expense creation uses X then N globally and E inside the create menu", async ({ page }) => {
    await open(page);
    await page.keyboard.press("x");
    await page.keyboard.press("n");
    await expect(page).toHaveURL(/\/expenses\/create$/);
    await open(page);
    await page.getByRole("button", { name: "Quick create" }).click();
    const menu = page.getByRole("menu");
    await expect(menu.getByRole("menuitem", { name: /New expense/ }).locator("kbd")).toHaveText(
      "E",
    );
    await page.keyboard.press("e");
    await expect(page).toHaveURL(/\/expenses\/create$/);
  });

  test("shortcuts stay quiet while typing", async ({ page }) => {
    await page.goto("/invoices");
    const search = page.getByRole("searchbox");
    await search.click();

    await page.keyboard.type("jk");

    await expect(page).toHaveURL(/\/invoices/);
    await expect(search).toHaveValue("jk");
  });

  for (const key of ["Shift+?", "ControlOrMeta+k"]) {
    test(`the dialog opened by ${key} fades out without flashing`, async ({ page }) => {
      await open(page);
      await page.keyboard.press(key);
      const dialog = page.getByRole("dialog");
      await expect(dialog).toBeVisible();
      const samples = await dialog.evaluateHandle(async (popup) => {
        const backdrop = document.querySelector('[data-slot="dialog-overlay"]')!;
        const surfaces = [popup, backdrop];
        await Promise.all(surfaces.flatMap((el) => el.getAnimations().map((a) => a.finished)));
        const frames: number[][] = [];
        const record = () => {
          frames.push(
            surfaces.map((el) => (el.isConnected ? Number(getComputedStyle(el).opacity) : 0)),
          );
          if (popup.isConnected) requestAnimationFrame(record);
        };
        record();
        return frames;
      });
      await page.keyboard.press("Escape");
      await dialog.waitFor({ state: "detached" });
      const frames = await samples.jsonValue();
      expect(frames[0]).toEqual([1, 1]);
      for (const [panel, backdrop] of frames) {
        expect(panel).toBeCloseTo(backdrop!, 2);
      }
      for (let i = 1; i < frames.length; i++) {
        for (const layer of [0, 1]) {
          expect(frames[i]![layer]!).toBeLessThanOrEqual(frames[i - 1]![layer]! + 0.01);
        }
      }
    });
  }

  test("reduced motion closes the launcher immediately and restores shortcuts", async ({
    page,
  }) => {
    await page.emulateMedia({ reducedMotion: "reduce" });
    await open(page);
    await page.keyboard.press("ControlOrMeta+k");
    const dialog = page.getByRole("dialog");
    await expect(dialog).toBeVisible();
    await expect(dialog).toHaveCSS("transition-property", "none");
    await dialog.getByRole("button", { name: "Close", exact: true }).click();
    await dialog.waitFor({ state: "detached" });
    await page.keyboard.press("Shift+?");
    await expect(page.getByRole("dialog", { name: "Keyboard shortcuts" })).toBeVisible();
  });

  test("Shift+? lists the shortcuts", async ({ page }) => {
    await open(page);

    await page.keyboard.press("Shift+?");

    const help = page.getByRole("dialog", { name: "Keyboard shortcuts" });
    await expect(help).toBeVisible();
    await expect(help.getByRole("option", { name: /New invoice/ })).toBeVisible();
    await expect(help.getByText("Launcher")).toBeVisible();
    await expect(help.getByText("New deal")).toHaveCount(0);
    const search = help.getByRole("combobox");
    await expect(search).toBeFocused();
    await help.evaluate((dialog) =>
      Promise.all(dialog.getAnimations().map((animation) => animation.finished)),
    );
    const top = (await search.boundingBox())!.y;
    await search.fill("j n");
    await expect(help.getByRole("option")).toHaveCount(1);
    await expect(help.getByRole("option")).toContainText("Expenses");
    expect((await search.boundingBox())!.y).toBeCloseTo(top, 0);
    await search.fill("new template");
    await expect(help.getByRole("option")).toHaveCount(1);
    await search.press("Enter");
    await expect(page).toHaveURL(/\/generators\/create$/);
    await expect(help).toBeHidden();
  });

  test("the launcher replaces the shortcut guide without stacking dialogs", async ({ page }) => {
    await open(page);
    await page.keyboard.press("Shift+?");
    const guide = page.getByRole("dialog", { name: "Keyboard shortcuts" });
    await expect(guide.getByRole("combobox")).toBeFocused();
    await page.keyboard.press("ControlOrMeta+k");
    await expect(page.getByRole("dialog", { name: "Launcher" })).toBeVisible();
    await expect(page.locator('[role="dialog"]')).toHaveCount(1);
    await page.keyboard.press("Escape");
    await expect(page.getByRole("dialog")).toHaveCount(0);
  });

  test("shortcuts fit the phone and open the chosen destination", async ({ page }) => {
    await page.setViewportSize({ width: 375, height: 710 });
    await page.goto("/dashboard");
    await expect(page.getByRole("button", { name: "Menu", exact: true })).toBeVisible();
    await page.getByRole("button", { name: "Search", exact: true }).click();
    const launcher = page.getByRole("dialog", { name: "Launcher" });
    await launcher.getByRole("button", { name: /Keyboard shortcuts/ }).click();
    const help = page.getByRole("dialog", { name: "Keyboard shortcuts" });
    await expect(help).toBeVisible();
    await expect(launcher).toHaveCount(0);
    expect(await help.evaluate((el) => el.scrollWidth <= el.clientWidth)).toBe(true);
    await help.getByRole("option", { name: /All contacts/ }).click();
    await expect(page).toHaveURL(/\/contacts$/);
  });
});

test.describe("per-user chrome", () => {
  test.describe.configure({ mode: "serial" });
  let api: APIRequestContext;

  test.beforeAll(async () => {
    ({ request: api } = await createAccount("Chrome"));
  });
  test.afterAll(() => api?.dispose());

  const signIn = async (context: BrowserContext) => {
    await context.clearCookies();
    await context.addCookies((await api.storageState()).cookies);
  };

  test("shows every available section in the owner’s sidebar", async ({ page, context }) => {
    await signIn(context);
    await page.goto("/dashboard");
    const nav = page.getByRole("navigation", { name: "Main navigation" });

    for (const name of ["Invoices", "Expenses", "Deals", "Inventory", "Contacts", "Reports"]) {
      await expect(nav.getByRole("link", { name })).toBeVisible();
    }
  });

  test("keeps the chosen app theme across reloads", async ({ page, context }) => {
    await signIn(context);
    await page.goto("/settings/interface");

    await page.getByRole("radio", { name: "Dark" }).click();
    await page.getByRole("button", { name: "Save" }).click();
    await expect(page.locator("html")).toHaveClass(/dark/);
    await expect(page.getByText("The preferences were saved.")).toBeVisible();
    await page.evaluate(() => localStorage.clear());
    await page.reload();
    await expect(page.locator("html")).toHaveClass(/dark/);
    await expect(page.getByRole("radio", { name: "Dark" })).toHaveAttribute("aria-checked", "true");
    await page.getByRole("radio", { name: "Automatic" }).click();
    await page.getByRole("button", { name: "Save" }).click();
    await expect(page.getByRole("radio", { name: "Automatic" })).toHaveAttribute(
      "aria-checked",
      "true",
    );
  });
});
