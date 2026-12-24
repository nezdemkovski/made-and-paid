import { expect, test } from "../fixtures/test";

import { createAccount } from "../fixtures/accounts";
import type { Account } from "../fixtures/accounts";
import { app, inDays, unique } from "../fixtures/app";
import { createContact } from "../fixtures/contacts";
import { cases, money } from "../fixtures/document-cases";
import { line } from "../fixtures/documents";
import { createExpense } from "../fixtures/expenses";
import {
  addInventoryMove,
  createInventoryItem,
  createStockItem,
  inventoryItemOf as item,
  inventorySuggestionsFor,
} from "../fixtures/inventory";
import { deleteInvoice, invoiceOf } from "../fixtures/invoices";
import { zipText } from "../fixtures/xlsx";

test.describe.configure({ mode: "default" });

const day = inDays;

const amount = (value: string) => new RegExp(`^${value.replace(".", "[,.]")}$`);

test.describe("inventory items", () => {
  test("creates a stock item; its quantity becomes the first receipt", async ({
    page,
    request,
  }) => {
    const name = unique("Kabel HDMI");
    await page.goto("/inventory-items/create?kind=stock");
    await page.getByLabel(/^Name/).fill(name);
    await page.getByLabel(/^Internal item code/).fill(unique("HDMI").replace(/\s/g, "-"));
    await page.getByLabel("Unit", { exact: true }).fill("ks");
    await page.getByLabel(/^Quantity in stock/).fill("10");
    await page.getByLabel(/^Purchase price per unit/).fill("100");
    await page.getByLabel(/^Sale price per unit/).fill("200");
    await page.getByLabel(/^Stocktake sale price/).fill("85");
    await page.getByRole("button", { name: "Add item" }).click();

    await expect(page.getByRole("heading", { level: 1, name })).toBeVisible();
    await expect(page.getByText("CZK 850.00", { exact: true })).toBeVisible();
    await expect(page.getByTestId("stock-quantity")).toHaveText("10 ks");
    const rows = page.getByRole("table", { name: "Stock movements" }).getByRole("row");
    await expect(rows).toHaveCount(2);
    await expect(rows.nth(1)).toContainText("10 ks");
    await expect(rows.nth(1)).toContainText("CZK 100.00");
    void request;
  });

  test("shows a price-list item, keeps its private note inline and duplicates it", async ({
    page,
    request,
  }) => {
    const service = await createInventoryItem(request, {
      kind: "price_list",
      name: unique("Konzultace"),
      sku: unique("KONZ").replace(/\s/g, "-"),
      unit_name: "hod",
      retail_price: "900",
      suggest_for: "invoices",
      supply_type: "service",
    });
    await page.goto(`/inventory-items/${service.id}`);
    await expect(page.getByRole("heading", { name: "Item details" })).toBeVisible();
    await expect(page.getByText("CZK 900.00/hod")).toBeVisible();
    await expect(page.getByText("Stock is not tracked")).toBeVisible();
    await expect(page.getByText("In invoice suggestions", { exact: true })).toBeVisible();

    await page.getByRole("button", { name: "Add" }).click();
    await page.getByRole("textbox", { name: "Private note" }).fill("Jen pro stálé klienty");
    await page.getByRole("button", { name: "Save" }).click();
    await expect(page.getByRole("textbox", { name: "Private note" })).toHaveCount(0);
    await expect(page.getByText("Jen pro stálé klienty")).toBeVisible();
    expect((await item(request, service.id)).private_note).toBe("Jen pro stálé klienty");

    await page.getByRole("link", { name: "Edit" }).click();
    await expect(page.getByRole("heading", { name: "Edit price-list item" })).toBeVisible();
    await expect(page.getByLabel("Private note")).toHaveCount(0);
    await expect(page.getByLabel("Quantity in stock")).toHaveCount(0);

    await page.goto(`/inventory-items/create?kind=price_list&from=${service.id}`);
    await expect(page.getByRole("heading", { name: "New price-list item" })).toBeVisible();
    await expect(page.getByLabel(/^Name/)).toHaveValue(service.name);
    await expect(page.getByLabel(/^Internal item code/)).toHaveValue(service.sku!);
  });

  test("keeps SKUs unique", async ({ request }) => {
    const first = await createStockItem(request);
    const res = await app(request).send("POST", "/inventory-items", {
      kind: "price_list",
      name: "Duplicita",
      sku: first.sku,
      retail_price: "10",
    });
    expect(res.status, res.text).toBe(422);
    expect((res.body as { errors: Record<string, string[]> }).errors.sku).toBeDefined();
  });

  test("computes the weighted average cost and issue margins", async ({ page, request }) => {
    const created = await createStockItem(request);
    await page.goto(`/inventory-items/${created.id}`);

    await page.getByRole("link", { name: "Add stock movement" }).click();
    await expect(
      page.getByRole("heading", { name: `New stock movement for ${created.name}` }),
    ).toBeVisible();
    await expect(page.getByLabel(/^Purchase price per unit/)).toHaveValue(amount("100.00"));
    await page.getByLabel(/^Quantity in ks/).fill("10");
    await page.getByLabel(/^Purchase price per unit/).fill("140");
    await page.getByRole("button", { name: "Add stock movement" }).click();
    await expect(page.getByText("The stock movement was recorded.")).toBeVisible();
    await expect(page.getByTestId("stock-quantity")).toHaveText("20 ks");

    const after = await addInventoryMove(request, created.id, {
      direction: "out",
      moved_on: day(),
      quantity: "5",
      price: "200",
    });
    expect(after.quantity).toBe("15.000");
    expect(after.average_cost).toBe("120.00");
    expect(after.purchase_value).toBe("1800.00");
    expect(after.moves.find((m) => m.quantity === "-5.000")?.margin).toBe("40.0");

    await page.reload();
    await expect(page.getByText("Average purchase price")).toBeVisible();
    await expect(page.getByText("CZK 120.00")).toBeVisible();
    await expect(page.getByText("40 % (CZK 80.00)")).toBeVisible();
  });

  test("adds a move in another currency, edits, duplicates and deletes moves", async ({
    page,
    request,
  }) => {
    const created = await createStockItem(request, { quantity: "5" });
    await app(request).expectOk("POST", "/settings/exchange-rates", {
      currency: "EUR",
      rate: "24.51",
    });
    await page.goto(`/inventory-items/${created.id}/moves/create`);
    await page.getByLabel(/^Quantity in ks/).fill("2");
    await page.getByLabel("Purchase currency").selectOption("EUR");
    await page.getByLabel(/^Purchase price per unit$|^Purchase price per unit\*$/).fill("5");
    const localPrice = page.getByLabel(/^Purchase price per unit in CZK/);
    await expect(localPrice).toHaveValue(amount("122.55"));
    await localPrice.clear();
    await expect(localPrice).toHaveValue("");
    await page.getByRole("button", { name: "Add stock movement" }).click();
    await expect(localPrice).toBeFocused();
    await expect(localPrice).toHaveJSProperty("willValidate", true);
    await localPrice.fill("125");
    await page.getByLabel("Private note").fill("eur in");
    await page.getByRole("button", { name: "Add stock movement" }).click();
    await expect(page.getByTestId("stock-quantity")).toHaveText("7 ks");

    const after = await item(request, created.id);
    const eur = after.moves.find((m) => m.quantity === "2.000")!;
    expect(eur).toMatchObject({ price: "125.00000", currency: "EUR", currency_price: "5.00" });
    expect(after.average_cost).toBe("107.14");

    const moves = page.getByRole("table", { name: "Stock movements" });
    const row = moves.getByRole("row", { name: /eur in/ });
    await expect(row).toContainText("CZK 125.00/ks");
    await row.getByRole("button", { name: "More actions" }).click();
    await page.getByRole("menuitem", { name: "Edit" }).click();
    await expect(
      page.getByRole("heading", { name: `Edit stock movement for ${created.name}` }),
    ).toBeVisible();
    await expect(page.getByRole("button", { name: "Issue" })).toHaveCount(0);
    await expect(page.getByLabel("Purchase currency")).toHaveValue("EUR");
    await page.getByLabel(/^Quantity in ks/).fill("3");
    await page.getByRole("button", { name: "Save changes" }).click();
    await expect(page.getByTestId("stock-quantity")).toHaveText("8 ks");

    await moves
      .getByRole("row", { name: /eur in/ })
      .getByRole("button", { name: "More actions" })
      .click();
    await page.getByRole("menuitem", { name: "Duplicate" }).click();
    await expect(
      page.getByRole("heading", { name: `New stock movement for ${created.name}` }),
    ).toBeVisible();
    await expect(page.getByLabel(/^Quantity in ks/)).toHaveValue(/^3([,.]0+)?$/);
    await expect(page.getByLabel(/^Purchase price per unit in CZK/)).toHaveValue(/^125([,.]0+)?$/);
    await page.getByRole("button", { name: "Add stock movement" }).click();
    await expect(page.getByTestId("stock-quantity")).toHaveText("11 ks");

    await moves.getByRole("row").nth(1).getByRole("button", { name: "More actions" }).click();
    await page.getByRole("menuitem", { name: "Delete" }).click();
    await expect(page.getByText("Delete this stock movement?")).toBeVisible();
    await page.getByRole("button", { name: "Delete" }).click();
    await expect(page.getByText("The stock movement was deleted.")).toBeVisible();
    await expect(page.getByTestId("stock-quantity")).toHaveText("8 ks");

    const res = await app(request).send("POST", `/inventory-items/${created.id}/moves`, {
      direction: "in",
      moved_on: day(),
      quantity: "1",
      currency: "EUR",
      price: "5",
    });
    expect((res.body as { code: string }).code, res.text).toBe("INVENTORY_NATIVE_PRICE_REQUIRED");
  });

  test("refuses to issue more than is in stock", async ({ page, request }) => {
    const created = await createStockItem(request, { quantity: "3" });
    await page.goto(`/inventory-items/${created.id}/moves/create`);
    await page.getByRole("button", { name: "Issue" }).click();
    await expect(page.getByLabel(/^Sale price per unit/)).toHaveValue(amount("200.00"));
    await page.getByLabel(/^Quantity/).fill("5");
    await page.getByRole("button", { name: "Add stock movement" }).click();

    await expect(page.getByText("This would bring stock below zero")).toBeVisible();
    expect((await item(request, created.id)).quantity).toBe("3.000");
  });

  test("filters low-stock and price-list items", async ({ page, request }) => {
    const low = await createStockItem(request, { quantity: "2", min_quantity: "5" });
    const service = await createInventoryItem(request, {
      kind: "price_list",
      name: unique("Montáž"),
      unit_name: "hod",
      retail_price: "500",
      supply_type: "service",
    });

    await page.goto("/inventory-items?filter=low_quantity");
    await expect(page.getByRole("link", { name: low.name })).toBeVisible();
    await expect(page.getByRole("link", { name: service.name })).toHaveCount(0);

    await page.getByRole("button", { name: /^Item filters/ }).click();
    await page.getByRole("menuitem", { name: /Price-list items/ }).click();
    await expect(page.getByRole("link", { name: service.name })).toBeVisible();
    await expect(page.getByRole("link", { name: low.name })).toHaveCount(0);
  });

  test("refreshes the filtered stock when another session records a movement", async ({
    page,
    request,
  }) => {
    const stock = await createStockItem(request, { quantity: "4" });
    const subscribed = page.waitForEvent("websocket").then((socket) =>
      socket.waitForEvent("framereceived", ({ payload }) => {
        const frame = payload.toString();
        return frame.includes("subscription_succeeded") && frame.includes("private-accounts.");
      }),
    );
    await page.goto("/inventory-items");
    await subscribed;
    await page.getByRole("searchbox", { name: "Search inventory" }).fill(stock.sku!);
    await expect(page).toHaveURL(/q=/);
    const row = page.getByRole("row", { name: new RegExp(stock.name) });
    await expect(row).toContainText("4 ks");

    await addInventoryMove(request, stock.id, { direction: "out", quantity: "1" });
    await expect(row).toContainText("3 ks", { timeout: 10_000 });
    await expect(page).toHaveURL(/q=/);
  });

  test("pages through a filtered catalogue and starts a new search on the first page", async ({
    page,
    request,
  }) => {
    const prefix = unique("Hosting");
    for (let n = 0; n <= 40; n++) {
      await app(request).expectOk("POST", "/inventory-items", {
        kind: "price_list",
        name: `${prefix} ${String(n).padStart(2, "0")}`,
        retail_price: "100",
      });
    }
    await page.goto(`/inventory-items?filter=price_list&q=${encodeURIComponent(prefix)}`);
    const first = page.getByRole("link", { name: `${prefix} 00` });
    const last = page.getByRole("link", { name: `${prefix} 40` });
    await expect(first).toBeVisible();
    await expect(last).toHaveCount(0);
    await page.getByRole("link", { name: "Next", exact: true }).click();
    await expect(last).toBeVisible();
    await expect(first).toHaveCount(0);
    await page.getByRole("searchbox", { name: "Search inventory" }).fill(`${prefix} 00`);
    await expect(first).toBeVisible();
    await expect(page).toHaveURL(/filter=price_list/);
    await expect(page).not.toHaveURL(/page=2/);
  });

  test("lists items with a filter menu, searches, archives and deletes", async ({
    page,
    request,
  }) => {
    const stock = await createStockItem(request, { quantity: "4" });
    const service = await createInventoryItem(request, {
      kind: "price_list",
      name: unique("Servis"),
      unit_name: "hod",
      retail_price: "500",
      retail_prices: [{ currency: "EUR", amount: "20" }],
    });

    await page.goto("/inventory-items");
    await page.getByRole("button", { name: /^Item filters/ }).click();
    const menu = page.getByRole("menu");
    await expect(menu.getByRole("menuitem", { name: /^All items\s*\d+ items?/ })).toBeVisible();
    await expect(
      menu.getByRole("menuitem", {
        name: /^Received items\s*\d+ items?.* in the last 30 days$/,
      }),
    ).toBeVisible();

    await page.keyboard.press("Escape");
    await page.getByRole("searchbox", { name: "Search inventory" }).fill(stock.sku!);
    await expect(page).toHaveURL(/q=/);
    const table = page.getByRole("table", { name: "Items overview" });
    await expect(table.getByRole("link", { name: stock.name })).toBeVisible();
    await expect(table.getByRole("link", { name: service.name })).toHaveCount(0);
    await expect(table.getByRole("row", { name: new RegExp(stock.name) })).toContainText("4 ks");
    await expect(table.getByRole("row", { name: new RegExp(stock.name) })).toContainText(
      "CZK 800.00",
    );

    await page.getByRole("button", { name: `More actions for ${stock.name}` }).click();
    await page.getByRole("menuitem", { name: "Archive" }).click();
    await expect(page.getByText("The item was archived.")).toBeVisible();
    await expect(table.getByRole("link", { name: stock.name })).toHaveCount(0);

    await page.goto("/inventory-items");
    await page.getByRole("link", { name: "Archived", exact: true }).click();
    await expect(page.getByRole("heading", { name: "Archived items" })).toBeVisible();
    await page
      .getByRole("row", { name: new RegExp(stock.name) })
      .getByRole("button", { name: "Unarchive" })
      .click();
    await expect(page.getByText("The item was unarchived.")).toBeVisible();
    expect((await item(request, stock.id)).archived).toBe(false);

    await page.goto(`/inventory-items?q=${encodeURIComponent(service.name)}`);
    await page.getByRole("button", { name: `More actions for ${service.name}` }).click();
    await page.getByRole("menuitem", { name: "Delete" }).click();
    await expect(page.getByText("Delete this item?")).toBeVisible();
    await page.getByRole("button", { name: "Delete" }).click();
    await expect(page.getByText("The item was deleted.")).toBeVisible();
  });

  test("receives several items at once from the batch form", async ({ page, request }) => {
    const a = await createStockItem(request, { quantity: "1" });
    const b = await createStockItem(request, { quantity: "1" });
    await page.goto("/inventory-batches/create");
    await expect(page.getByRole("heading", { name: "New stock movements" })).toBeVisible();
    for (const it of [a, b]) {
      await page.getByRole("button", { name: "Add item" }).click();
      await page.getByRole("combobox", { name: "Search inventory" }).fill(it.sku!);
      await page.getByRole("option", { name: new RegExp(it.name) }).click();
    }
    await page.getByLabel(`Quantity of ${b.name}`).fill("4");
    await page.getByLabel(`Currency for ${b.name}`).selectOption("EUR");
    await page.getByLabel(`Unit price of ${b.name}`, { exact: true }).fill("4");
    await page.getByLabel(`Unit price for ${b.name} in CZK`).fill("100");
    await page.getByRole("button", { name: "Receive items" }).click();

    await expect(page).toHaveURL(/\/inventory-moves$/);
    await expect(page.getByRole("link", { name: a.name })).toBeVisible();
    expect((await item(request, a.id)).quantity).toBe("2.000");
    const bAfter = await item(request, b.id);
    expect(bAfter.quantity).toBe("5.000");
    expect(bAfter.moves.find((m) => m.quantity === "4.000")).toMatchObject({
      price: "100.00000",
      currency: "EUR",
      currency_price: "4.00",
    });

    const row = page.getByRole("row", { name: new RegExp(b.name) });
    await expect(row).toContainText("+5 ks");
    await row.getByRole("button", { name: "Show movements" }).click();
    const moves = page.getByRole("table", { name: `Stock movements for ${b.name}` });
    await expect(moves.getByRole("row")).toHaveCount(3);
    await expect(moves).toContainText("CZK 100.00/ks");
    await page.getByRole("button", { name: "Hide movements" }).click();
    await expect(moves).toHaveCount(0);

    await page.goto("/inventory-batches/create");
    await page.getByRole("button", { name: "Issue" }).click();
    await page.getByRole("button", { name: "Add item" }).click();
    await page.getByRole("combobox", { name: "Search inventory" }).fill(a.sku!);
    await page.getByRole("option", { name: new RegExp(a.name) }).click();
    await expect(page.getByRole("button", { name: "Receive items" })).toHaveCount(0);
    await page.getByRole("button", { name: "Issue items" }).click();
    await expect(page).toHaveURL(/\/inventory-moves$/);
    expect((await item(request, a.id)).quantity).toBe("1.000");
  });

  test("moves overview switches months with the selects", async ({ page }) => {
    await page.goto("/inventory-moves?year=2025&month=3");
    await expect(page.getByLabel("Month", { exact: true })).toHaveValue("3");
    await expect(page.getByLabel("Year", { exact: true })).toHaveValue("2025");
    await expect(page.getByLabel("Year", { exact: true }).locator("option").first()).toHaveText(
      "2010",
    );
    await page.getByLabel("Month", { exact: true }).selectOption("11");
    await expect(page).toHaveURL(/month=11/);
    await expect(page.getByRole("link", { name: "Next month" })).toHaveAttribute(
      "href",
      /month=12/,
    );
    await page.getByRole("link", { name: "Next month" }).click();
    await expect(page.getByLabel("Month", { exact: true })).toHaveValue("12");
    await page.getByRole("link", { name: "Next month" }).click();
    await expect(page.getByLabel("Month", { exact: true })).toHaveValue("1");
    await expect(page.getByLabel("Year", { exact: true })).toHaveValue("2026");
    await page.getByRole("link", { name: "Previous month" }).click();
    await expect(page.getByLabel("Year", { exact: true })).toHaveValue("2025");
  });
});

test.describe("valuation of stock moves", () => {
  let acc: Account;

  test.beforeAll(async () => {
    acc = await createAccount("Sklad");
  });

  test.afterAll(async () => {
    await acc?.request.dispose();
  });

  const replay = async (openingAsReceipt: boolean) => {
    const { input } = cases.inventory;
    const created = await createInventoryItem(acc.request, {
      kind: "stock",
      name: `${input.name} ${openingAsReceipt ? "B" : "A"}`,
      sku: `PAR-${openingAsReceipt ? "B" : "A"}`,
      unit_name: input.unitName,
      quantity: String(openingAsReceipt ? 0 : input.quantity),
      purchase_price: String(input.purchasePrice),
      retail_price: String(input.retailPrice),
    });
    const opening = {
      direction: "in",
      movedOn: "2025-06-01",
      quantity: input.quantity,
      price: input.purchasePrice,
    };
    let stocked = created;
    for (const m of openingAsReceipt ? [opening, ...input.moves] : input.moves) {
      stocked = await addInventoryMove(acc.request, created.id, {
        direction: m.direction,
        moved_on: m.movedOn,
        quantity: String(m.quantity),
        price: String(m.price),
      });
    }
    const outMove = stocked.moves.find((m) => m.quantity.startsWith("-"))!;
    return {
      quantity: stocked.quantity,
      averageCost: stocked.average_cost,
      purchaseValue: stocked.purchase_value,
      saleValue: stocked.sale_value,
      margin: stocked.margin,
      marginAmount: stocked.margin_amount,
      outMoveMargin: outMove.margin,
    };
  };
  const f = cases.inventory.observed as Record<string, number>;
  const expected = {
    quantity: f.quantity!.toFixed(3),
    averageCost: money(f.averageCost!),
    purchaseValue: money(f.purchaseValue!),
    saleValue: money(f.saleValue!),
    margin: f.margin!.toFixed(1),
    marginAmount: money(f.marginAmount!),
    outMoveMargin: f.outMoveMargin!.toFixed(1),
  };

  test("values the stock at the moving average cost and computes margins", async () => {
    expect(await replay(false)).toEqual(expected);
  });

  test("values the same moves alike with the opening stock as the first receipt", async () => {
    expect(await replay(true)).toEqual(expected);
  });
});

test.describe("inventory on invoices", () => {
  test("a line picked from stock issues it; editing and deleting the invoice follow", async ({
    page,
    request,
  }) => {
    const stock = await createStockItem(request, { quantity: "13", retail_price: "250" });
    const subject = await createContact(request);
    await page.goto("/invoices/create");
    await page.getByRole("combobox", { name: "Client" }).fill(subject.name);
    await page.getByRole("option", { name: new RegExp(subject.name) }).click();
    await page.getByRole("button", { name: "From inventory" }).click();
    await page.getByRole("combobox", { name: "Search inventory" }).fill(stock.sku!);
    await page.getByRole("option", { name: new RegExp(stock.name) }).click();
    await expect(page.getByRole("textbox", { name: "Description" }).first()).toHaveValue(
      stock.name,
    );
    await expect(page.getByRole("textbox", { name: "Unit price" }).first()).toHaveValue(
      amount("250.00"),
    );
    await page.getByRole("textbox", { name: "Qty" }).first().fill("2");
    await page.getByRole("button", { name: "Create invoice", exact: true }).click();
    await expect(page).toHaveURL(/\/invoices\/\d+$/);
    const invoiceId = Number(page.url().split("/").pop());

    let current = await item(request, stock.id);
    expect(current.quantity).toBe("11.000");
    const issue = current.moves.find((m) => m.invoice_id === invoiceId)!;
    expect(issue).toMatchObject({ quantity: "-2.000", price: "250.00000" });

    await page.goto(`/inventory-items/${stock.id}`);
    await expect(page.getByText("Stock movement from document")).toBeVisible();

    const inv = await invoiceOf(request, invoiceId);
    await app(request).expectOk("PATCH", `/invoices/${invoiceId}`, {
      contact_id: inv.contact_id,
      issued_on: inv.issued_on,
      lines: [{ ...inv.lines[0], quantity: "3" }],
    });
    current = await item(request, stock.id);
    expect(current.quantity).toBe("10.000");
    expect(current.moves.filter((m) => m.invoice_id === invoiceId)).toEqual([
      expect.objectContaining({ id: issue.id, quantity: "-3.000" }),
    ]);

    await deleteInvoice(request, invoiceId);
    expect((await item(request, stock.id)).quantity).toBe("13.000");
    await app(request).expectOk("PUT", `/trashed-invoices/${invoiceId}`);
    expect((await item(request, stock.id)).quantity).toBe("10.000");
  });

  test("an invoice can't issue more than the stock", async ({ request }) => {
    const stock = await createStockItem(request, { quantity: "1" });
    const subject = await createContact(request);
    const res = await app(request).send("POST", "/invoices", {
      contact_id: subject.id,
      issued_on: day(),
      lines: [
        {
          name: stock.name,
          quantity: "2",
          unit_name: "ks",
          unit_price: "200",
          vat_rate: "0",
          inventory_item_id: stock.id,
        },
      ],
    });
    expect(res.status, res.text).toBe(400);
    expect((res.body as { code: string }).code).toBe("INVENTORY_BELOW_ZERO");
  });

  test("receives the stock an expense line picks and links the move to it", async ({
    page,
    request,
  }) => {
    const stock = await createStockItem(request, { quantity: "12", purchase_price: "120" });
    const expense = await createExpense(request, {
      lines: [
        line("100", stock.name, { quantity: "2", unit_name: "ks", inventory_item_id: stock.id }),
      ],
    });
    expect((await item(request, stock.id)).quantity).toBe("14.000");

    await page.goto(`/inventory-items/${stock.id}`);
    await page
      .getByRole("link", { name: `Stock movement from document ${expense.number}` })
      .click();
    await expect(page).toHaveURL(new RegExp(`/expenses/${expense.id}$`));
    await page.goto(`/expenses/${expense.id}/edit`);
    await page.getByLabel(/^Additional costs allocated/).fill("40,00");
    await page.getByRole("button", { name: "Save expense" }).click();
    await expect(page).toHaveURL(new RegExp(`/expenses/${expense.id}$`));
    expect((await item(request, stock.id)).average_cost).toBe("120.00");
  });

  test("suggests only items offered for invoices", async ({ request }) => {
    const name = unique("Jen náklady");
    await createInventoryItem(request, {
      kind: "price_list",
      name,
      retail_price: "10",
      suggest_for: "expenses",
    });
    const forInvoices = await inventorySuggestionsFor(request, "invoices", name);
    expect(forInvoices).toHaveLength(0);
    const forExpenses = await inventorySuggestionsFor(request, "expenses", name);
    expect(forExpenses.map((s) => s.name)).toEqual([name]);
  });
});

test.describe("stocktake and exports", () => {
  test("exports the stock as of a date and as CSV", async ({ request }) => {
    const stock = await createStockItem(request, { quantity: "7" });
    const get = (path: string) => request.get(path);

    const sheet = await get(`/inventory-stocktake?date=${day()}`);
    expect(sheet.headers()["content-type"]).toContain("spreadsheetml");
    const body = await sheet.body();
    expect(body.subarray(0, 2).toString()).toBe("PK");
    expect(zipText(body)).toContain(stock.sku!);

    const csv = await (await get("/inventory-export?filter=stock_items")).text();
    expect(csv.split("\n")[0]).toBe(
      "name,sku,article_number,article_number_type,quantity,unit_name,min_quantity,max_quantity,native_purchase_price,native_retail_price,supply_type,suggest_for,allow_below_zero",
    );
    expect(csv).toContain(`${stock.sku},,ian,7,ks`);
  });

  test("imports a counted stock back as correcting moves", async ({ page, request }) => {
    const stock = await createStockItem(request, { quantity: "7" });
    const newSku = unique("NEW").replace(/\s/g, "-");
    const csv = `name,sku,quantity,native_retail_price\n,${stock.sku},5,\n${unique("Nová")},${newSku},3,99\n`;
    await page.goto("/inventory-imports/create");
    await page.getByLabel("CSV file").setInputFiles({
      name: "sklad.csv",
      mimeType: "text/csv",
      buffer: Buffer.from(csv),
    });
    await page.getByRole("button", { name: "Upload file" }).click();
    await expect(page.getByText("Imported: 1 new, 1 updated items.").first()).toBeVisible();

    const updated = await item(request, stock.id);
    expect(updated.quantity).toBe("5.000");
    expect(updated.moves[0]).toMatchObject({ quantity: "-2.000" });
  });

  test("shows the stocktake and export pages and clears the price list", async ({
    page,
    request,
  }) => {
    await page.goto("/inventory-imports/create#stocktake");
    await expect(page.getByRole("heading", { level: 2, name: "Stocktake" })).toBeVisible();
    const stocktake = page.getByRole("region", { name: "Stocktake" });
    await expect(stocktake).toContainText(/XLSX.*name, sku.*quantity, unit_name/);

    await page.goto("/inventory-imports/create#export");
    await expect(page.getByRole("radio", { name: "Price-list items only" })).toBeVisible();
    await expect(page.getByRole("link", { name: "past exports" })).toHaveAttribute(
      "href",
      "/exports",
    );

    const stock = await createStockItem(request, { quantity: "1" });
    const service = await createInventoryItem(request, {
      kind: "price_list",
      name: unique("Delete"),
      retail_price: "1",
    });
    await page.goto("/inventory-imports/create");
    await expect(
      page.getByRole("heading", { name: "Import inventory items from CSV" }),
    ).toBeVisible();
    const section = page.getByRole("region", { name: "Delete inventory items" });
    await section.getByRole("button", { name: "Delete price-list items" }).click();
    await expect(page.getByText("Delete all price-list items?")).toBeVisible();
    await page.getByRole("button", { name: "Delete", exact: true }).click();
    await expect(page.getByText(/^Deleted: \d+\. Archived: 0\.$/)).toBeVisible();

    const gone = await request.get(`/inventory-items/${service.id}`);
    expect(gone.status()).toBe(404);
    expect((await item(request, stock.id)).quantity).toBe("1.000");
  });
});
