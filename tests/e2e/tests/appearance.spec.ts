import { expect, test } from "../fixtures/test";
import type { Page } from "@playwright/test";

import { ACCOUNT_PASSWORD, createAccount, pageFor } from "../fixtures/accounts";
import type { Account } from "../fixtures/accounts";
import { app } from "../fixtures/app";
import { createContact } from "../fixtures/contacts";
import { line } from "../fixtures/documents";
import { createInvoice } from "../fixtures/invoices";
import { createBankAccount } from "../fixtures/bank";
import { appearanceOf, updateAppearance } from "../fixtures/settings";

test.describe.configure({ mode: "serial" });

let acc: Account;
let page: Page;
let subjectId: number;

const PNG = Buffer.from(
  "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8BQDwAEhQGAhKmMIQAAAABJRU5ErkJggg==",
  "base64",
);

const invoice = (data: Record<string, unknown> = {}) =>
  createInvoice(acc.request, {
    contact_id: subjectId,
    lines: [line("550", "Malování zdí", { quantity: "10", unit_name: "hodin" })],
    ...data,
  });

const html = async (id: number) => (await acc.request.get(`/invoices/${id}/html`)).text();

type PublicInvoice = { otherInvoices: { number: string }[]; history: string; paymentCode: string };
const publicInvoice = async (token: string) =>
  (await app(acc.request).props(`/public/invoices/${token}`)) as unknown as PublicInvoice;

test.beforeAll(async ({ browser }) => {
  acc = await createAccount("Invoice appearance", {
    street: "U Testa 1",
    city: "Praha",
    zip: "132 00",
  });
  await createBankAccount(
    acc.request,
    {
      name: "Account",
      number: "2000145399/0800",
      currency: "CZK",
      is_default: true,
    },
    ACCOUNT_PASSWORD,
  );
  subjectId = (await createContact(acc.request, { name: "Žluťoučký kůň s.r.o.", country: "CZ" }))
    .id;
  page = await pageFor(browser, acc);
});

test.afterAll(async () => {
  await page.context().close();
  await acc.request.dispose();
});

test("keeps the settings header in place when choosing a logo or stamp", async () => {
  await page.goto("/settings/appearance");
  const heading = page.getByRole("dialog").getByRole("heading", { level: 1 });
  await expect(heading).toBeInViewport();
  for (const name of ["Logo", "Stamp and signature"]) {
    const trigger = page.getByText(name, { exact: true });
    await trigger.scrollIntoViewIfNeeded();
    const top = await heading.evaluate((el) => el.getBoundingClientRect().top);
    const chooser = page.waitForEvent("filechooser");
    await trigger.click();
    const picker = await chooser;
    expect(await heading.evaluate((el) => el.getBoundingClientRect().top)).toBeCloseTo(top);
    await picker.setFiles([]);
  }
});

test("picks a layout with a header background and compact lines, with a live preview", async () => {
  await page.goto("/settings/appearance");
  await expect(page.getByRole("radio", { name: "Choose look Folio" })).toHaveAttribute(
    "aria-checked",
    "true",
  );
  await expect(page.getByRole("radiogroup", { name: "Header background" })).toHaveCount(0);

  await page.getByRole("radio", { name: "Choose look Studio" }).click();
  await expect(
    page.frameLocator('iframe[title="Invoice preview"]').locator(".l-studio"),
  ).toBeVisible();
  await page.getByRole("radio", { name: "Choose look Flare" }).click();
  await page.getByRole("radio", { name: "Background 3" }).click();
  await page.getByRole("button", { name: "Compact" }).click();
  const preview = page.frameLocator('iframe[title="Invoice preview"]');
  await expect(preview.getByText("Částka k úhradě")).toBeVisible();
  await expect(preview.locator(".lines--condensed")).toHaveCount(1);
  await page.getByRole("button", { name: "Save" }).click();
  await expect(page.getByText("The document appearance was saved.").first()).toBeVisible();

  const { appearance } = await appearanceOf(acc.request);
  expect(appearance.theme).toBe("flare");
  expect(appearance).toMatchObject({ header_cover: "cover-3", condensed_lines: true });

  const inv = await invoice();
  expect(inv.theme).toBe("flare");
  const sheet = await html(inv.id);
  expect(sheet).toContain("l-flare");
  expect(sheet).toContain("lines--condensed");
});

test("Fineprint puts the supplier in the footer under the chosen thanks", async () => {
  await page.goto("/settings/appearance");
  await page.getByRole("radio", { name: "Choose look Fineprint" }).click();
  await page.getByRole("button", { name: "Thank you" }).click();
  await page.getByRole("button", { name: "Save" }).click();
  await expect(page.getByText("The document appearance was saved.").first()).toBeVisible();
  const sheet = await html((await invoice()).id);
  expect(sheet).toContain("l-fineprint");
  expect(sheet).toContain('<h2 class="foot-title">Děkujeme</h2>');
});

test("prints the uploaded stamp and signature without losing an unfinished layout", async () => {
  await page.goto("/settings/appearance");
  const pending = page.getByRole("radio", { name: "Choose look Fern" });
  await pending.click();
  await page
    .getByLabel("Stamp and signature")
    .setInputFiles({ name: "podpis.png", mimeType: "image/png", buffer: PNG });
  await expect(page.getByText("Stamp and signature saved.").first()).toBeVisible();
  await expect(page.getByRole("img", { name: "Stamp and signature" })).toBeVisible();
  await expect(pending).toHaveAttribute("aria-checked", "true");
  await page.getByRole("button", { name: "Undo changes" }).click();
  await expect(page.getByRole("radio", { name: "Choose look Fineprint" })).toHaveAttribute(
    "aria-checked",
    "true",
  );
  await expect(page.getByRole("button", { name: "Save" })).toHaveCount(0);
  const { signature } = await appearanceOf(acc.request);
  expect(signature?.name).toBe("podpis.png");
  expect(await html((await invoice()).id)).toContain(
    'class="signature"><img src="data:image/png;base64,',
  );
});

test("sets the QR message, CZK totals, web invoice history and PDF name", async () => {
  const first = await invoice();
  await page.goto("/settings/appearance");
  await page.getByRole("link", { name: "QR codes & PDF", exact: true }).click();
  await expect(page).toHaveURL(/\/appearance\?tab=options/);
  await page.getByRole("radio", { name: '"QRPLATBA"' }).first().click();
  await page.getByRole("radio", { name: "Do not show" }).click();
  await page.getByRole("radio", { name: /^\d{4}-0001\.pdf$/ }).click();
  await page.getByRole("button", { name: "Save" }).click();
  await expect(page.getByText("The document appearance was saved.").first()).toBeVisible();

  await expect(page).toHaveURL(/\/appearance\?tab=options$/);
  const second = await invoice();
  const pub = await publicInvoice(second.token);
  expect(pub.history).toBe("none");
  expect(pub.otherInvoices).toEqual([]);
  expect(pub.paymentCode).toContain("MSG:QRPLATBA");

  await updateAppearance(acc.request, {
    webinvoice_history: "last_5",
    invoice_qr_message: "client_name",
  });
  const again = await publicInvoice(second.token);
  expect(again.otherInvoices.map((o) => o.number)).toContain(first.number);
  expect(again.paymentCode).toBe(pub.paymentCode);
  expect((await publicInvoice(first.token)).paymentCode).toContain("MSG:ZLUTOUCKY KUN S.R.O.");

  const pdf = await acc.request.get(`/invoices/${second.id}/pdf?download=true`);
  expect(pdf.headers()["content-disposition"]).toContain(`filename="${second.number}.pdf"`);
  await updateAppearance(acc.request, { pdf_name_with_slug: true });
  const named = await acc.request.get(`/invoices/${second.id}/pdf?download=true`);
  expect(named.headers()["content-disposition"]).toContain(
    `filename="invoice-appearance-s-r-o-${second.number}.pdf"`,
  );

  const eur = await invoice({ currency: "EUR", exchange_rate: "24.5" });
  expect(await html(eur.id)).toContain("(kurz 24,5 / 1 EUR)");
});
