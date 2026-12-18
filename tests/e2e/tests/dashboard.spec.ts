import { expect, test } from "../fixtures/test";
import type { Page } from "@playwright/test";

import { acceptInvitation, createAccount, invite, pageFor } from "../fixtures/accounts";
import type { Account } from "../fixtures/accounts";
import { inDays, unique } from "../fixtures/app";
import { createContact } from "../fixtures/contacts";
import { dashboardLayoutOf, dashboardPanel } from "../fixtures/dashboard";
import { line } from "../fixtures/documents";
import { createExpense } from "../fixtures/expenses";
import { createInvoice, recordInvoicePayment } from "../fixtures/invoices";

test.describe.configure({ mode: "serial" });

let acc: Account;
let page: Page;

const day = inDays;

test.beforeAll(async ({ browser }) => {
  acc = await createAccount("Přehled");
  const contact = await createContact(acc.request, { name: "Klient Přehledu" });
  await createInvoice(acc.request, {
    contact_id: contact.id,
    issued_on: day(-30),
    due: 14,
    lines: [line("1000", "Service")],
  });
  const soon = await createInvoice(acc.request, {
    contact_id: contact.id,
    issued_on: day(0),
    due: 10,
    lines: [line("4000", "Service")],
  });
  await recordInvoicePayment(acc.request, soon.id, { paid_on: day(0), amount: "2000" });
  await createExpense(acc.request, {
    issued_on: day(0),
    due_on: day(5),
    lines: [line("300", "Service")],
  });
  page = await pageFor(browser, acc);
});

test.afterAll(async () => {
  await page.context().close();
  await acc.request.dispose();
});

test("shows the default panels with unpaid and overdue sums", async () => {
  await page.goto("/");
  await expect(
    page.getByRole("heading", {
      name: "By issue date",
    }),
  ).toBeVisible();
  await expect(
    page.getByRole("heading", { name: "Running estimate of taxes and insurance" }),
  ).toBeVisible();
  await expect(page.getByRole("heading", { name: "Account balances" })).toBeVisible();
  await expect(
    page.getByText("Choose which balances to display in bank account settings."),
  ).toBeVisible();
  await expect(page.getByRole("heading", { name: "Notifications" })).toBeVisible();
  await expect(page.getByRole("heading", { name: "Latest invoices" })).toBeVisible();

  const unpaid = page.getByRole("region", { name: "Unpaid invoices and expenses" });
  await expect(unpaid).toContainText("CZK 3,000.00");
  await expect(unpaid).toContainText("CZK 1,000.00");
  await expect(unpaid).toContainText("CZK 300.00");

  const unpaidPanel = (await dashboardPanel(acc.request, "unpaid", {
    content: "unpaid_invoices_and_expenses",
  })) as { invoices: { unpaid: string; overdue: string; overdue_count: number } };
  expect(unpaidPanel.invoices).toMatchObject({
    unpaid: "3000.00",
    overdue: "1000.00",
    overdue_count: 1,
  });
});

test("splits issued income into paid and unpaid", async () => {
  type Chart = { buckets: { key: string; income: string; unpaid: string }[] };
  const chart = (await dashboardPanel(acc.request, "chart_issued_on_with_unpaid", {
    content: "chart",
    variant: "issued_on_with_unpaid",
  })) as Chart;
  expect(chart.buckets).toHaveLength(6);
  const now = chart.buckets.at(-1)!;
  expect(Number(now.unpaid)).toBeGreaterThanOrEqual(2000);
});

test("forecasts the next 30 days by due date", async () => {
  type Forecast = {
    overdue: { income: string };
    weeks: { income: string; expenses: string }[];
    totals: { income: string; expenses: string; net: string };
  };
  const f = (await dashboardPanel(acc.request, "cashflow", {
    content: "expected_cashflow",
  })) as Forecast;
  expect(f.overdue.income).toBe("1000.00");
  expect(f.weeks).toHaveLength(4);
  expect(f.weeks[1]!.income).toBe("2000.00");
  expect(f.weeks[0]!.expenses).toBe("300.00");
  expect(f.totals).toMatchObject({ income: "2000.00", expenses: "300.00", net: "1700.00" });
});

test("reserves each widget's footprint before data arrives and measures before editing", async () => {
  await page.setViewportSize({ width: 1200, height: 900 });
  let release!: () => void;
  const gate = new Promise<void>((resolve) => {
    release = resolve;
  });
  await page.route("**/dashboard", async (route) => {
    if (route.request().headers()["x-inertia-partial-data"]?.includes("chart_")) await gate;
    await route.continue();
  });
  const panels = page.locator(".react-grid-layout > .react-grid-item");
  const footprints = () =>
    panels.evaluateAll((nodes) =>
      nodes.map((node) => [
        node.getBoundingClientRect().width,
        node.getBoundingClientRect().height,
      ]),
    );
  const boxes = () =>
    panels.evaluateAll((nodes) => nodes.map((node) => [node.clientWidth, node.clientHeight]));
  try {
    await page.goto("/dashboard", { waitUntil: "domcontentloaded" });
    const skeleton = panels.nth(2).locator('[data-slot="skeleton"]');
    await expect(skeleton).toBeVisible();
    const before = await boxes();
    const initialFootprints = await footprints();
    expect(await skeleton.evaluate((node) => [node.clientWidth, node.clientHeight])).toEqual(
      before[2],
    );
    expect(before[0]![1]).toBeLessThanOrEqual(64);
    release();
    await expect(skeleton).toHaveCount(0);
    expect(await boxes()).toEqual(before);

    const customize = page.getByRole("button", { name: "Customize widgets" });
    await expect(
      page.getByRole("main").getByRole("button", { name: "Customize widgets" }),
    ).toBeInViewport();
    await expect(
      page.locator("header").getByRole("button", { name: "Customize widgets" }),
    ).toHaveCount(0);
    const contents = () =>
      panels.evaluateAll((items) =>
        items.map((item) => {
          const body = item.querySelector("[data-dashboard-body]")!;
          return [body.clientWidth, body.clientHeight];
        }),
      );
    await customize.hover();
    await expect(page.getByText("Customize widgets", { exact: true })).toBeVisible();
    const originalContents = await contents();
    const top = (await panels.first().boundingBox())!.y;
    await customize.click();
    await expect(page.locator("#dashboard-slot-0")).toBeVisible();
    expect(await footprints()).toEqual(initialFootprints);
    expect(await contents()).toEqual(originalContents);
    expect((await page.locator("#dashboard-slot-0").boundingBox())!.y).toEqual(top);
    await expect(page.getByRole("group", { name: "Dashboard settings" })).toBeInViewport();
    expect(initialFootprints.map((box) => box[1])).toEqual([64, 224, 464, 464, 464, 224, 224]);
    await expect(page.getByRole("button", { name: "Widget size 1", exact: true })).toHaveCount(0);
    const size = page.getByRole("button", { name: "Widget size 2" });
    const widget = page.locator("#dashboard-slot-1");
    for (const [name, width, height] of [
      ["Small", initialFootprints[2]![0], 224],
      ["Large", initialFootprints[0]![0], 224],
      ["Medium", initialFootprints[2]![0], 464],
    ] as const) {
      await size.click();
      await page.getByRole("menuitem", { name }).click();
      await expect
        .poll(async () => {
          const box = await widget.boundingBox();
          return [box?.width, box?.height];
        })
        .toEqual([width, height]);
    }
    await page.getByRole("button", { name: "Cancel", exact: true }).click();
  } finally {
    release();
    await page.unroute("**/dashboard");
  }
});

test("wide balances sit side by side and the illustration stays still on hover", async () => {
  await page.setViewportSize({ width: 1500, height: 1000 });
  await page.goto("/dashboard");
  await page.getByRole("button", { name: "Customize widgets" }).click();
  await expect(page.getByRole("button", { name: "Widget size 2" })).toHaveText("L");
  await page.getByRole("button", { name: "Drag widget 2" }).press("ArrowUp");
  const panel = page.locator("#dashboard-slot-1");
  const balances = panel.locator(".banknote");
  await expect(balances).toHaveCount(2);
  const position = () =>
    balances.evaluateAll((nodes) => nodes.map((node) => node.getBoundingClientRect().top));
  await expect.poll(async () => new Set(await position()).size).toBe(1);
  await page.getByRole("button", { name: "Save" }).click();
  const overview = page.getByRole("region", { name: "Unpaid invoices and expenses" });
  const cat = overview.locator(".banknote-portrait").first();
  await expect(cat).toBeVisible();
  await expect(overview).toHaveCSS("height", "224px");
  await overview.locator(".banknote").first().hover();
  await expect(cat).toHaveCSS("translate", "none");
  await expect(cat).toHaveCSS("rotate", "none");
  await page.setViewportSize({ width: 375, height: 740 });
  await expect
    .poll(async () => {
      const [a, b] = await overview
        .locator(".banknote")
        .evaluateAll((nodes) => nodes.map((node) => node.getBoundingClientRect().top));
      return b! > a!;
    })
    .toBe(true);
  await page.getByRole("button", { name: "Customize widgets" }).click();
  await page.getByRole("button", { name: "Restore defaults" }).click();
  await page.getByRole("button", { name: "Save" }).click();
  await expect(page.getByText("Default dashboard layout restored.")).toBeVisible();
});

test("a new company can remove, restore and reset its quick links", async ({ browser }) => {
  const company = await createAccount("Odkazy");
  const first = await pageFor(browser, company);
  try {
    await first.goto("/");
    const links = first.getByRole("navigation", { name: "Quick links" });
    await expect(links.getByRole("link")).toHaveCount(4);
    await expect(first.getByRole("heading", { name: "Latest invoices" })).toBeVisible();
    expect((await dashboardLayoutOf(company.request)).custom).toBe(false);
    const start = first.getByRole("button", { name: "Customize widgets" });
    const save = first.getByRole("button", { name: "Save" });
    const gallery = first.getByRole("dialog", { name: "Widget gallery" });
    await start.click();
    await expect(gallery).toHaveCount(0);
    await first.getByRole("button", { name: "Remove widget 1", exact: true }).click();
    await save.click();
    await expect(start).toBeVisible();
    await first.reload();
    await expect(links).toHaveCount(0);
    await start.click();
    await first.getByRole("button", { name: "Add widget" }).click();
    await gallery.getByRole("button", { name: "Quick links", exact: true }).click();
    await gallery.getByRole("button", { name: "Add widget" }).click();
    await save.click();
    await expect(links.getByRole("link")).toHaveCount(4);
    await start.click();
    await expect(gallery).toHaveCount(0);
    await first.getByRole("button", { name: "Restore defaults" }).click();
    await save.click();
    await expect(start).toBeVisible();
    expect((await dashboardLayoutOf(company.request)).custom).toBe(false);
    await links.getByRole("link", { name: "Record expense" }).click();
    await expect(first).toHaveURL(/\/expenses\/create$/);
  } finally {
    await first.context().close();
    await company.request.dispose();
  }
});

for (const [widget, id, largeHeight] of [
  ["balances", 1, 224],
  ["chart", 2, 464],
] as const) {
  test(`only shows preset dimensions while resizing the ${widget}`, async () => {
    await page.setViewportSize({ width: 1500, height: 1200 });
    await page.goto("/dashboard");
    await page.getByRole("button", { name: "Customize widgets" }).click();
    const panel = page.locator(`#dashboard-slot-${id}`);
    const size = panel.getByRole("button", { name: `Widget size ${id + 1}` });
    if (widget === "balances") {
      await size.click();
      await page.getByRole("menuitem", { name: "Medium" }).click();
      await expect(panel).toHaveCSS("height", "464px");
      await panel.locator(".react-resizable-handle-se").click({ trial: true });
    }
    const half = (await panel.boundingBox())!.width;
    const full = (await page.locator("#dashboard-slot-0").boundingBox())!.width;
    const handle = (await panel.locator(".react-resizable-handle-se").boundingBox())!;
    const x = handle.x + 10;
    const y = handle.y + 10;
    const samples = await panel.evaluateHandle((node) => {
      const seen = new Set<string>();
      const observer = new ResizeObserver(() => {
        const { width, height } = node.getBoundingClientRect();
        seen.add(`${width}x${height}`);
      });
      observer.observe(node);
      return { seen, observer };
    });
    await page.mouse.move(x, y);
    await page.mouse.down();
    const move = async (dx: number, dy: number, label: string, width: number, height: number) => {
      await page.mouse.move(x + dx, y + dy, { steps: 6 });
      await expect(size).toHaveText(label);
      await expect
        .poll(async () => {
          const rect = await panel.boundingBox();
          return [rect?.width, rect?.height];
        })
        .toEqual([width, height]);
    };
    try {
      await move(-80, -60, "M", half, 464);
      await move(-150, -320, "S", half, 224);
      await move(0, 130, "M", half, 464);
      await move(half * 0.8, 100, "L", full, largeHeight);
      await move(half * 0.8, -250, "L", full, largeHeight);
      await move(0, 0, "M", half, 464);
    } finally {
      await page.mouse.up();
    }
    const observed = await samples.evaluate(({ seen, observer }) => {
      observer.disconnect();
      return [...seen];
    });
    expect(observed.toSorted()).toEqual(
      [`${half}x224`, `${half}x464`, `${full}x${largeHeight}`].toSorted(),
    );
    await page.getByRole("button", { name: "Cancel", exact: true }).click();
  });
}

test("resizes by dragging and saves the desktop grid across phone visits", async () => {
  await page.setViewportSize({ width: 1500, height: 1450 });
  await page.goto("/dashboard");
  await page.getByRole("button", { name: "Customize widgets" }).click();
  const handle = page.locator("#dashboard-slot-2 .react-resizable-handle-se");
  await expect(handle).toBeVisible();
  const box = (await handle.boundingBox())!;
  await page.mouse.move(box.x + 10, box.y + 10);
  await page.mouse.down();
  await page.mouse.move(box.x + 10, box.y - 146, { steps: 18 });
  await page.mouse.up();
  await expect(page.getByRole("button", { name: "Widget size 3" })).toHaveText("S");
  await page.getByRole("button", { name: "Save" }).click();
  await expect(page.getByRole("group", { name: "Dashboard settings" })).toHaveCount(0);
  const saved = await dashboardLayoutOf(acc.request);
  expect(saved.widgets[2]!.cell).toEqual({ x: 0, y: 4, w: 1, h: 3 });
  await page.setViewportSize({ width: 375, height: 740 });
  await page.reload();
  await page.getByRole("button", { name: "Customize widgets" }).click();
  await expect(page.getByRole("button", { name: "Widget size 3" })).toHaveText("S");
  await expect(page.getByRole("button", { name: "Save" })).toBeDisabled();
  const resize = page.getByRole("button", { name: "Widget size 3" });
  await resize.click();
  await page.getByRole("menuitem", { name: "Large" }).click();
  await expect(resize).toHaveText("L");
  await expect(page.getByRole("button", { name: "Save" })).toBeEnabled();
  expect((await dashboardLayoutOf(acc.request)).widgets).toEqual(saved.widgets);
  await page.getByRole("button", { name: "Restore defaults" }).click();
  await page.getByRole("button", { name: "Save" }).click();
  await expect(page.getByText("Default dashboard layout restored.")).toBeVisible();
});

test("reorders by keyboard and cancels without changing the saved dashboard", async () => {
  await page.goto("/dashboard");
  await page.setViewportSize({ width: 1500, height: 1000 });
  await page.getByRole("button", { name: "Customize widgets" }).click();
  const grip = page.getByRole("button", { name: "Drag widget 2" });
  await grip.press("ArrowUp");
  await expect(
    page.locator("#dashboard-slot-1").getByRole("button", { name: "Drag widget 1" }),
  ).toBeVisible();
  await page.getByRole("button", { name: "Cancel", exact: true }).click();
  expect((await dashboardLayoutOf(acc.request)).custom).toBe(false);
});

test("drags a panel across columns without leaving the dashboard", async () => {
  await page.goto("/dashboard");
  await page.setViewportSize({ width: 1500, height: 1000 });
  await page.getByRole("button", { name: "Customize widgets" }).click();
  const grip = page.getByRole("button", { name: "Drag widget 3", exact: true });
  const target = page.getByRole("button", { name: "Drag widget 4", exact: true });
  const before = await grip.boundingBox();
  await grip.dragTo(target, { steps: 20 });
  await expect
    .poll(async () => (await page.locator("#dashboard-slot-2").boundingBox())!.x)
    .toBeGreaterThan(before!.x + 100);
  await page.getByRole("button", { name: "Cancel", exact: true }).click();
});

test("configures, reorders and resets the panels", async () => {
  await page.goto("/");
  await page.getByRole("button", { name: "Customize widgets" }).first().click();
  await expect(page.getByRole("group", { name: "Dashboard settings" })).toBeVisible();

  await expect(page).toHaveURL(/\/dashboard$/);
  await page.getByRole("button", { name: "By issue date", exact: true }).click();
  await page.getByRole("menuitem", { name: "Cash flow", exact: true }).click();
  await page.getByRole("button", { name: "Remove widget 5" }).click();
  await page.getByRole("button", { name: "Add widget" }).click();
  const gallery = page.getByRole("dialog", { name: "Widget gallery" });
  await gallery.getByRole("button", { name: "30-day cash flow forecast" }).click();
  await gallery.getByRole("button", { name: "L", exact: true }).click();
  await gallery.getByRole("button", { name: "Add widget" }).click();
  await expect(
    page.locator("[inert]").getByText("30-day cash flow forecast", { exact: true }),
  ).toBeVisible();
  expect((await dashboardLayoutOf(acc.request)).custom).toBe(false);
  await page.getByRole("button", { name: "Drag widget 7" }).press("ArrowUp");
  await page.getByRole("button", { name: "Save" }).click();

  await expect(page.getByRole("group", { name: "Dashboard settings" })).toHaveCount(0);
  await expect(page).toHaveURL(/\/dashboard$/);
  await expect(page.getByRole("heading", { name: "Cash flow", exact: true })).toBeVisible();
  await expect(page.getByRole("heading", { name: "30-day cash flow forecast" })).toBeVisible();
  await expect(
    page.getByRole("heading", { name: "Running estimate of taxes and insurance" }),
  ).toHaveCount(0);

  const layout = await dashboardLayoutOf(acc.request);
  expect(layout.custom).toBe(true);
  expect(layout.widgets.map((w) => w.content)).toEqual([
    "quick_links",
    "unpaid_invoices_and_expenses",
    "chart",
    "latest_invoices",
    "bank_account_balances",
    "expected_cashflow",
    "todos",
  ]);
  expect(layout.widgets[5]!.cell).toMatchObject({ w: 2, h: 6 });
  expect(layout.widgets[2]!.variant).toBe("cashflow");

  await page.getByRole("button", { name: "Customize widgets" }).click();
  await page.getByRole("button", { name: "Restore defaults" }).click();
  expect((await dashboardLayoutOf(acc.request)).custom).toBe(true);
  await page.getByRole("button", { name: "Save" }).click();
  await expect(page.getByText("Default dashboard layout restored.")).toBeVisible();
  await page.goto("/");
  await expect(
    page.getByRole("heading", { name: "Running estimate of taxes and insurance" }),
  ).toBeVisible();
});

test("phone controls stay reachable when moving a panel near the bottom", async () => {
  await page.setViewportSize({ width: 375, height: 740 });
  await page.goto("/dashboard");
  const customize = page.getByRole("button", { name: "Customize widgets" });
  await expect(customize).toBeInViewport();
  const target = await customize.boundingBox();
  expect(target!.width).toBeGreaterThanOrEqual(44);
  expect(target!.height).toBeGreaterThanOrEqual(44);
  await customize.click();
  const first = page.getByRole("button", { name: "Drag widget 1", exact: true });
  await page
    .getByRole("button", { name: "Drag widget 2", exact: true })
    .dragTo(first, { steps: 20 });
  await expect(
    page.locator("#dashboard-slot-1").getByRole("button", { name: "Drag widget 1" }),
  ).toBeVisible();
  await page.getByRole("button", { name: "Drag widget 7" }).press("ArrowUp");
  await expect(page.getByRole("button", { name: "Save" })).toBeInViewport();
  await expect(page.getByRole("button", { name: "Add widget" })).toBeInViewport();
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(375);
  await page.getByRole("button", { name: "Cancel", exact: true }).click();
  await expect(page.getByRole("group", { name: "Dashboard settings" })).toHaveCount(0);
});

test("a read-only member without statistics sees only the panels of their sections", async ({
  browser,
}) => {
  const email = `${unique("ctenar").replace(/\W+/g, "-")}@fakturace.test`.toLowerCase();
  const { token } = await invite(acc.request, { email, role: "read", sections: ["invoices"] });
  const reader = await pageFor(browser, {
    email,
    request: await acceptInvitation(token, {
      email,
      name: "Čtenář",
      password: "ctenar-password-123",
    }),
  });

  await reader.goto("/dashboard");
  await expect(reader.getByRole("navigation", { name: "Quick links" })).toHaveCount(0);
  const unpaid = reader.getByRole("region", { name: "Unpaid invoices and expenses" });
  await expect(unpaid.getByRole("heading", { name: "Invoices", exact: true })).toBeVisible();
  await expect(unpaid.getByRole("heading", { name: "Expenses", exact: true })).toHaveCount(0);
  await expect(reader.getByRole("heading", { name: "Account balances" })).toHaveCount(0);
  const customize = reader.getByRole("button", { name: "Customize widgets" });
  await customize.click();
  await reader.getByRole("button", { name: "Remove widget 1" }).click();
  await reader.getByRole("button", { name: "Save" }).click();
  await expect(customize).toBeVisible();
  await reader.reload();
  await expect(unpaid).toHaveCount(0);
  expect((await dashboardLayoutOf(acc.request)).custom).toBe(false);
  await reader.close();
});
test("edits personal shortcuts, drags individual links and discards unsaved changes", async ({
  browser,
}) => {
  const company = await createAccount("Odkazy na míru");
  const view = await pageFor(browser, company);
  try {
    await view.goto("/dashboard");
    const start = view.getByRole("button", { name: "Customize widgets" });
    const edit = view.getByRole("button", { name: /^Edit links/ });
    const drawer = view.getByRole("dialog", { name: "Edit links" });
    const strip = view.getByRole("navigation", { name: "Quick links" });
    await start.click();
    await edit.click();
    const grip = (label: string) =>
      drawer.getByRole("button", { name: "Move " + label, exact: true });
    await grip("Create estimate").dragTo(grip("Record expense"), { steps: 12 });
    await expect(drawer.locator("[data-link-grip]").first()).toHaveAccessibleName(
      "Move Create estimate",
    );
    await drawer.getByRole("button", { name: "Remove Upload receipts" }).click();
    const add = drawer.getByRole("button", { name: "Add link" });
    await add.click();
    const url = drawer.getByLabel("Web address or app path");
    await url.fill("javascript:alert(1)");
    await add.click();
    await expect(drawer.getByRole("alert")).toBeVisible();
    await url.fill("https://example.org/help");
    await drawer.getByLabel("Link name").fill("Handbook");
    await add.click();
    await add.click();
    await drawer.getByRole("combobox").selectOption("/invoices");
    await drawer.getByLabel("Link name").fill("Bills");
    await add.click();
    await grip("Bills").press("ArrowUp");
    await drawer.getByRole("button", { name: "Done" }).click();
    await view.getByRole("button", { name: "Quick links", exact: true }).click();
    await expect(view.getByRole("menuitem", { name: "Quick links" })).toBeDisabled();
    await view.keyboard.press("Escape");
    await view.getByRole("button", { name: "Save" }).click();
    await expect(start).toBeVisible();
    await view.reload();
    await expect(strip.getByRole("link")).toHaveText([
      "Create estimate",
      "Record expense",
      "Add contact",
      "Bills",
      "Handbook",
    ]);
    await expect(strip.getByRole("link", { name: "Handbook" })).toHaveAttribute(
      "href",
      "https://example.org/help",
    );
    await expect(strip.getByRole("link", { name: "Bills" })).toHaveAttribute("href", "/invoices");
    await view.setViewportSize({ width: 375, height: 740 });
    await expect
      .poll(() => view.evaluate(() => document.documentElement.scrollWidth))
      .toBeLessThanOrEqual(375);
    await strip.getByRole("link", { name: "Handbook" }).scrollIntoViewIfNeeded();
    await expect(strip.getByRole("link", { name: "Handbook" })).toBeInViewport();
    expect(await view.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(
      375,
    );
    await start.click();
    await edit.click();
    await drawer.getByRole("button", { name: /^Bills/ }).click();
    await drawer.getByLabel("Link name").fill("Renamed");
    await drawer.getByRole("button", { name: "Update link", exact: true }).click();
    await expect(grip("Renamed")).toBeVisible();
    await drawer.getByRole("button", { name: "Done" }).click();
    await view.getByRole("button", { name: "Cancel", exact: true }).click();
    await expect(strip.getByRole("link", { name: "Bills" })).toBeVisible();
  } finally {
    await view.context().close();
    await company.request.dispose();
  }
});
