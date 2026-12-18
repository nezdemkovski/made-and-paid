import { expect, test } from "../fixtures/test";

import type { APIRequestContext } from "@playwright/test";

import { createBankAccount } from "../fixtures/bank";
import { unique } from "../fixtures/app";
import { createContact } from "../fixtures/contacts";
import { createInvoice } from "../fixtures/invoices";

const invoiceOnAccount = async (request: APIRequestContext) => {
  const name = unique("Account");
  const account = await createBankAccount(request, {
    name,
    number: "2000145399/0800",
    currency: "CZK",
  });
  const subject = await createContact(request);
  const invoice = await createInvoice(request, {
    contact_id: subject.id,
    bank_account_id: account.id,
    price: "2400",
    name: "Webdesign",
  });
  return { ...invoice, number: invoice.number! };
};

test.describe("web invoice", () => {
  test("shows the payment details with copy buttons and the QR payment", async ({
    browser,
    request,
  }) => {
    const invoice = await invoiceOnAccount(request);
    const context = await browser.newContext({ storageState: { cookies: [], origins: [] } });
    const page = await context.newPage();

    await page.goto(`/public/invoices/${invoice.token}`);

    await expect(page.getByText("Payment methods")).toBeVisible();
    await expect(page.getByText("2000145399", { exact: true })).toBeVisible();
    await expect(page.getByText("0800", { exact: true })).toBeVisible();
    await expect(page.getByRole("button", { name: "Copy Bank code" })).toBeVisible();
    await expect(page.getByRole("button", { name: "Copy Amount (CZK)" })).toBeVisible();
    await expect(page.getByRole("img", { name: "QR payment" })).toBeVisible();
    await expect(page.getByRole("button", { name: "Copy link" })).toBeVisible();
    await expect(page.getByRole("link", { name: "ISDOC" })).toBeVisible();
    await expect(page.getByRole("link", { name: "Peppol UBL" })).toBeVisible();
    await context.close();
  });

  test("downloads the invoice as ISDOC, Peppol UBL and its QR payment string", async ({
    request,
  }) => {
    const invoice = await invoiceOnAccount(request);
    const base = `/public/invoices/${invoice.token}`;

    const ubl = await request.get(`${base}/exports/peppol-ubl`);
    expect(ubl.status()).toBe(200);
    expect(ubl.headers()["content-disposition"]).toContain(`${invoice.number}-ubl.xml`);
    const xml = await ubl.text();
    expect(xml).toContain("urn:fdc:peppol.eu:2017:poacc:billing:3.0");
    expect(xml).toContain(`<cbc:ID>${invoice.number}</cbc:ID>`);

    const isdoc = await request.get(`${base}/exports/isdoc`);
    expect(isdoc.status()).toBe(200);
    expect(await isdoc.text()).toContain('<Invoice xmlns="http://isdoc.cz/namespace/2013"');

    const spayd = await request.get(`${base}/spayd`);
    expect(spayd.headers()["content-type"]).toContain("application/x-shortpaymentdescriptor");
    expect(await spayd.text()).toMatch(/^SPD\*1\.0\*ACC:CZ\d+.*\*AM:2400\.00\*CC:CZK\*PT:IP\*/);
  });
});
