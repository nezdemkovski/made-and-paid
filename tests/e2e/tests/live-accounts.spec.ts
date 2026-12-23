import type { APIRequestContext, Page } from "@playwright/test";
import { test, expect } from "../fixtures/test";
import { createAccount, signedIn, ACCOUNT_PASSWORD } from "../fixtures/accounts";
import { app, inDays, today, unique, currentYear } from "../fixtures/app";
import { createContact } from "../fixtures/contacts";
import { createFlow, createDeal } from "../fixtures/deals";
import { line } from "../fixtures/documents";
import { createGenerator, createExpenseGenerator } from "../fixtures/generators";
import { createStockItem, addInventoryMove } from "../fixtures/inventory";
import { createInvoice } from "../fixtures/invoices";
import { createExpense } from "../fixtures/expenses";
import { taxYearOf } from "../fixtures/taxes";

async function secondSession(page: Page, vat = false) {
  const account = await createAccount(
    "Concurrent",
    vat
      ? {
          vat_mode: "vat_payer",
          identities: [{ type: "cz-ico", code: "87654326" }],
          vat_no: "CZ87654326",
        }
      : {},
  );
  const session = await signedIn(account.email, ACCOUNT_PASSWORD);
  await page.context().addCookies((await session.request.storageState()).cookies);
  await session.request.dispose();
  return account.request;
}

async function duringSubscription(page: Page, path: string, write: () => Promise<unknown>) {
  const ready = Promise.withResolvers<void>();
  const resume = Promise.withResolvers<void>();
  await page.route(
    "**/broadcasting/auth",
    async (route) => {
      ready.resolve();
      await resume.promise;
      await route.continue();
    },
    { times: 1 },
  );
  try {
    await page.goto(path);
    await ready.promise;
    await write();
  } finally {
    resume.resolve();
  }
}

for (const kind of ["deals", "generators", "expense-generators"] as const) {
  test(`updates ${kind} during connection and after subscribing`, async ({ page }) => {
    const request = await secondSession(page);
    try {
      const contact = await createContact(request, { type: "both" });
      const flow = kind === "deals" ? await createFlow(request) : undefined;
      const create = async (name: string) => {
        const data = { name, contact_id: contact.id, lines: [line("100")], start_on: inDays(2) };
        if (flow)
          return createDeal(request, { name, contact_id: contact.id, deal_flow_id: flow.id });
        if (kind === "generators") return createGenerator(request, { ...data, recurring: true });
        return createExpenseGenerator(request, data);
      };
      const path = kind === "generators" ? "/generators?recurring=true" : "/" + kind;
      const first = unique("First"),
        second = unique("Second");
      await duringSubscription(page, path, () => create(first));
      await expect(page.getByRole("link", { name: first })).toBeVisible();
      await create(second);
      await expect(page.getByRole("link", { name: second })).toBeVisible();
    } finally {
      await request.dispose();
    }
  });
}

test("refreshes the stock balance on item detail", async ({ page }) => {
  const request = await secondSession(page);
  try {
    const stock = await createStockItem(request, { quantity: "4" });
    const move = () => addInventoryMove(request, stock.id, { direction: "out", quantity: "1" });
    await duringSubscription(page, "/inventory-items/" + stock.id, move);
    await expect(page.getByTestId("stock-quantity")).toContainText("3 ks");
    await move();
    await expect(page.getByTestId("stock-quantity")).toContainText("2 ks");
  } finally {
    await request.dispose();
  }
});

test("refreshes the selected report year", async ({ page }) => {
  const request = await secondSession(page);
  try {
    const customer = await createContact(request);
    const issue = () => createInvoice(request, { contact_id: customer.id, price: "125" });
    await duringSubscription(page, "/reports?year=" + currentYear() + "&basis=issued", issue);
    await expect(page.getByRole("cell", { name: /125\.00/ }).first()).toBeVisible();
    await issue();
    await expect(page.getByRole("cell", { name: /250\.00/ }).first()).toBeVisible();
  } finally {
    await request.dispose();
  }
});

test("refreshes omitted expenses on the VAT overview", async ({ page }) => {
  const request = await secondSession(page, true);
  try {
    const expense = () =>
      createExpense(request, {
        original_number: unique("CZ"),
        issued_on: today(),
        lines: [line("1000", "Rent", { vat_rate: "21" })],
      });
    await duringSubscription(page, "/vat-statements?year=" + currentYear(), expense);
    await expect(
      page.getByText("Expenses excluded because the supplier VAT ID is missing (1)").first(),
    ).toBeVisible();
    await expense();
    await expect(
      page.getByText("Expenses excluded because the supplier VAT ID is missing (2)").first(),
    ).toBeVisible();
  } finally {
    await request.dispose();
  }
});

async function changeDue(request: APIRequestContext, due: number) {
  const client = app(request);
  const { settings } = await client.props("/settings/documents");
  return client.expectOk("PUT", "/settings/documents", { ...settings, due });
}

test("updates clean document defaults and preserves a local edit until reset", async ({ page }) => {
  const request = await secondSession(page);
  try {
    await duringSubscription(page, "/settings/documents", () => changeDue(request, 7));
    const due = page.getByLabel("Due date", { exact: true });
    await expect(due).toHaveValue("7");
    await changeDue(request, 10);
    await expect(due).toHaveValue("10");
    await due.selectOption("14");
    await changeDue(request, 30);
    await expect(page.getByRole("alert").filter({ hasText: "changed" })).toBeVisible();
    await expect(due).toHaveValue("14");
    await page.getByRole("button", { name: "Undo changes" }).click();
    await expect(due).toHaveValue("30");
  } finally {
    await request.dispose();
  }
});

test("keeps a saved document default when an older live update lands after the save", async ({
  page,
}) => {
  const request = await secondSession(page);
  try {
    await duringSubscription(page, "/settings/documents", () => changeDue(request, 7));
    const due = page.getByLabel("Due date", { exact: true });
    await expect(due).toHaveValue("7");
    await page.evaluate(() => {
      const state = globalThis as unknown as { liveReloads: number };
      state.liveReloads = 0;
      for (const [name, step] of [
        ["inertia:start", 1],
        ["inertia:finish", -1],
      ] as const) {
        document.addEventListener(name, (event) => {
          const { visit } = (event as CustomEvent<{ visit: { only: string[] } }>).detail;
          if (visit.only.includes("settings")) state.liveReloads += step;
        });
      }
    });
    const fetched = Promise.withResolvers<void>();
    const release = Promise.withResolvers<void>();
    await page.route(
      "**/settings/documents",
      async (route) => {
        const response = await route.fetch();
        fetched.resolve();
        await release.promise;
        await route.fulfill({ response }).catch(() => {});
      },
      { times: 1 },
    );
    await changeDue(request, 10);
    await fetched.promise;

    await due.selectOption("14");
    await page.getByRole("button", { name: "Save", exact: true }).click();
    await expect(page.getByText("The document defaults were saved.")).toBeVisible();
    release.resolve();
    await page.waitForFunction(
      () => (globalThis as unknown as { liveReloads: number }).liveReloads === 0,
    );
    await page.evaluate(() => new Promise(requestAnimationFrame));
    await expect(due).toHaveValue("14");
    await expect(page.getByRole("alert").filter({ hasText: "changed" })).toHaveCount(0);
  } finally {
    await request.dispose();
  }
});

test("refreshes tax advances without replacing a local change", async ({ page }) => {
  const request = await secondSession(page);
  try {
    const year = currentYear();
    const change = async (active: boolean) => {
      const data = await taxYearOf(request, year);
      data.advances[0]!.side_activity = active;
      await app(request).expectOk("PUT", "/settings/taxes/" + year + "/advances", {
        advances: data.advances,
        reduced_social_insurance: false,
      });
    };
    await duringSubscription(page, "/settings/taxes?year=" + year, () => change(true));
    const jan = page.getByRole("checkbox", { name: "Side activity – January" });
    const feb = page.getByRole("checkbox", { name: "Side activity – February" });
    await expect(jan).toBeChecked();
    await feb.check();
    await change(false);
    await expect(page.getByRole("alert").filter({ hasText: "changed" })).toBeVisible();
    await expect(feb).toBeChecked();
    await page.getByRole("button", { name: "Undo changes" }).click();
    await expect(jan).not.toBeChecked();
    await expect(feb).not.toBeChecked();
  } finally {
    await request.dispose();
  }
});

test("keeps the expanded invoice list current on a contact", async ({ page }) => {
  const request = await secondSession(page);
  try {
    const customer = await createContact(request);
    const issue = () => createInvoice(request, { contact_id: customer.id });
    const first = await issue();
    for (let i = 0; i < 5; i++) await issue();
    await page.goto("/contacts/" + customer.id);
    await page.getByRole("link", { name: "More unpaid invoices" }).click();
    const section = page.locator("section[aria-labelledby=section-invoices-unpaid]");
    await expect(section.getByText(first.number!, { exact: true })).toBeVisible();
    const last = await issue();
    await expect(section.getByText(last.number!, { exact: true })).toBeVisible();
    await expect(section.getByText(first.number!, { exact: true })).toBeVisible();
  } finally {
    await request.dispose();
  }
});

test("refreshes spouse months independently of deductions and advances", async ({ page }) => {
  const request = await secondSession(page);
  try {
    const year = currentYear();
    const save = (months: number) =>
      app(request).expectOk("PUT", `/settings/taxes/${year}/deductions`, {
        deductions: {},
        apply_basic_discount: true,
        spouse_months: months,
        spouse_handicapped_months: 0,
        children: [],
      });
    await duringSubscription(page, `/settings/taxes?year=${year}&tab=deductions`, () => save(4));
    const spouse = page.locator("#spouse");
    await expect(spouse).toHaveValue("4");
    await spouse.selectOption("5");
    await save(6);
    await expect(page.getByRole("alert").filter({ hasText: "changed" })).toBeVisible();
    await expect(spouse).toHaveValue("5");
    await page.getByRole("button", { name: "Undo changes" }).click();
    await expect(spouse).toHaveValue("6");
  } finally {
    await request.dispose();
  }
});
