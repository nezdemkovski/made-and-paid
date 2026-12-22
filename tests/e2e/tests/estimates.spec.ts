import { expect, test } from "../fixtures/test";
import type { APIRequestContext } from "@playwright/test";

import { createAccount, pageFor } from "../fixtures/accounts";
import { addMonths, app, inDays, today, unique, uniqueEmail } from "../fixtures/app";
import { createContact } from "../fixtures/contacts";
import {
  cases,
  expectDocument,
  expectedOf,
  nonPayerBooks,
  offerEstimate,
  vatPayerBooks,
} from "../fixtures/document-cases";
import type { Books, Doc } from "../fixtures/document-cases";
import { createEstimate as storeEstimate, estimateOf, rejectEstimate } from "../fixtures/estimates";
import { expenseOf } from "../fixtures/expenses";
import { settledMails } from "../fixtures/mail";
import { uploadFile } from "../fixtures/uploads";

const CLIENT_EMAIL = uniqueEmail("poptavka");

const day = inDays;

const createEstimate = async (request: APIRequestContext, data: Record<string, unknown> = {}) => {
  const contact = await createContact(request, {
    name: unique("Poptávající"),
    email: CLIENT_EMAIL,
  });
  const estimate = await storeEstimate(request, {
    contact_id: contact.id,
    issued_on: day(),
    price: "8000",
    name: "Návrh loga",
    ...data,
  });
  return { ...estimate, number: estimate.number! } as typeof estimate & { number: string };
};

const upload = async (request: APIRequestContext, name: string) =>
  (await uploadFile(request, name)).file!;

test.describe("estimates", () => {
  test("creates an estimate valid for a month", async ({ page, request }) => {
    const contact = await createContact(request);
    await page.goto("/estimates/create");

    await page.getByRole("combobox", { name: "Client" }).fill(contact.name);
    await page.getByRole("option", { name: new RegExp(contact.name) }).click();
    await page.getByRole("textbox", { name: "Description" }).fill("Redesign webu");
    await page.getByRole("textbox", { name: "Unit price" }).fill("45 000");
    await page.getByRole("button", { name: "Create estimate" }).click();

    await expect(page).toHaveURL(/\/estimates\/\d+$/);
    await expect(page.getByRole("heading", { level: 1 })).toContainText(/Estimate NB\d{4}-\d{4}/);
    await expect(page.getByText(/^Issued \d/)).toBeVisible();
    await expect(page.getByText("Valid until", { exact: true })).toBeVisible();
    await expect(page.getByText("Issued by")).toBeVisible();
    const id = Number(page.url().split("/").pop());
    const estimate = await estimateOf(request, id);
    expect(estimate.expires_on.slice(0, 7)).toBe(addMonths(today(), 1).slice(0, 7));
    const pdf = await request.get(`/estimates/${id}/pdf`);
    expect(pdf.headers()["content-type"]).toBe("application/pdf");
  });

  test("keeps a cleared expiry visible until the user supplies a date", async ({
    page,
    request,
  }) => {
    const estimate = await createEstimate(request);
    await page.goto(`/estimates/${estimate.id}/edit`);
    const expiry = page.locator("#expiresOn");
    const save = page.getByRole("button", { name: "Save estimate" });
    await expiry.clear();
    await save.click();
    await expect(page.locator('[data-slot="field-error"]')).toBeVisible();
    await expect(expiry).toHaveValue("");
    expect((await estimateOf(request, estimate.id)).expires_on).toBe(estimate.expires_on);

    const newExpiry = day(10);
    await expiry.fill(newExpiry);
    await save.click();
    await expect(page).toHaveURL(new RegExp(`/estimates/${estimate.id}$`));
    expect((await estimateOf(request, estimate.id)).expires_on).toBe(newExpiry);
  });

  test("saves tags and client attachments typed on the form", async ({ page, request }) => {
    const estimate = await createEstimate(request);
    const tag = unique("nabidka").replace(/\W+/g, "-");
    await page.goto(`/estimates/${estimate.id}/edit`);

    await expect(page.getByRole("heading", { name: "Edit estimate" })).toBeVisible();
    await page.getByRole("button", { name: "Add tag" }).click();
    await page.getByRole("combobox", { name: "Tag name" }).fill(tag);
    await page.keyboard.press("Enter");
    await page.getByLabel("Choose files…").setInputFiles({
      name: "podklady.pdf",
      mimeType: "application/pdf",
      buffer: Buffer.from("%PDF-1.4\n"),
    });
    await expect(page.getByRole("link", { name: "podklady.pdf" })).toBeVisible();
    await page.getByRole("button", { name: "Save estimate" }).click();

    await expect(page).toHaveURL(new RegExp(`/estimates/${estimate.id}$`));
    await expect(page.getByText(tag, { exact: true })).toBeVisible();
    await expect(page.getByRole("link", { name: "podklady.pdf" })).toBeVisible();
    await page.goto("/estimates");
    const row = page
      .locator("div", {
        has: page.getByRole("link", { name: `Estimate number: ${estimate.number}` }),
      })
      .last();
    await expect(row.getByText(tag, { exact: true })).toBeVisible();
  });

  test("filters estimates by tag and attachment", async ({ page, request }) => {
    const tag = unique("hledat").replace(/\W+/g, "-");
    const file = await upload(request, "nabidka.pdf");
    const tagged = await createEstimate(request, { tags: [tag], attachment_ids: [file.id] });
    const plain = await createEstimate(request);
    const { tags } = (await app(request).props("/settings/tags")) as {
      tags: { id: number; name: string }[];
    };
    const tagId = tags.find((t) => t.name === tag)!.id;

    await page.goto(`/estimates?tag_ids[]=${tagId}&attachment=with`);

    await expect(
      page.getByRole("link", { name: `Estimate number: ${tagged.number}` }),
    ).toBeVisible();
    await expect(page.getByRole("link", { name: `Estimate number: ${plain.number}` })).toHaveCount(
      0,
    );
  });

  test("logs each change of state in the events", async ({ page, request }) => {
    const estimate = await createEstimate(request);
    await page.goto(`/estimates/${estimate.id}`);

    const send = page.getByRole("button", { name: "Send by email" });
    await expect(send).toBeVisible();
    await page.getByRole("button", { name: "Mark as ordered" }).click();
    await expect(page.getByText(/^Ordered \d/)).toBeVisible();
    await page.getByRole("button", { name: "Cancel order" }).click();
    await page.getByRole("button", { name: "Mark as rejected" }).click();
    await expect(page.getByText(/^Rejected \d/)).toBeVisible();
    await expect(send).toBeHidden();
    await page.getByRole("button", { name: "Undo rejection" }).click();
    await expect(page.getByRole("button", { name: "Mark as ordered" })).toBeVisible();

    await expect(send).toBeVisible();

    const events = page
      .locator("section")
      .filter({ has: page.getByRole("heading", { name: "Events" }) });
    for (const name of ["Ordered", "Order cancelled", "Estimate rejected", "Rejection cancelled"]) {
      await expect(events.getByText(new RegExp(`^${name}`))).toBeVisible();
    }
  });

  test("turns an ordered estimate into an invoice", async ({ page, request }) => {
    const estimate = await createEstimate(request);
    await page.goto("/estimates");
    await page.getByRole("button", { name: `More actions for ${estimate.number}` }).click();
    await page.getByRole("menuitem", { name: "Mark as ordered" }).click();
    await expect(page.getByText("The estimate was marked as ordered.")).toBeVisible();
    await expect(page).toHaveURL(new RegExp(`/estimates/${estimate.id}$`));
    await page.getByRole("link", { name: "Issue invoice" }).click();

    await expect(page.getByText("Návrh loga")).toBeVisible();
    await page.getByRole("button", { name: "Create invoice", exact: true }).click();

    await expect(page).toHaveURL(/\/invoices\/\d+$/);
    await expect(page.getByRole("link", { name: "From an estimate" })).toBeVisible();
    const invoiceId = Number(page.url().split("/").pop());
    const after = await estimateOf(request, estimate.id);
    expect(after.display_status).toBe("invoiced");
    expect(after.invoice_id).toBe(invoiceId);

    await page.goto(`/estimates/${estimate.id}`);
    await expect(page.getByText(/^Invoiced \d/)).toBeVisible();
    await expect(page.getByRole("heading", { name: "Related documents" })).toBeVisible();
    await expect(page.getByText(/^Estimate invoiced/)).toBeVisible();
  });

  test("duplicates an estimate into a prefilled form", async ({ page, request }) => {
    const estimate = await createEstimate(request);
    await page.goto(`/estimates/${estimate.id}`);

    await page.getByRole("button", { name: "More" }).click();
    await page.getByRole("menuitem", { name: "Duplicate" }).click();

    await expect(page).toHaveURL(new RegExp(`/estimates/create\\?from=${estimate.id}`));
    await expect(page.getByRole("textbox", { name: "Description" })).toHaveValue("Návrh loga");
    await page.getByRole("button", { name: "Create estimate" }).click();
    await expect(page).toHaveURL(/\/estimates\/\d+$/);
    expect(page.url()).not.toMatch(new RegExp(`/estimates/${estimate.id}$`));
  });

  test("rejects an estimate once", async ({ request }) => {
    const estimate = await createEstimate(request);

    const rejected = await rejectEstimate(request, estimate.id);

    expect(rejected.display_status).toBe("rejected");
    await expect(rejectEstimate(request, estimate.id)).rejects.toThrow(/ESTIMATE_STATE_UNCHANGED/);
  });

  test("lists an estimate past its validity as expired", async ({ page, request }) => {
    const estimate = await createEstimate(request, { issued_on: day(-40), expires_on: day(-1) });

    await page.goto("/estimates?filter=expired");

    await expect(
      page.getByRole("link", { name: `Estimate number: ${estimate.number}` }),
    ).toBeVisible();
  });

  test("shows the web estimate and records the client's visit", async ({ browser, request }) => {
    const file = await upload(request, "cenik.pdf");
    const estimate = await createEstimate(request, {
      price: "123.456",
      language: "en",
      attachment_ids: [file.id],
    });
    const context = await browser.newContext({ storageState: { cookies: [], origins: [] } });
    const page = await context.newPage();

    await page.goto(`/public/estimates/${estimate.token}`);

    await expect(
      page.getByRole("heading", { name: `Online estimate ${estimate.number}` }),
    ).toBeVisible();
    await expect(page.getByText("Návrh loga").first()).toBeVisible();
    await expect(page.getByText("CZK 123.456")).toBeVisible();
    await expect(page.frameLocator("iframe").locator("html")).toHaveAttribute("lang", "en");
    await expect(page.getByRole("link", { name: "cenik.pdf" })).toBeVisible();
    await expect(page.getByRole("button", { name: "Copy link" })).toHaveCount(0);
    await expect
      .poll(async () => (await estimateOf(request, estimate.id)).viewed_at)
      .not.toBeNull();
    await context.close();
  });

  test("marks an estimate as sent without an email", async ({ page, request }) => {
    const estimate = await createEstimate(request);
    await page.goto(`/estimates/${estimate.id}?dialog=email`);

    await page.getByRole("button", { name: "Only mark as sent" }).click();

    await expect(page).toHaveURL(new RegExp(`/estimates/${estimate.id}$`));
    await expect(page.getByText(/^Sent \d/)).toBeVisible();
    await expect(page.getByText(/^Estimate sent/)).toBeVisible();
    await page.goto(`/estimates/${estimate.id}?dialog=email`);
    await expect(page.getByRole("button", { name: "Send email" })).toBeVisible();
    await expect(page.getByRole("button", { name: "Only mark as sent" })).toBeHidden();
  });

  test("sends an estimate by email", async ({ page, request }) => {
    const estimate = await createEstimate(request);
    await page.goto(`/estimates/${estimate.id}?dialog=email`);

    await expect(page.getByLabel("Subject")).toHaveValue("Nabídka č. #no#");
    await page.getByRole("button", { name: "Send email" }).click();

    await expect(page).toHaveURL(new RegExp(`/estimates/${estimate.id}$`));
    await expect(page.getByText(/^Sent \d/)).toBeVisible();
    const mails = (
      await settledMails(CLIENT_EMAIL, (items) =>
        items.some((m) => m.subject === `Nabídka č. ${estimate.number}`),
      )
    ).filter((m) => m.subject === `Nabídka č. ${estimate.number}` && m.to.includes(CLIENT_EMAIL));
    expect(mails).toHaveLength(1);
    expect(mails[0]?.text).toContain("PDF v příloze");
    expect(mails[0]?.attachments).toHaveLength(1);
  });

  test("moves an estimate to the trash and back", async ({ page, request }) => {
    const estimate = await createEstimate(request);
    await page.goto(`/estimates/${estimate.id}`);

    await page.getByRole("button", { name: "More" }).click();
    await page.getByRole("menuitem", { name: "Delete" }).click();
    await expect(page).toHaveURL(/\/estimates$/);
    await page.goto("/trashed-estimates");
    await page
      .getByRole("listitem")
      .filter({ hasText: estimate.number })
      .getByRole("button", { name: "Restore" })
      .click();

    await expect(page.getByRole("link", { name: estimate.number })).toHaveCount(0);
    const restored = await estimateOf(request, estimate.id);
    expect(restored.deleted_at).toBeNull();
  });
});

test("hides the VAT column and price mode from a non-VAT payer, as the invoice form does", async ({
  browser,
}) => {
  const nonPayer = await pageFor(browser, await createAccount("Neplátce nabídky"));
  await nonPayer.goto("/estimates/create");
  await expect(nonPayer.getByRole("textbox", { name: "Unit price" })).toBeVisible();
  await expect(nonPayer.getByText("VAT %", { exact: true })).toHaveCount(0);
  await expect(nonPayer.getByText("Prices entered")).toHaveCount(0);
  await nonPayer.context().close();

  const payer = await pageFor(
    browser,
    await createAccount("Plátce nabídky", {
      vat_mode: "vat_payer",
      identities: [{ type: "cz-ico", code: "12345679" }],
      vat_no: "CZ12345679",
    }),
  );
  await payer.goto("/estimates/create");
  await expect(payer.getByText("VAT %", { exact: true })).toBeVisible();
  await expect(payer.getByText("Prices entered")).toBeVisible();
  await payer.setViewportSize({ width: 320, height: 750 });
  await expect(payer.getByText("VAT rate", { exact: true })).toBeVisible();
  await expect(payer.getByRole("combobox", { name: "VAT rate" })).toBeVisible();
  await payer.context().close();
});

for (const [payer, openBooks] of [
  ["a non-VAT payer", nonPayerBooks],
  ["a VAT payer", vatPayerBooks],
] as const) {
  test.describe(`totals of ${payer}'s estimates`, () => {
    test.describe.configure({ mode: "default" });

    let books: Books;
    const estimates: Record<string, Doc> = {};

    test.beforeAll(async () => {
      test.setTimeout(120_000);
      books = await openBooks();
      for (const c of cases.estimates) estimates[c.key] = await offerEstimate(books, c);
    });

    test.afterAll(async () => {
      await books?.request.dispose();
    });

    for (const c of cases.estimates) {
      test(c.title, () => {
        expectDocument(estimates[c.key]!, { ...expectedOf(c), totalLocal: undefined });
      });
    }
  });
}

test("a non-VAT payer enters VAT on an expense but not on an estimate", async ({ browser }) => {
  const books = await nonPayerBooks();
  const page = await pageFor(browser, books);
  await page.goto("/expenses/create");
  await page.getByRole("textbox", { name: "Unit price" }).fill("1000");
  await expect(page.getByRole("combobox", { name: "VAT rate" })).toHaveValue("21");
  await page.getByRole("button", { name: "Add expense" }).click();
  await expect(page).toHaveURL(/\/expenses\/\d+$/);
  const expense = await expenseOf(books.request, Number(page.url().split("/").pop()));

  await page.goto("/estimates/create");
  await page.getByRole("combobox", { name: "Client" }).fill(cases.parties.asseco!.name!);
  await page.getByRole("option", { name: new RegExp(cases.parties.asseco!.name!) }).click();
  await page.getByRole("textbox", { name: "Description" }).fill("Návrh");
  await page.getByRole("textbox", { name: "Unit price" }).fill("1000");
  await expect(page.getByRole("combobox", { name: "VAT rate" })).toHaveCount(0);
  await page.getByRole("button", { name: "Create estimate" }).click();
  await expect(page).toHaveURL(/\/estimates\/\d+$/);
  const estimate = await estimateOf(books.request, Number(page.url().split("/").pop()));
  await page.context().close();
  await books.request.dispose();

  expect([expense.total, estimate.total]).toEqual(["1210.00", "1000.00"]);
});
