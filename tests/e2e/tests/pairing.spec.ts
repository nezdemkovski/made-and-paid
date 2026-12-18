import { expect, test } from "../fixtures/test";
import type { APIRequestContext } from "@playwright/test";

import { app, today, unique } from "../fixtures/app";
import { createBankAccount, updateLedger, uploadStatement } from "../fixtures/bank";
import { createContact } from "../fixtures/contacts";
import { createExpense, expenseOf } from "../fixtures/expenses";
import { createInvoice, invoiceOf } from "../fixtures/invoices";

type Movement = { id: number; amount: string; payment_reference: string | null; unpaired: boolean };
type Result = { imported: number; duplicates: number; paired: number; unpaired: number };

const pad = (s: string | number, n: number) => String(s).padStart(n, "0");
const right = (s: string, n: number) => s.padEnd(n, " ").slice(0, n);
const ddmmyy = () => {
  const [y, m, d] = today().split("-");
  return `${d}${m}${y!.slice(2)}`;
};
const record = (amount: number, vs: string, name: string, doc: number) =>
  [
    "075",
    pad("2000145399", 16),
    pad("190000123457", 16),
    pad(doc, 13),
    pad(Math.round(Math.abs(amount) * 100), 12),
    amount < 0 ? "1" : "2",
    pad(vs, 10),
    "00",
    "0800",
    "0308",
    pad("0", 10),
    ddmmyy(),
    right(name, 20),
    "0",
    "0203",
    ddmmyy(),
  ].join("");
const gpc = (lines: { amount: number; vs: string; name: string }[]) =>
  [
    `074${pad("2000145399", 16)}${right("Firma", 20)}${ddmmyy()}${"0".repeat(14)}+${"0".repeat(14)}+${"0".repeat(14)}0${"0".repeat(14)}0001${ddmmyy()}`,
    ...lines.map((l, i) => record(l.amount, l.vs, l.name, (Date.now() % 1e9) + i)),
  ].join("\r\n");

const newAccount = (request: APIRequestContext) =>
  createBankAccount(request, {
    name: unique("Account"),
    number: "2000145399/0800",
    currency: "CZK",
  });

const upload = async (
  request: APIRequestContext,
  accountId: number,
  name: string,
  content: string,
  mapping?: object,
) => {
  const result: Result = await uploadStatement(
    request,
    accountId,
    name,
    content,
    mapping as Record<string, number> | undefined,
  );
  return result;
};

const newInvoice = async (request: APIRequestContext, price: number) => {
  const subject = await createContact(request);
  return createInvoice(request, { contact_id: subject.id, price });
};

const freeVs = () => `9${String(Date.now()).slice(-8)}${Math.floor(Math.random() * 10)}`;

test.describe("payment pairing", () => {
  test("pairs a GPC statement with invoices by VS and amount", async ({ request }) => {
    const account = await newAccount(request);
    const invoice = await newInvoice(request, 1210);
    const stray = freeVs();

    const result = await upload(
      request,
      account.id,
      "vypis.gpc",
      gpc([
        { amount: 1210, vs: invoice.payment_reference, name: "Klient" },
        { amount: 500, vs: stray, name: "Neznámý" },
        { amount: -300, vs: "123", name: "Supplier" },
      ]),
    );
    expect(result).toMatchObject({ imported: 3, duplicates: 0, paired: 1, unpaired: 1 });
    expect((await invoiceOf(request, invoice.id)).status).toBe("paid");

    const listed = (await app(request).props("/bank/unpaired?direction=incoming")).movements;
    const unpaired = (Array.isArray(listed) ? listed : listed.data) as Movement[];
    expect(unpaired.some((m) => m.payment_reference === stray && m.amount === "500.00")).toBe(true);
  });

  test("skips lines imported before", async ({ request }) => {
    const account = await newAccount(request);
    const file = gpc([{ amount: 42, vs: freeVs(), name: "Někdo" }]);
    await upload(request, account.id, "a.gpc", file);
    const again = await upload(request, account.id, "a.gpc", file);
    expect(again).toMatchObject({ imported: 0, duplicates: 1 });
  });

  test("pairs within 1,99 Kč with haléřové vyrovnání", async ({ request }) => {
    const account = await newAccount(request);
    const invoice = await newInvoice(request, 193.6);
    const csv = `Datum;Částka;VS\n${today()};192,00;${invoice.payment_reference}\n`;
    const mapping = { date: 0, amount: 1, paymentReference: 2 };

    const off = await upload(request, account.id, "off.csv", csv, mapping);
    expect(off).toMatchObject({ paired: 0, unpaired: 1 });

    await updateLedger(request, account.id, { payment_adjustment: true });
    const on = await upload(
      request,
      account.id,
      "on.csv",
      csv.replace("192,00", "192,01"),
      mapping,
    );
    expect(on).toMatchObject({ paired: 1 });
    const paid = await invoiceOf(request, invoice.id);
    expect(paid.status).toBe("paid");
  });

  test("pairs outgoing payments with expenses when enabled", async ({ request }) => {
    const account = await newAccount(request);
    await updateLedger(request, account.id, { expense_pairing: true });
    const vs = freeVs();
    const expense = await createExpense(request, { price: 640, payment_reference: vs });

    const result = await upload(
      request,
      account.id,
      "out.gpc",
      gpc([{ amount: -640, vs, name: "Supplier" }]),
    );
    expect(result).toMatchObject({ paired: 1 });
    const detail = await expenseOf(request, expense.id);
    expect(detail.status).toBe("paid");
    expect(detail.payments).toHaveLength(1);
  });

  test("keeps a bank preview for the initiating tab across two other reads", async ({
    page,
    request,
  }) => {
    const account = await newAccount(request);
    const path = `/bank/accounts/${account.id}`;
    const imports: string[] = [];
    let previews = 0;
    page.on("request", (req) => {
      if (req.url().endsWith(path + "/statements")) imports.push(req.method());
      if (req.url().endsWith(path + "/statement-previews")) previews++;
    });
    await page.goto(path);
    await page.getByRole("button", { name: "Import statement" }).click();
    await page.route(
      `**${path}/statement-previews`,
      async (route) => {
        const response = await route.fetch({ maxRedirects: 0 });
        for (let read = 0; read < 2; read++) {
          const other = await app(page.request).page(path);
          expect(other.flash?.statementPreview).toBeUndefined();
        }
        await route.fulfill({ response });
      },
      { times: 1 },
    );
    await page.getByLabel("Statement file").setInputFiles({
      name: "vypis.csv",
      mimeType: "text/csv",
      buffer: Buffer.from("Datum;Objem;Zpráva\n01.12.2026;1500;Platba\n"),
    });
    await expect(page.getByText("Format: CSV")).toBeVisible();
    await expect(page.getByRole("button", { name: "Import", exact: true })).toBeEnabled();
    expect(previews).toBe(1);
    expect(imports).toEqual([]);
  });

  test("imports a CSV with mapped columns from the page", async ({ page, request }) => {
    const account = await newAccount(request);
    const note = unique("Payment");
    const csv = `Datum;Objem;Variabilní symbol;Název protiúčtu;Zpráva\n01.12.2026;"1 500,00";${freeVs()};Firma s.r.o.;${note}\n`;
    await page.goto(`/bank/accounts/${account.id}`);

    await page.getByRole("button", { name: "Import statement" }).click();
    await page
      .getByLabel("Statement file")
      .setInputFiles({ name: "vypis.csv", mimeType: "text/csv", buffer: Buffer.from(csv) });
    await expect(page.getByText("Format: CSV")).toBeVisible();
    await expect(page.getByLabel("Amount (signed)")).toHaveValue("1");
    await expect(page.getByLabel("Message / note")).toHaveValue("4");
    await page.getByRole("button", { name: "Import", exact: true }).click();

    await expect(
      page.getByRole("heading", { name: /The statement was imported. New transactions: 1/ }),
    ).toBeVisible();
    await expect(
      page.getByRole("row").filter({ hasText: note }).filter({ hasText: "Unmatched" }),
    ).toBeVisible();
  });

  test("pairs an unpaired payment by hand and resolves another", async ({ page, request }) => {
    const account = await newAccount(request);
    const invoice = await newInvoice(request, 800);
    const name = unique("Plátce");
    const other = unique("Dar");
    await upload(
      request,
      account.id,
      "manual.gpc",
      gpc([
        { amount: 800, vs: freeVs(), name },
        { amount: 50, vs: freeVs(), name: other },
      ]),
    );
    await page.goto("/bank/unpaired?direction=incoming");

    const row = page.getByRole("row").filter({ hasText: name });
    await row.getByRole("link", { name: "Unmatched" }).click();
    const search = page.getByLabel("Search by number, VS or name");
    await search.fill(invoice.number!);
    const choose = page.getByRole("button", { name: `Choose ${invoice.number}` });
    await expect(choose).toBeVisible();
    await search.fill("another document");
    expect(await choose.count()).toBe(0);
    await search.fill(invoice.number!);
    await choose.click();
    await expect(page.getByText("Payment matched.")).toBeVisible();
    await page.goto("/bank/unpaired?direction=incoming");
    await expect(page.getByRole("row").filter({ hasText: name })).toHaveCount(0);
    expect((await invoiceOf(request, invoice.id)).status).toBe("paid");

    await page
      .getByRole("row")
      .filter({ hasText: other })
      .getByRole("link", { name: "Unmatched" })
      .click();
    await page.getByRole("button", { name: "Mark as resolved" }).click();
    await expect(page.getByText("The payment was marked as resolved.")).toBeVisible();
    await page.goto("/bank/unpaired?direction=incoming");
    await expect(page.getByRole("row").filter({ hasText: other })).toHaveCount(0);
  });
});
