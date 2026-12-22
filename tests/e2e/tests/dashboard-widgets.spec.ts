import { expect, test } from "../fixtures/test";
import { ACCOUNT_PASSWORD, createAccount, pageFor } from "../fixtures/accounts";
import { app, inDays } from "../fixtures/app";
import { createBankAccount, updateLedgerAccount } from "../fixtures/bank";
import { createContact } from "../fixtures/contacts";
import { line } from "../fixtures/documents";
import { createInvoice } from "../fixtures/invoices";

test("fits each dashboard preset on narrow and wide screens", async ({ browser }) => {
  const account = await createAccount("Rozměry panelů");
  const { request } = account;
  const page = await pageFor(browser, account);
  try {
    const contact = await createContact(request, {
      name: "Studio pro architekturu a interiérový design",
    });
    for (let n = 0; n < 6; n++)
      await createInvoice(request, { contact_id: contact.id, lines: [line("12345.67", "Design")] });
    const bank = await createBankAccount(
      request,
      {
        name: "Hlavní účet",
        number: "2000145399/0800",
        currency: "CZK",
      },
      ACCOUNT_PASSWORD,
    );
    await updateLedgerAccount(request, bank.id, {
      balance_visibility: "owner",
      initial_balance: "25900",
    });
    const panels = [
      "unpaid_invoices_and_expenses",
      "latest_invoices",
      "chart",
      "expected_cashflow",
      "bank_account_balances",
      "todos",
      "tax_overview",
      "vat_turnover",
    ];
    for (const size of ["small", "medium", "large"]) {
      const wide = size === "large";
      const widgets = panels.map((content, i) => ({
        content,
        variant: content === "chart" ? "issued_on" : undefined,
        cell: {
          x: wide ? 0 : i % 2,
          y: wide ? Math.max(0, i * 6 - 3) : Math.floor(i / 2) * (size === "small" ? 3 : 6),
          w: wide ? 2 : 1,
          h: size === "small" || (wide && i === 0) ? 3 : 6,
        },
      }));
      await app(request).expectOk("PUT", "/dashboard/layout", { widgets });
      await page.goto("/dashboard");
      const bodies = page.locator(`[data-dashboard-body][data-size="${size}"]`);
      await expect(bodies).toHaveCount(panels.length);
      await expect(bodies.locator('[data-slot="skeleton"]')).toHaveCount(0);
      for (const width of [1500, 1200, 375]) {
        await page.setViewportSize({ width, height: 900 });
        await expect(page.getByText("Hlavní účet", { exact: true })).toBeVisible();
        const gridWidth = await page.locator(".react-grid-layout").evaluate((n) => n.clientWidth);
        await expect
          .poll(() => bodies.first().evaluate((n) => n.clientWidth))
          .toBe(width === 375 || wide ? gridWidth : (gridWidth - 16) / 2);
        await expect
          .poll(() =>
            bodies.evaluateAll((nodes) => {
              const boxes = nodes.map((n) => n.getBoundingClientRect());
              return boxes.every((box, i) =>
                boxes
                  .slice(i + 1)
                  .every((other) => box.right <= other.left || box.bottom <= other.top),
              );
            }),
          )
          .toBe(true);
        const overflow = await bodies.evaluateAll((nodes) =>
          nodes
            .filter((n) => n.scrollWidth > n.clientWidth + 1 || n.scrollHeight > n.clientHeight + 1)
            .map((n) => [
              n.getAttribute("data-dashboard-body"),
              n.scrollWidth - n.clientWidth,
              n.scrollHeight - n.clientHeight,
            ]),
        );
        if (size !== "small") {
          const tax = page.locator("[data-dashboard-body=tax_overview]");
          const button = tax.getByRole("button", { name: "Details" });
          await button.click();
          await expect(tax.getByText("Underpayment:", { exact: true })).toHaveCount(3);
          expect
            .soft(
              await tax.evaluate((n) => n.scrollHeight - n.clientHeight),
              `details ${size} ${width}`,
            )
            .toBeLessThanOrEqual(1);
          await button.click();
        }
        expect.soft(overflow, `${size} at ${width}`).toEqual([]);
      }
    }
  } finally {
    await page.context().close();
    await request.dispose();
  }
});

test("keeps chart titles visible and reloads only the selected period", async ({ browser }) => {
  const account = await createAccount("Grafy");
  const page = await pageFor(browser, account);
  const charts = [
    ["taxable_fulfillment_due", "By taxable supply date"],
    ["cashflow", "Cash flow"],
    ["issued_on_with_unpaid", "Issued and unpaid"],
    ["issued_on", "By issue date"],
    ["paid_on", "By payment date"],
  ] as const;
  try {
    const contact = await createContact(account.request, { name: "Studio" });
    await createInvoice(account.request, {
      contact_id: contact.id,
      lines: [line("53700", "Grafika")],
    });
    await createInvoice(account.request, {
      contact_id: contact.id,
      issued_on: inDays(-30),
      due: 14,
      lines: [line("9600", "Studio")],
    });
    for (const [w, h] of [
      [1, 6],
      [1, 3],
      [2, 6],
    ] as const) {
      const widgets = [
        { content: "expected_cashflow" },
        ...charts.map(([variant]) => ({ content: "chart", variant })),
      ].map((widget, i) => ({
        ...widget,
        cell: { x: w === 1 ? i % 2 : 0, y: Math.floor((i * w) / 2) * h, w, h },
      }));
      await app(account.request).expectOk("PUT", "/dashboard/layout", { widgets });
      await page.goto("/dashboard");
      for (const width of [1500, 375]) {
        await page.setViewportSize({ width, height: 1100 });
        const bodies = page.locator("[data-dashboard-body=chart]");
        await expect(bodies).toHaveCount(charts.length);
        await expect(bodies.locator("h2")).toHaveText(charts.map(([, title]) => title));
        await expect
          .poll(() =>
            bodies.evaluateAll((nodes) =>
              nodes.every((node) => {
                const heading = node.querySelector("h2")!;
                const bounds = heading.getBoundingClientRect();
                return (
                  bounds.height >= 18 &&
                  bounds.left >= node.getBoundingClientRect().left &&
                  bounds.right <= node.getBoundingClientRect().right + 1 &&
                  node.scrollHeight <= node.clientHeight + 1 &&
                  node.scrollWidth <= node.clientWidth + 1
                );
              }),
            ),
          )
          .toBe(true);
        const forecast = page.locator("[data-dashboard-body=expected_cashflow]");
        if (h === 6) {
          await expect(forecast.getByText("Overdue", { exact: true })).toBeVisible();
          await expect
            .poll(() => forecast.evaluate((n) => n.scrollHeight - n.clientHeight))
            .toBeLessThanOrEqual(1);
        }
      }
      if (h === 6) {
        const issued = page.getByRole("region", { name: "By issue date", exact: true });
        const unpaid = page.getByRole("region", { name: "Issued and unpaid", exact: true });
        let release!: () => void;
        const held = new Promise<void>((resolve) => {
          release = resolve;
        });
        await page.route(
          /issued_on=quarters/,
          async (route) => {
            await held;
            await route.continue();
          },
          { times: 1 },
        );
        try {
          const first = page.waitForRequest((r) => r.url().includes("issued_on=quarters"));
          await issued.getByText("Quarters", { exact: true }).click();
          expect((await first).headers()["x-inertia-partial-data"]).toBe("chart_issued_on");
          const request = page.waitForRequest((r) =>
            r.url().includes("issued_on_with_unpaid=years"),
          );
          await unpaid.getByText("Years", { exact: true }).click();
          expect((await request).headers()["x-inertia-partial-data"]).toBe(
            "chart_issued_on_with_unpaid",
          );
          await expect(page).toHaveURL(/issued_on_with_unpaid=years/);
        } finally {
          release();
        }
        await expect(page).toHaveURL(/issued_on=quarters/);
        await expect(issued.locator("svg text").filter({ hasText: /^Q[1-4]$/ })).toHaveCount(6);
        await page.reload();
        await expect(issued.locator("svg text").filter({ hasText: /^Q[1-4]$/ })).toHaveCount(6);
        await expect(unpaid.locator("svg text").filter({ hasText: /^20[0-9]{2}$/ })).toHaveCount(6);
      }
    }
  } finally {
    await page.context().close();
    await account.request.dispose();
  }
});

test("resumes invoices and estimates from the dashboard and respects a custom layout", async ({
  browser,
}) => {
  const account = await createAccount("Koncepty v přehledu");
  const { request } = account;
  const page = await pageFor(browser, account);
  try {
    const widget = page.getByRole("region", { name: "Resume a draft", exact: true });
    await page.goto("/dashboard");
    await expect(page.getByRole("heading", { name: "Account balances" })).toBeVisible();
    await expect(widget).toHaveCount(0);
    const client = await createContact(request, { name: "Ateliér Černá kočka" });
    let last;
    for (const [path, name] of [
      ["invoices", "Návrh interiéru"],
      ["estimates", "Výroba nábytku"],
      ["invoices", "Grafický návrh"],
      ["estimates", "Architektonická studie"],
    ] as const) {
      last = await app(request).expectOk("POST", "/" + path, {
        contact_id: client.id,
        draft: true,
        issued_on: inDays(0),
        lines: [line("1200", name)],
      });
      if (name === "Návrh interiéru") {
        await page.goto("/dashboard");
        await expect(widget.getByRole("link", { name: /Návrh interiéru/ })).toHaveAttribute(
          "href",
          `/invoices/${last.id}/edit`,
        );
        await page.setViewportSize({ width: 375, height: 900 });
        await expect
          .poll(() => widget.evaluate((el) => el.scrollHeight - el.clientHeight))
          .toBeLessThanOrEqual(1);
      }
    }
    await page.goto("/dashboard");
    await expect(widget.getByRole("link", { name: /Architektonická studie/ })).toHaveAttribute(
      "href",
      `/estimates/${last!.id}/edit`,
    );
    await expect(widget.getByRole("link", { name: "Invoice drafts" })).toHaveAttribute(
      "href",
      "/drafts/invoices",
    );
    await expect(widget.getByRole("link", { name: "Estimate drafts" })).toHaveAttribute(
      "href",
      "/drafts/estimates",
    );
    for (const [w, h] of [
      [2, 3],
      [1, 6],
      [1, 3],
    ] as const) {
      await app(request).expectOk("PUT", "/dashboard/layout", {
        widgets: [{ content: "drafts", cell: { x: 0, y: 0, w, h } }],
      });
      await page.goto("/dashboard");
      for (const width of [1440, 375]) {
        await page.setViewportSize({ width, height: 900 });
        await expect(widget.getByText("Architektonická studie")).toBeVisible();

        await expect.soft
          .poll(() => widget.evaluate((el) => el.scrollHeight - el.clientHeight), {
            message: `${w} ${h} at ${width}`,
          })
          .toBeLessThanOrEqual(1);
      }
    }
    await widget.getByRole("link", { name: /Architektonická studie/ }).click();
    await expect(page).toHaveURL(new RegExp(`/estimates/${last!.id}/edit$`));
    await app(request).expectOk("PUT", "/dashboard/layout", { widgets: [{ content: "todos" }] });
    await page.goto("/dashboard");
    await expect(page.locator("[data-dashboard-body=todos]")).toBeVisible();
    await expect(widget).toHaveCount(0);
  } finally {
    await page.context().close();
    await request.dispose();
  }
});
