import { createBankAccount } from "../fixtures/bank";
import { TEST_USER } from "../fixtures/user";
import { app } from "../fixtures/app";
import { ACCOUNT_PASSWORD, newSession, signIn, createAccount, pageFor } from "../fixtures/accounts";
import { chooseLanguage } from "../fixtures/settings";
import { expect, test } from "../fixtures/test";
import { createContact } from "../fixtures/contacts";
import { createInvoice } from "../fixtures/invoices";

test("settings keep the filtered invoice list, its selection and expanded menu in place", async ({
  page,
  request,
}) => {
  const contact = await createContact(request);
  const invoice = await createInvoice(request, { contact_id: contact.id });
  const path = "/invoices?q=" + encodeURIComponent(invoice.number!);
  await page.setViewportSize({ width: 1400, height: 680 });
  await page.goto(path);
  const selected = page.getByRole("checkbox", {
    name: `Select ${invoice.number} for a bulk action`,
  });
  await selected.click();
  const menu = page.getByRole("navigation", { name: "Main navigation" });
  const stock = menu.getByRole("button", { name: /Inventory/ });
  await stock.click();
  const sidebar = page.locator("aside.paper-index");
  const original = await sidebar.innerText();
  const row = page.locator(`main a[href="/invoices/${invoice.id}"]`).first();
  await expect(row).toBeVisible();
  const before = await row.boundingBox();
  await page.getByRole("link", { name: "Settings", exact: true }).click();
  await expect(page).toHaveURL(/\/settings$/);
  await expect(row).toBeAttached();
  expect(await row.evaluate((link) => !!link.closest("[inert]"))).toBe(true);
  expect(await row.boundingBox()).toEqual(before);
  expect(await sidebar.innerText()).toBe(original);
  await page.getByRole("link", { name: "Bank accounts & matching" }).click();
  await expect(page).toHaveURL(/\/bank-accounts$/);
  expect(await sidebar.innerText()).toBe(original);
  expect(await row.boundingBox()).toEqual(before);
  await page.keyboard.press("Escape");
  await expect(page).toHaveURL(path);
  await expect(selected).toBeChecked();
  await expect(stock).toHaveAttribute("aria-expanded", "true");
});

test("settings leave the contact draft and scroll position intact", async ({ page }) => {
  await page.setViewportSize({ width: 1400, height: 620 });
  await page.goto("/contacts/create");
  const name = page.locator("#s-name");
  await name.fill("Studio pod mostem");
  const scroll = await page.evaluate(() => {
    window.scrollTo(0, document.documentElement.scrollHeight);
    return window.scrollY;
  });
  expect(scroll).toBeGreaterThan(0);
  const top = () => name.evaluate((input) => input.getBoundingClientRect().top);
  const initial = await top();
  await page.getByRole("link", { name: "Settings", exact: true }).click();
  await page.getByRole("link", { name: "Billing details", exact: true }).click();
  await expect(page).toHaveURL(/\/settings\/company$/);
  await expect(name).toHaveValue("Studio pod mostem");
  expect(await top()).toBe(initial);
  await page.getByRole("button", { name: "Close", exact: true }).click();
  await expect(page).toHaveURL(/\/contacts\/create$/);
  await expect(name).toHaveValue("Studio pod mostem");
  await expect.poll(() => page.evaluate(() => window.scrollY)).toBe(scroll);
  await page.goBack();
  await expect(page).toHaveURL(/\/settings\/company$/);
  await expect(page.getByRole("dialog")).toBeVisible();
  expect(await top()).toBe(initial);
  await page.goBack();
  await expect(page).toHaveURL(/\/settings$/);
  await page.goBack();
  await expect(page).toHaveURL(/\/contacts\/create$/);
  await expect(name).toHaveValue("Studio pod mostem");
  await expect.poll(() => page.evaluate(() => window.scrollY)).toBe(scroll);
});

test("returning from settings keeps the dashboard in place while panels refresh", async ({
  page,
}) => {
  await page.setViewportSize({ width: 1400, height: 610 });
  await page.goto("/dashboard");
  const dashboard = page.locator("#app main");
  await expect(dashboard.getByText("Latest invoices", { exact: true })).toBeVisible();
  const loading = dashboard.locator('[data-slot="skeleton"]');
  await expect(loading).toHaveCount(0);
  const panels = await dashboard.innerText();
  const scroll = await page.evaluate(() => {
    window.scrollTo(0, document.documentElement.scrollHeight);
    return window.scrollY;
  });
  expect(scroll).toBeGreaterThan(0);
  await page.getByRole("link", { name: "Settings", exact: true }).click();
  await expect(page).toHaveURL(/\/settings$/);
  expect(await dashboard.innerText()).toBe(panels);
  await page.keyboard.press("Escape");
  await expect(page).toHaveURL(/\/dashboard$/);
  await expect(loading).toHaveCount(0);
  await expect.poll(() => page.evaluate(() => window.scrollY)).toBe(scroll);
});

test("settings from the phone menu dismiss the drawer and keep the stocktake view", async ({
  page,
}) => {
  await page.setViewportSize({ width: 375, height: 755 });
  const path = "/inventory-imports/create#stocktake";
  await page.goto(path);
  const stocktake = page.locator("#stocktake-date");
  await expect(stocktake).toBeVisible();
  await page.getByRole("button", { name: "Menu", exact: true }).click();
  const drawer = page.getByRole("dialog", { name: "Menu" });
  await drawer.getByRole("link", { name: "Settings", exact: true }).click();
  await expect(page).toHaveURL(/\/settings$/);
  await expect(page.locator('[role="dialog"]')).toHaveCount(1);
  await expect(stocktake).toBeAttached();
  await page.keyboard.press("Escape");
  await expect(page).toHaveURL(path);
  await expect(page.getByRole("dialog")).toHaveCount(0);
  await expect(stocktake).toBeVisible();
});

test("company settings and the profile share a window and return to the same list", async ({
  page,
}) => {
  await page.setViewportSize({ width: 1400, height: 910 });
  await page.goto("/invoices?q=invoice");
  await page.getByRole("link", { name: "Settings", exact: true }).click();
  await expect(page).toHaveURL(/\/settings$/);
  const directory = page.getByRole("navigation", { name: "Company settings" });
  await expect(directory.getByRole("link")).toHaveCount(20);
  await expect(directory.locator("nav, [aria-expanded], [role=tab], button")).toHaveCount(0);
  for (const path of [
    "/settings/reports",
    "/settings/vat-filing-profile",
    "/settings/smtp/edit",
    "/settings/emails/edit",
    "/settings/appearance?tab=options",
    "/settings/exchange-rates",
    "/settings/taxes?tab=deductions",
  ]) {
    await expect(directory.locator(`a[href="${path}"]`)).toBeVisible();
  }
  const search = page.getByRole("searchbox");
  await expect(directory.locator('a[href^="/settings/user"]')).toHaveCount(0);
  await search.fill("mortgage");
  await expect(directory.getByRole("link")).toHaveAttribute(
    "href",
    "/settings/taxes?tab=deductions",
  );
  await search.fill("due currency");
  await expect(directory.getByRole("link")).toHaveCount(1);
  await search.press("Enter");
  await expect(page).toHaveURL(/\/settings\/documents$/);
  await page.keyboard.press("ControlOrMeta+k");
  await expect(search).toBeFocused();
  await search.fill("qr pdf");
  await search.press("ArrowDown");
  await expect(directory.getByRole("link", { name: /QR codes/ })).toBeFocused();
  await page.keyboard.press("Enter");
  await expect(page).toHaveURL(/\/appearance\?tab=options$/);
  const personal = page.getByRole("navigation", { name: "My profile" });
  await expect(personal.getByRole("link")).toHaveCount(9);
  for (const path of [
    "/settings/user/api-credentials",
    "/settings/user/connected-apps",
    "/settings/user/two-factor",
    "/settings/accounts",
    "/settings/interface",
    "/settings/notifications",
  ]) {
    await expect(personal.locator(`a[href="${path}"]`)).toBeVisible();
  }
  await expect(personal.locator('a[href="/settings/company"]')).toHaveCount(0);
  await search.fill("password");
  await expect(personal.getByRole("link").first()).toHaveAttribute("href", "/settings/user");
  await search.press("Enter");
  await expect(page).toHaveURL(/\/user$/);
  await page.keyboard.press("ControlOrMeta+k");
  await expect(page).toHaveURL(/\/user$/);
  await expect(search).toBeFocused();
  await page.getByRole("button", { name: "Close", exact: true }).click();
  await expect(page).toHaveURL(/\/invoices\?q=invoice$/);
});

test("direct settings links keep the dashboard behind the dialog across reloads", async ({
  browser,
}) => {
  const account = await createAccount("Přehled");
  const page = await pageFor(browser, account);
  try {
    const contact = await createContact(account.request);
    const issue = () => createInvoice(account.request, { contact_id: contact.id });
    const first = await issue();
    await page.setViewportSize({ width: 1440, height: 900 });
    await page.goto("/settings");
    const background = page.locator("[inert] main");
    const invoice = (id: number) => background.locator(`a[href="/invoices/${id}"]`).first();
    await expect(invoice(first.id)).toBeVisible();
    await expect(background.locator('[data-slot="skeleton"]')).toHaveCount(0);
    await expect(page.getByRole("dialog").locator('nav a:not([href^="/settings/"])')).toHaveCount(
      0,
    );
    const second = await issue();
    await page.getByRole("link", { name: "Active sessions" }).click();
    await expect(page).toHaveURL(/\/settings\/user\/sessions$/);
    await expect(invoice(first.id)).toBeVisible();
    await expect(invoice(second.id)).toHaveCount(0);
    const pending = Promise.withResolvers<void>();
    const resume = Promise.withResolvers<void>();
    await page.route("**/settings/user/sessions", async (route) => {
      if (route.request().headers()["x-inertia-partial-data"]?.includes("workspaceDashboard")) {
        pending.resolve();
        await resume.promise;
      }
      await route.continue();
    });
    try {
      await page.reload();
      await pending.promise;
      await page.getByRole("link", { name: "Billing details", exact: true }).click();
      await expect(page).toHaveURL(/\/settings\/company$/);
      await expect(invoice(second.id)).toBeVisible();
    } finally {
      resume.resolve();
    }
    await expect(background.locator('[data-slot="skeleton"]')).toHaveCount(0);
    await page.keyboard.press("Escape");
    await expect(page).toHaveURL(/\/dashboard$/);
    await expect(background).toHaveCount(0);
    await expect(page.getByRole("main")).toBeVisible();
  } finally {
    await page.context().close();
    await account.request.dispose();
  }
});

test("the settings search keeps focus while the chosen page loads", async ({ page }) => {
  await page.goto("/settings/user");
  const search = page.getByRole("searchbox", { name: "Search settings" });
  await expect(search).toBeVisible();
  const pending = Promise.withResolvers<void>();
  const resume = Promise.withResolvers<void>();
  await page.route("**/settings/user/sessions", async (route) => {
    pending.resolve();
    await resume.promise;
    await route.continue();
  });
  await page.getByRole("link", { name: "Active sessions" }).click();
  await pending.promise;
  await page.keyboard.press("ControlOrMeta+k");
  await expect(search).toBeFocused();
  const finished = await page.evaluateHandle(() => ({
    settled: new Promise<void>((done) =>
      document.addEventListener(
        "inertia:finish",
        () => requestAnimationFrame(() => setTimeout(done)),
        { once: true },
      ),
    ),
  }));
  resume.resolve();
  await finished.evaluate(({ settled }) => settled);
  await expect(page).toHaveURL(/\/settings\/user\/sessions$/);
  await expect(search).toBeFocused();
});

test("mobile changes can be undone and the directory closes to the dashboard", async ({ page }) => {
  await page.setViewportSize({ width: 375, height: 720 });
  await page.goto("/settings/documents");
  const due = page.getByLabel("Due date", { exact: true });
  const start = await due.inputValue();
  const save = page.getByRole("button", { name: "Save", exact: true });
  await expect(save).toHaveCount(0);
  await due.selectOption("custom");
  const days = page.getByRole("spinbutton", { name: "Custom due date in days" });
  await days.fill("23");
  await expect(page.getByRole("button", { name: "Save" })).toBeInViewport();
  await expect(days).toHaveValue("23");
  await page.getByRole("button", { name: "Undo changes" }).click();
  await expect(due).toHaveValue(start);
  await expect(save).toHaveCount(0);
  await expect(page.getByText("Unsaved changes", { exact: true })).toHaveCount(0);
  await page.getByRole("button", { name: "Settings" }).click();
  const search = page.getByRole("searchbox");
  await search.fill("qxy123");
  await expect(page.getByText("No matching settings")).toBeVisible();
  await page.keyboard.press("Escape");
  await expect(search).toHaveValue("");
  await search.fill("SMTP");
  await expect(page.getByRole("link", { name: /Custom SMTP/ })).toBeVisible();
  await expect(page).toHaveURL(/\/settings\/documents$/);
  await page.getByRole("button", { name: "Close", exact: true }).click();
  await page.getByRole("button", { name: "Menu", exact: true }).click();
  await page.getByRole("link", { name: "Settings" }).click();
  await expect(page.getByRole("dialog")).toHaveCount(1);
  await search.fill("active sessions");
  await search.press("Enter");
  await expect(page).toHaveURL(/\/user\/sessions$/);
  await page.getByRole("button", { name: "Settings" }).click();
  const sessions = page.getByRole("link", { name: "Active sessions", exact: true });
  await expect(sessions).toBeFocused();
  await expect(sessions).toBeInViewport();
  await page.getByRole("button", { name: "Close", exact: true }).click();
  await expect(page).toHaveURL(/\/dashboard$/);
});

test("personal exports keep their language across browsers and companies", async ({ browser }) => {
  const account = await createAccount("Language", { country: "DE" });
  const page = await pageFor(browser, account);
  try {
    await page.goto("/settings/interface");
    await page
      .getByLabel("Notifications and exports", { exact: true })
      .getByText("English")
      .click();
    await page.getByLabel("Interface language", { exact: true }).selectOption("cs");
    await page.getByRole("button", { name: "Save" }).click();
    await expect(page.getByRole("heading", { name: "Vzhled a jazyk aplikace" })).toBeVisible();
    const sheet = async () =>
      (await account.request.get("/reports/sheet?year=2026")).headers()["content-disposition"];
    expect(await sheet()).toContain("statistics-2026");
    await app(account.request).expectOk("POST", "/settings/accounts", {
      country: "US",
      name: "Other company",
    });
    expect(await sheet()).toContain("statistics-2026");
  } finally {
    await page.context().close();
    await account.request.dispose();
  }
});

test("the interface language follows the user to a new browser", async ({ browser }) => {
  const account = await createAccount("Language");
  const page = await pageFor(browser, account);
  await page.goto("/settings/interface");
  await page.getByLabel("Interface language", { exact: true }).selectOption("cs");
  await page.getByRole("button", { name: "Save" }).click();
  await expect(page.getByRole("heading", { name: "Vzhled a jazyk aplikace" })).toBeVisible();
  await page.reload();
  await page.getByRole("searchbox").fill("dvoufazove");
  await expect(page.getByRole("link", { name: /Dvoufázové ověření/ })).toHaveAttribute(
    "href",
    "/settings/user/two-factor",
  );
  const request = await newSession();
  await signIn(request, { email: account.email, password: ACCOUNT_PASSWORD });
  const second = await pageFor(browser, { email: account.email, request });
  await second.addInitScript(() => localStorage.setItem("language", "en"));
  await second.goto("/settings/interface");
  await expect(second.getByRole("heading", { name: "Vzhled a jazyk aplikace" })).toBeVisible();
  await expect(second.locator("html")).toHaveAttribute("lang", "cs");
  await second.goto("/dashboard");
  expect((await chooseLanguage(second, "Language s.r.o.", "English")).status()).toBe(303);
  await expect(second.locator("html")).toHaveAttribute("lang", "en");
  await page.goto("/dashboard");
  await expect(page.locator("html")).toHaveAttribute("lang", "en");
  expect((await chooseLanguage(page, "Language s.r.o.", "Čeština")).status()).toBe(303);
  await expect(page.locator("html")).toHaveAttribute("lang", "cs");
  await second.reload();
  await expect(second.locator("html")).toHaveAttribute("lang", "cs");
  await second.context().close();
  await page.context().close();
  await request.dispose();
  await account.request.dispose();
});

test("switching settings or closing asks before discarding a changed document", async ({
  page,
}) => {
  await page.goto("/settings/documents");
  await page.getByLabel("Due date", { exact: true }).selectOption("custom");
  const days = page.getByRole("spinbutton", { name: "Custom due date in days" });
  await days.fill("27");
  await page.getByRole("button", { name: "Close", exact: true }).click();
  const confirmation = page.getByRole("region", { name: "Save your changes?" });
  await confirmation.getByRole("button", { name: "Stay" }).click();
  await expect(days).toHaveValue("27");
  await page.getByRole("link", { name: "User account" }).click();
  await confirmation.getByRole("button", { name: "Stay" }).click();
  await expect(days).toHaveValue("27");
  await page.getByRole("link", { name: "User account" }).click();

  await confirmation.getByRole("button", { name: "Don’t save" }).click();
  await expect(page).toHaveURL(/\/user$/);
  await page.getByRole("link", { name: "Document defaults" }).click();
  await expect(days).not.toBeVisible();
});

test("inserts template variables at the cursor and protects edits when changing language", async ({
  page,
}) => {
  await page.goto("/settings/email-templates/estimate/edit");
  const subject = page.getByLabel("Subject");
  await subject.fill("Offer .");
  await subject.press("ArrowLeft");
  await page.getByRole("button", { name: /#expiration#/ }).click();
  await expect(subject).toHaveValue("Offer #expiration#.");
  await page.getByLabel("Template language").selectOption("en");
  await page
    .getByRole("region", { name: /Save your changes/ })
    .getByRole("button", { name: "Stay" })
    .click();
  await expect(subject).toHaveValue("Offer #expiration#.");
  await expect(page.getByLabel("Template language")).toHaveValue("cs");
  const list = page.getByRole("main").getByRole("navigation");
  const invoice = list.getByRole("link", { name: "Invoice", exact: true });
  await invoice.click();
  const question = page.getByRole("region", { name: "Save your changes?" });
  await expect(page.getByRole("dialog")).toHaveCount(1);
  await question.getByRole("button", { name: "Don’t save" }).click();
  await expect(invoice).toHaveAttribute("aria-current", "page");
  await expect(subject).not.toHaveValue("Offer #expiration#.");
  await list.locator('a[href$="/estimate/edit"]').click();
  await expect(subject).not.toHaveValue("Offer #expiration#.");
  await expect(page).toHaveURL(/email-templates\/estimate\/edit$/);
});

test("saving while leaving persists edits and returns to the chosen destination", async ({
  browser,
}) => {
  const account = await createAccount("Settings");
  const page = await pageFor(browser, account);
  try {
    await page.setViewportSize({ width: 1400, height: 910 });
    await page.goto("/settings");
    const sheet = page.getByRole("dialog");
    const frame = () =>
      sheet.evaluate((el) => {
        const node = el as HTMLElement;
        return [node.offsetWidth, node.offsetHeight, node.offsetLeft, node.offsetTop];
      });
    const bounds = await frame();
    await page.getByRole("link", { name: "Document defaults" }).click();
    const due = page.getByLabel("Due date", { exact: true });
    const original = await due.inputValue();
    const changed = original === "10" ? "7" : "10";
    await due.selectOption(changed);
    expect(await frame()).toEqual(bounds);
    await page.getByRole("link", { name: "User account" }).click();
    const prompt = page.getByRole("region", { name: "Save your changes?" });
    await prompt.getByRole("button", { name: "Save", exact: true }).click();
    await expect(page).toHaveURL(/\/user$/);
    await page.getByRole("link", { name: "Document defaults" }).click();
    await expect(due).toHaveValue(changed);
    await due.selectOption(original);
    await page.keyboard.press("Escape");
    await prompt.getByRole("button", { name: "Save", exact: true }).click();
    await expect(page).toHaveURL(/\/dashboard$/);
    await page.goto("/settings/documents");
    await expect(due).toHaveValue(original);
  } finally {
    await page.context().close();
    await account.request.dispose();
  }
});

test("an invalid change keeps the editor open", async ({ page }) => {
  await page.goto("/settings/documents");
  await page.getByLabel("Due date", { exact: true }).selectOption("custom");
  const days = page.getByRole("spinbutton", { name: "Custom due date in days" });
  await days.fill("700");
  await page.getByRole("button", { name: "Close", exact: true }).click();
  await page
    .getByRole("region", { name: /Save your changes/ })
    .getByRole("button", { name: "Save", exact: true })
    .click();
  await expect(days).toBeFocused();
  await expect(days).toHaveValue("700");
  await expect(page).toHaveURL(/\/settings\/documents$/);
});

test("browser history asks before leaving a changed setting", async ({ page }) => {
  await page.goto("/settings");
  await page.getByRole("link", { name: "Document defaults" }).click();
  const due = page.getByLabel("Due date", { exact: true });
  const original = await due.inputValue();
  const changed = original === "7" ? "10" : "7";
  await due.selectOption(changed);
  await page.evaluate(() => history.back());
  const prompt = page.getByRole("region", { name: "Save your changes?" });
  await prompt.getByRole("button", { name: "Stay" }).click();
  await expect(due).toHaveValue(changed);
  await page.evaluate(() => history.back());
  await prompt.getByRole("button", { name: "Don’t save" }).click();
  await expect(page).toHaveURL(/\/settings$/);
  await page.getByRole("link", { name: "Document defaults" }).click();
  await expect(due).toHaveValue(original);
});

test("record selectors stay in place while adding, editing and discarding", async ({
  page,
  request,
}) => {
  await createBankAccount(request, { name: "Provozní účet", currency: "CZK" });
  for (const [path, action, field] of [
    ["/settings/number-series", "New number series", "#ns-prefix"],
    ["/settings/members", "Invite user", "#member-email"],
    ["/settings/bank-accounts", "Add bank account", "#ba-name"],
    ["/settings/accounts", "Add another account", "#account-name"],
  ] as const) {
    await page.setViewportSize({ width: 375, height: 710 });
    await page.goto(path);
    const list = page.getByRole("main").getByRole("navigation");
    const trigger = page.getByRole("button", { name: action, exact: true });
    await expect(trigger).toBeVisible();
    const before = await list.boundingBox();
    await trigger.click();
    if (path === "/settings/bank-accounts") {
      await page.getByRole("textbox", { name: "Password" }).fill(TEST_USER.password);
      await page.getByRole("button", { name: "Confirm password" }).click();
    }
    const input = page.locator(field);
    await input.fill("ABC");
    await expect(input).toBeInViewport();
    await expect(list).toBeInViewport();
    expect((await list.boundingBox())?.y).toBeCloseTo(before!.y, 0);
    const surfaces = page.locator('[role="dialog"],[role="alertdialog"]');
    await expect(surfaces).toHaveCount(1);
    await page.keyboard.press("ControlOrMeta+k");
    await expect(page.getByRole("searchbox", { name: "Search settings" })).toBeFocused();
    await page.getByRole("link", { name: "User account" }).click();
    const prompt = page.getByRole("region", { name: "Save your changes?" });
    await expect(prompt).toBeInViewport();
    await expect(surfaces).toHaveCount(1);
    await expect(prompt.getByRole("button", { name: "Stay" })).toBeFocused();
    await page.keyboard.press("Escape");
    await expect(input).toHaveValue("ABC");
    await expect(input).toBeFocused();
    await page.keyboard.press("Escape");
    await prompt.getByRole("button", { name: "Don’t save" }).click();
    await expect(trigger).toBeFocused();
    await expect(trigger).not.toHaveAttribute("aria-pressed", "true");
    await expect(page).toHaveURL(new RegExp(path + "$"));
  }
});

test("switching series asks once and changes only the detail pane", async ({ page }) => {
  await page.goto("/settings/number-series");
  const rail = page.getByRole("main").getByRole("navigation");
  const invoices = rail.getByRole("button", { name: /^Invoices/ }).first();
  const estimates = rail.getByRole("button", { name: /^Estimates/ }).first();
  await invoices.click();
  const input = page.getByLabel("Prefix");
  const previous = await input.inputValue();
  await input.fill("XYZ");
  await estimates.click();
  const question = page.getByRole("region", { name: "Save your changes?" });
  await question.getByRole("button", { name: "Stay" }).click();
  await expect(input).toHaveValue("XYZ");
  await expect(invoices).toHaveAttribute("aria-pressed", "true");
  await estimates.click();
  await question.getByRole("button", { name: "Don’t save" }).click();
  await expect(estimates).toHaveAttribute("aria-pressed", "true");
  await invoices.click();
  await expect(input).toHaveValue(previous);
});

test("the number series editor keeps changes until its own confirmation is answered", async ({
  page,
}) => {
  await page.goto("/settings/number-series");
  await page.getByRole("button", { name: "New number series" }).first().click();
  const prefix = page.getByLabel("Prefix");
  await prefix.fill("ABC");
  await page.keyboard.press("Escape");
  const prompt = page.getByRole("region", { name: "Save your changes?" });
  await prompt.getByRole("button", { name: "Stay" }).click();
  await expect(prefix).toHaveValue("ABC");
  await page.keyboard.press("Escape");
  await prompt.getByRole("button", { name: "Don’t save" }).click();
  await expect(prefix).not.toHaveValue("ABC");
  await expect(page.getByRole("navigation", { name: "Company settings" })).toBeVisible();
});

test("pages through devices and keeps this session when removing the others", async ({
  browser,
}) => {
  const account = await createAccount("Sign-in");
  const page = await pageFor(browser, account);
  try {
    for (let i = 0; i < 7; i++) {
      const client = await newSession();
      const login = await signIn(client, { email: account.email, password: ACCOUNT_PASSWORD });
      await client.dispose();
      expect(login.location).toMatch(/\/dashboard$/);
    }
    await page.goto("/settings/user/sessions");
    const devices = page.getByRole("main").getByRole("listitem");
    await expect(devices).toHaveCount(6);
    const pager = page.getByRole("navigation", { name: "Pagination" });
    const footerGap = () =>
      pager.evaluate(
        (nav) =>
          nav.closest('[role="dialog"]')!.getBoundingClientRect().bottom -
          nav.getBoundingClientRect().bottom,
      );
    await expect(pager).toBeVisible();
    await page.setViewportSize({ width: 375, height: 720 });
    await expect(pager).toBeInViewport();
    const mobileGap = await footerGap();
    expect(mobileGap).toBeLessThan(3);
    await page.getByRole("main").evaluate((main) => {
      main.scrollTop = main.scrollHeight;
    });
    expect(await footerGap()).toBeCloseTo(mobileGap, 0);
    await page.setViewportSize({ width: 1366, height: 768 });
    const gap = await footerGap();
    expect(gap).toBeLessThan(3);
    const newer = pager.getByText("Newer", { exact: true });
    const older = pager.getByText("Older", { exact: true });
    await expect(newer).toBeDisabled();
    await pager.evaluate(async (nav) => {
      await document.fonts.ready;
      await Promise.all(
        nav
          .closest('[role="dialog"]')!
          .getAnimations()
          .map((animation) => animation.finished),
      );
    });
    const left = await newer.evaluate((el) => el.getBoundingClientRect().left);
    const right = await older.evaluate((el) => el.getBoundingClientRect().left);
    await page.getByRole("link", { name: "Older" }).click();
    await expect(devices).toHaveCount(1);
    await expect.poll(footerGap).toBeCloseTo(gap, 0);
    await expect(older).toBeDisabled();
    await expect(newer).toBeEnabled();
    expect(await newer.evaluate((el) => el.getBoundingClientRect().left)).toBeCloseTo(left, 0);
    expect(await older.evaluate((el) => el.getBoundingClientRect().left)).toBeCloseTo(right, 0);
    await expect(page.getByText("This session")).toBeVisible();
    await devices.getByRole("button", { name: "Sign out", exact: true }).click();
    await expect(devices).toHaveCount(6);
    await expect(page.getByRole("link", { name: "Older" })).toHaveCount(0);
    const others = page.getByRole("button", { name: "Sign out of other sessions" });
    const dialog = page.getByRole("dialog", { name: /Sign out of all other sessions/ });
    const password = dialog.getByLabel("Current password", { exact: true });
    const submit = dialog.getByRole("button", { name: "Sign out of other sessions" });
    await others.click();
    await password.fill(ACCOUNT_PASSWORD);
    await page.keyboard.press("Escape");
    await expect(dialog).toBeHidden();
    await expect(devices).toHaveCount(6);
    await others.click();
    await expect(password).toHaveValue("");
    await password.fill("wrong-password");
    await submit.click();
    await expect(password).toHaveAttribute("aria-invalid", "true");
    await expect(password).toHaveValue("");
    await password.fill(ACCOUNT_PASSWORD);
    await submit.click();
    await expect(page.getByText("You’re only signed in here.")).toBeVisible();
    await page.reload();
    await expect(page.getByText("This session")).toBeVisible();
  } finally {
    await page.context().close();
    await account.request.dispose();
  }
});

test("keeps a saved bank account selected when a search stops matching", async ({ browser }) => {
  const account = await createAccount("Accounts");
  const page = await pageFor(browser, account);
  try {
    await app(account.request).expectOk("POST", "/settings/user/confirm-password", {
      password: ACCOUNT_PASSWORD,
    });
    for (let i = 1; i <= 11; i++) {
      await app(account.request).expectOk("POST", "/settings/bank-accounts", {
        name: `Provoz ${i}`,
        currency: "CZK",
      });
    }
    await page.setViewportSize({ width: 375, height: 720 });
    await page.goto("/settings/bank-accounts");
    const list = page.getByRole("main").getByRole("navigation");
    const search = list.getByRole("searchbox");
    await list.getByRole("button", { name: "Next page" }).click();
    await expect(list.getByRole("listitem")).toHaveCount(1);
    await search.fill("provoz 11");
    await list.getByRole("button", { name: /^Provoz 11/ }).click();
    const name = page.getByLabel("Account name");
    await expect(name).toHaveValue("Provoz 11");
    await name.fill("Nová rezerva");
    await page.getByRole("button", { name: "Save", exact: true }).click();
    const selected = list.getByRole("button", { name: /Nová rezerva/ });
    await expect(selected).toHaveAttribute("aria-pressed", "true");
    await expect(selected).toBeInViewport();
    await expect(name).toHaveValue("Nová rezerva");
  } finally {
    await page.context().close();
    await account.request.dispose();
  }
});

test("empty settings lists offer the first action in the middle of the workspace", async ({
  browser,
}) => {
  const account = await createAccount("První záznam");
  const page = await pageFor(browser, account);
  try {
    for (const width of [1440, 375]) {
      await page.setViewportSize({ width, height: 800 });
      for (const [path, label] of [
        ["bank-accounts", "Add bank account"],
        ["tags", "New tag"],
        ["exchange-rates", "Add rate"],
        ["webhooks", "Create your first webhook"],
        ["deal-flows", "Add deal type"],
        ["user/connected-apps", "Connect"],
      ] as const) {
        await page.goto("/settings/" + path);
        const main = page.getByRole("main");
        const add = main.getByRole("button", { name: label, exact: true });
        await expect(add).toBeInViewport();
        await expect(main.getByRole("navigation")).toHaveCount(0);
        const center = await main.evaluate(
          (el) => el.getBoundingClientRect().left + el.clientWidth / 2,
        );
        expect(
          Math.abs(
            (await add.evaluate(
              (el) => el.getBoundingClientRect().left + el.getBoundingClientRect().width / 2,
            )) - center,
          ),
        ).toBeLessThan(12);
        await add.click();
        await expect(main.getByRole("navigation")).toHaveCount(0);
        if (path === "user/connected-apps") {
          await expect(main.getByText("ChatGPT", { exact: true })).toBeVisible();
        } else {
          await expect(main.locator("input:visible").first()).toBeVisible();
        }
      }
    }
  } finally {
    await page.context().close();
    await account.request.dispose();
  }
});

test("finds a tag across pages without accents or losing a draft", async ({ browser }) => {
  const account = await createAccount("Tags");
  const page = await pageFor(browser, account);
  try {
    for (let i = 1; i <= 8; i++)
      await app(account.request).expectOk("POST", "/settings/tags", {
        name: `Příjem ${i}`,
        color: "#29B973",
      });
    await page.goto("/settings/tags");
    await page.getByRole("button", { name: "New tag" }).click();
    const editor = page.getByRole("textbox", { name: "New tag" });
    await editor.fill("Později");
    await expect(page.getByRole("button", { name: /Příjem 8/ })).toHaveCount(0);
    const nextPage = page.getByRole("button", { name: "Next page" });
    const pageTop = () => nextPage.evaluate((button) => button.getBoundingClientRect().top);
    const top = await pageTop();
    expect(top).toBeGreaterThan(
      await page
        .getByRole("main")
        .getByRole("list")
        .evaluate((list) => list.getBoundingClientRect().bottom),
    );
    await nextPage.click();
    await expect.poll(pageTop).toBeCloseTo(top, 0);
    await expect(page.getByRole("button", { name: /Příjem 8/ })).toBeVisible();
    const search = page.getByRole("searchbox", { name: "Search this list" });
    await search.fill("2 prijem");
    await expect(page.getByRole("button", { name: /Příjem 2/ })).toBeVisible();
    await search.fill("nic");
    await expect(page.getByText("No matches")).toBeVisible();
    await search.clear();
    await expect(editor).toHaveValue("Později");
    await page.getByRole("button", { name: /Příjem 2/ }).click();
    await page.getByRole("button", { name: "Don’t save" }).click();
    await expect(page.getByRole("textbox", { name: "Name" })).toHaveValue("Příjem 2");
    await expect(page.locator("main").getByRole("link", { name: /invoice/ })).toHaveAttribute(
      "href",
      /invoices\?tag_id=/,
    );
    await expect(page.locator("main").getByRole("link", { name: /expense/ })).toHaveAttribute(
      "href",
      /expenses\?tag_id=/,
    );
  } finally {
    await page.context().close();
    await account.request.dispose();
  }
});

test("keeps a custom colour across layouts and closes the enlarged proof first", async ({
  page,
}) => {
  await page.setViewportSize({ width: 375, height: 740 });
  await page.goto("/settings/appearance");
  const color = page.locator("#theme-color");
  const original = await color.inputValue();
  await page.getByRole("radio", { name: "Choose look Frame" }).click();
  await color.fill("#087960");
  await page.getByRole("radio", { name: "Choose look Flux" }).click();
  await expect(color).toHaveValue("#087960");
  await page.getByRole("button", { name: "Enlarge preview" }).click();
  await expect(color).toBeHidden();
  await page.getByRole("button", { name: "Zoom in" }).click();
  await page.keyboard.press("Escape");
  await expect(color).toBeVisible();
  await page.getByRole("button", { name: "Undo changes" }).click();
  await expect(color).toHaveValue(original);
});
for (const navigation of [true, false]) {
  test(`history keeps edits and saves once with navigation API ${navigation}`, async ({ page }) => {
    if (!navigation) {
      await page.addInitScript(() =>
        Object.defineProperty(window, "navigation", { value: undefined }),
      );
    }
    const account = await createAccount("History");
    await page.context().addCookies((await account.request.storageState()).cookies);
    await account.request.dispose();
    await page.goto("/settings");
    const defaults = page.getByRole("link", { name: "Document defaults" });
    await defaults.click();
    await expect(page).toHaveURL(/\/settings\/documents$/);
    await page.getByRole("link", { name: "User account" }).click();
    await expect(page).toHaveURL(/\/user$/);
    await page.goBack();
    const due = page.getByLabel("Due date", { exact: true });
    const changed = (await due.inputValue()) === "7" ? "10" : "7";
    await due.selectOption(changed);
    let writes = 0;
    page.on("request", (request) => {
      if (request.method() === "PUT" && request.url().endsWith("/settings/documents")) writes++;
    });
    const prompt = page.getByRole("region", { name: "Save your changes?" });
    for (const delta of [-1, 1]) {
      await page.evaluate((step) => history.go(step), delta);
      await prompt.getByRole("button", { name: "Stay" }).click({ timeout: 3000 });
      await expect(page).toHaveURL(/\/settings\/documents$/);
      await expect(due).toHaveValue(changed);
    }
    expect(writes).toBe(0);
    await page.evaluate(() => history.forward());
    await expect(prompt).toBeVisible({ timeout: 3000 });
    await prompt.getByRole("button", { name: "Save", exact: true }).click();
    await expect(page).toHaveURL(/\/user$/);
    await defaults.click();
    await expect(due).toHaveValue(changed);
    expect(writes).toBe(1);
    await due.selectOption("14");
    await page.evaluate(() => history.go(-3));
    await prompt.getByRole("button", { name: "Don’t save" }).click();
    await expect(page).toHaveURL(/\/settings$/);
    await page.evaluate(() => history.go(3));
    await expect(due).toHaveValue(changed);
    expect(writes).toBe(1);
  });
}

test("keeps validation and confirmation in the tab saving document settings", async ({ page }) => {
  const account = await createAccount("Two tabs");
  await page.context().addCookies((await account.request.storageState()).cookies);
  await account.request.dispose();
  const path = "/settings/documents";
  await page.goto(path);
  const other = await page.context().newPage();
  let writes = 0;
  await page.route("**/settings/documents", async (route) => {
    if (route.request().method() !== "PUT") return route.continue();
    writes++;
    const response = await route.fetch({ maxRedirects: 0 });
    await other.goto(path);
    await expect(other.getByLabel("Due date", { exact: true })).toBeVisible();
    await expect(other.locator('[aria-invalid="true"]')).toHaveCount(0);
    await expect(other.getByText("The document defaults were saved.")).toHaveCount(0);
    await route.fulfill({ response });
  });
  await page.getByLabel("Due date", { exact: true }).selectOption("custom");
  const days = page.getByRole("spinbutton", { name: "Custom due date in days" });
  const save = page.getByRole("button", { name: "Save", exact: true });
  await days.evaluate((input) => input.removeAttribute("max"));
  await days.fill("700");
  await save.click();
  await expect(days).toHaveAttribute("aria-invalid", "true");
  await days.fill("27");
  await save.click();
  await expect(page.getByText("The document defaults were saved.")).toBeVisible();
  await page.reload();
  await expect(days).toHaveValue("27");
  await expect(page.getByText("The document defaults were saved.")).toHaveCount(0);
  expect(writes).toBe(2);
  await other.close();
});
