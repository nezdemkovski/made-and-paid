import { expect, test } from "../fixtures/test";

import { app, today, unique } from "../fixtures/app";
import { createContact } from "../fixtures/contacts";
import { line } from "../fixtures/documents";
import { createEstimate } from "../fixtures/estimates";
import { createExpense } from "../fixtures/expenses";
import { createInvoice, payInvoice } from "../fixtures/invoices";

const WIDTHS = [375, 768, 1024, 1440] as const;

let ids: Record<string, number | string> = {};

test.beforeAll(async ({ request }) => {
  const client = app(request);
  const contact = await createContact(request, { name: unique("Responzivní s.r.o.") });
  const invoice = await createInvoice(request, { contact_id: contact.id });
  const expense = await createExpense(request, {
    contact_id: contact.id,
    price: "500",
    name: "Hosting",
  });
  const estimate = await createEstimate(request, {
    contact_id: contact.id,
    price: "9000",
    name: "Návrh webu",
  });
  type Flow = { id: number; name: string };
  const flowsOf = async () => (await client.props("/settings/deal-flows")).flows as Flow[];
  let flow = (await flowsOf())[0];
  if (!flow) {
    await client.expectOk("POST", "/settings/deal-flows", {
      name: "Deals",
      stages: [{ name: "Oslovení" }, { name: "Estimate" }],
    });
    flow = (await flowsOf()).find((f) => f.name === "Deals")!;
  }
  const deal = await client.expectOk("POST", "/deals", {
    contact_id: contact.id,
    deal_flow_id: flow.id,
    name: unique("Obchod"),
    start_date: today(),
  });
  const item = await client.expectOk("POST", "/inventory-items", {
    kind: "stock",
    name: unique("Item"),
    sku: unique("SKU").replace(/\W+/g, "-"),
    unit_name: "ks",
    quantity: "5",
    purchase_price: "50",
    retail_price: "100",
  });
  const generator = await client.expectOk("POST", "/generators", {
    name: unique("Template"),
    contact_id: contact.id,
    lines: [line("100", "Service")],
  });
  const bank = (await client.props("/bank")) as { ledgerAccounts: { id: number }[] };
  ids = {
    subject: contact.id,
    invoice: invoice.id,
    expense: expense.id,
    estimate: estimate.id,
    deal: deal.id!,
    item: item.id!,
    generator: generator.id!,
    account: bank.ledgerAccounts[0]!.id,
  };
});

const pages = () => [
  "/dashboard",
  "/bank",
  `/bank/accounts/${ids.account}`,
  "/bank/unpaired",
  "/exports",
  "/exports/create?kind=invoices",
  "/events",
  "/todos",
  "/vat-statements",
  "/invoices",
  "/invoices/create",
  `/invoices/${ids.invoice}`,
  `/invoices/${ids.invoice}/edit`,
  `/invoices/${ids.invoice}?dialog=payment`,
  `/invoices/${ids.invoice}?dialog=email`,
  "/trashed-invoices",
  "/estimates",
  "/estimates/create",
  `/estimates/${ids.estimate}`,
  "/generators",
  "/generators?recurring=true",
  `/generators/${ids.generator}`,
  "/generators/create",
  "/invoices?filter=drafts",
  "/scheduled-emails",
  "/expenses",
  "/expenses/create",
  `/expenses/${ids.expense}`,
  `/expenses/${ids.expense}?dialog=payment`,
  "/inbox",
  "/expense-generators",
  "/expense-generators/create",
  "/contacts",
  "/contacts/create",
  `/contacts/${ids.subject}`,
  `/contacts/${ids.subject}/edit`,
  "/contact-imports/create",
  "/deals",
  "/deals/create",
  `/deals/${ids.deal}`,
  "/deal-next-steps",
  "/inventory-items",
  "/inventory-items/create?kind=stock",
  `/inventory-items/${ids.item}`,
  "/inventory-moves",
  "/inventory-batches/create",
  "/inventory-imports/create",
  "/reports",
  "/reports/tags",
  "/reports/rankings",
  "/reports/goals",
  "/settings",
  "/settings/company",
  "/settings/reports",
  "/settings/vat-filing-profile",
  "/settings/bank-accounts",
  "/settings/documents",
  "/settings/appearance",
  "/settings/appearance?tab=options",
  "/settings/emails",
  "/settings/taxes/profile",
  "/settings/taxes",
  "/settings/tags",
  "/settings/number-series",
  "/settings/members",
  "/settings/deal-flows",
  "/settings/deal-flows/create",
  "/settings/webhooks",
  "/settings/interface",
  "/settings/user",
];

for (const width of WIDTHS) {
  test(`no page overflows at ${width}px`, async ({ page }) => {
    test.setTimeout(240_000);
    await page.setViewportSize({ width, height: 900 });
    const problems: string[] = [];
    for (const path of pages()) {
      await page.goto(path);
      await page.locator("main").first().waitFor();
      await page.waitForLoadState("networkidle");
      const overflow = await page.evaluate(() => {
        const vw = document.documentElement.clientWidth;
        const out: string[] = [];
        if (document.documentElement.scrollWidth > vw + 1) {
          out.push(`page scrolls sideways (${document.documentElement.scrollWidth}px)`);
        }
        for (const el of document.querySelectorAll("body *")) {
          const r = el.getBoundingClientRect();
          if (r.width === 0 || r.height === 0 || r.right <= vw + 1) continue;
          let inScroller = false;
          for (let p = el.parentElement; p && !inScroller; p = p.parentElement) {
            inScroller = /(auto|scroll|hidden|clip)/.test(getComputedStyle(p).overflowX);
          }
          if (!inScroller) {
            const id =
              el.tagName.toLowerCase() +
              (el.id ? `#${el.id}` : "") +
              (typeof el.className === "string" && el.className
                ? `.${el.className.split(" ").slice(0, 3).join(".")}`
                : "");
            out.push(
              `${id} → ${Math.round(r.right)}px "${(el.textContent ?? "").trim().slice(0, 40)}"`,
            );
            if (out.length > 4) break;
          }
        }
        return out;
      });
      if (overflow.length) {
        problems.push(`${path}\n    ${overflow.join("\n    ")}`);
        await page.screenshot({
          path: test.info().outputPath(`${path.replace(/\W+/g, "_")}.png`),
          fullPage: true,
        });
      }
    }
    expect(problems, problems.join("\n")).toEqual([]);
  });
}

test("phone users can read line totals and payments without scrolling sideways", async ({
  page,
  request,
}) => {
  const contact = await createContact(request, { name: unique("Servis") });
  const invoice = await createInvoice(request, {
    contact_id: contact.id,
    lines: [
      {
        ...line("123456.78", "Projekt-2026-0123456789-abcdefghijklmno"),
        quantity: "12",
        unit_name: "hod",
      },
    ],
  });
  await payInvoice(request, invoice.id);
  await page.setViewportSize({ width: 320, height: 750 });
  for (const path of [
    `/invoices/${invoice.id}`,
    `/estimates/${ids.estimate}`,
    `/expenses/${ids.expense}`,
  ]) {
    await page.goto(path);
    const tables = page.locator("main table");
    await expect(tables.first()).toBeVisible();
    for (const table of await tables.all()) {
      const overflow = await table.evaluate(
        (el) => el.parentElement!.scrollWidth - el.parentElement!.clientWidth,
      );
      expect(overflow, path).toBeLessThanOrEqual(1);
    }
  }
});

test.describe("shell", () => {
  test("the title and creation menu align beside a single expandable navigation", async ({
    page,
  }) => {
    await page.setViewportSize({ width: 1920, height: 900 });
    await page.goto("/invoices");

    const navigation = page.getByRole("navigation", { name: "Main navigation" });
    const title = page.getByRole("navigation", { name: "You are here" });
    await expect(navigation.getByRole("link", { name: "Invoices", exact: true })).toHaveAttribute(
      "aria-current",
      "page",
    );
    await expect(navigation.getByRole("link", { name: "Estimates" })).toBeVisible();
    await expect(navigation.getByRole("link", { name: "Templates" })).toBeVisible();
    await expect(title.getByRole("heading", { name: "Invoices" })).toBeVisible();
    const nav = await navigation.boundingBox();
    const heading = await title.boundingBox();
    const sheet = await page.getByRole("main").boundingBox();
    const quickAdd = await page.getByRole("group", { name: "Quick create" }).boundingBox();
    expect(nav!.x + nav!.width).toBeLessThan(sheet!.x);
    await expect(navigation.getByRole("link", { name: "Invoices", exact: true })).toBeInViewport();
    expect(heading!.y).toBeLessThan(quickAdd!.y + quickAdd!.height);
    expect(heading!.y + heading!.height).toBeLessThan(sheet!.y);
    expect(heading!.x).toBe(sheet!.x);
    expect(Math.round(quickAdd!.x + quickAdd!.width)).toBe(sheet!.x + sheet!.width);
    expect(await navigation.evaluate((el) => el.scrollWidth)).toBeLessThanOrEqual(
      Math.ceil(nav!.width),
    );
  });

  test("a phone keeps the menu, dashboard controls and new invoice within reach", async ({
    page,
  }) => {
    await page.setViewportSize({ width: 390, height: 800 });
    await page.goto("/dashboard");

    const menu = page.getByRole("button", { name: "Menu", exact: true });
    const create = page.getByRole("button", { name: "Quick create" });
    const invoice = page.getByRole("link", { name: "New invoice", exact: true });
    await expect(menu).toBeInViewport();
    await expect(invoice).toBeInViewport();
    await expect(create).toBeInViewport();
    expect((await menu.boundingBox())!.x).toBe(12);
    const button = await create.boundingBox();
    const group = await page.getByRole("group", { name: "Quick create" }).boundingBox();
    expect(Math.round(group!.x + group!.width)).toBe(390 - 16);
    expect((await invoice.boundingBox())!.y).toBe(button!.y);
    await expect(page.getByRole("navigation", { name: "Main navigation" })).toBeHidden();
    await menu.click();
    await expect(
      page
        .getByRole("dialog", { name: "Menu" })
        .getByRole("link", { name: "Invoices", exact: true }),
    ).toBeVisible();
  });
});
