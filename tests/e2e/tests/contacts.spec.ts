import { expect, test } from "../fixtures/test";
import type { APIRequestContext } from "@playwright/test";

import { app, inDays, unique } from "../fixtures/app";
import { contactOf, createContact, updateContact } from "../fixtures/contacts";
import { line as documentLine } from "../fixtures/documents";
import { createEstimate } from "../fixtures/estimates";
import { createExpense } from "../fixtures/expenses";
import { cancelInvoice, createInvoice, invoiceOf, payInvoice } from "../fixtures/invoices";
import { findContacts } from "../fixtures/search";

const createSubject = (request: APIRequestContext, name?: string) =>
  createContact(request, name ? { name } : {});

const daysAgo = (n: number) => inDays(-n);

const plainSubject = (request: APIRequestContext, name = unique("Contact")) =>
  createContact(request, { name, street: null, city: null, zip: null, identities: [] });

const invoiceOn = (request: APIRequestContext, contact_id: number, issued_on: string) =>
  createInvoice(request, { contact_id, issued_on, name: "Konzultace", price: "1000" });

test.describe("contact overrides", () => {
  test("changing a domestic contact to a foreign one clears registry updates", async ({
    page,
    request,
  }) => {
    const contact = await createContact(request, { update_from_ares: true });
    await page.goto(`/contacts/${contact.id}/edit`);
    await page.getByRole("button", { name: "More options" }).click();
    const registry = page.locator("#s-update_from_ares");
    await expect(registry).toHaveValue("on");
    await page.locator("#s-country").selectOption("DE");
    await expect(registry).toHaveCount(0);
    await page.getByRole("button", { name: "Save contact" }).click();
    await expect(page).toHaveURL(`/contacts/${contact.id}`);
    expect(await contactOf(request, contact.id)).toMatchObject({
      country: "DE",
      update_from_ares: null,
    });
  });

  test("saves per-contact email settings and texts in the form", async ({ page, request }) => {
    const s = await createSubject(request);
    await page.goto(`/contacts/${s.id}/edit`);
    await page.getByRole("button", { name: "More options" }).click();

    await page.getByLabel("Update from ARES").selectOption("off");
    await page.getByLabel("Send due date reminders").selectOption({ label: "No" });
    await page.getByLabel("Invoice PDF in email").selectOption({ label: "Yes" });
    await page.getByLabel("Invoice history").selectOption({ label: "Last 5" });
    await page.getByLabel("Payment terms", { exact: true }).selectOption({ label: "Other…" });
    await page.getByLabel("Days until due").fill("21");
    await page.getByLabel("Send a copy to").fill("a@firma.cz, b@firma.cz");
    await page.getByRole("button", { name: "Thank you" }).click();
    await page.getByRole("textbox", { name: "Thank you" }).fill("Děkujeme za platbu faktury #no#.");
    await page.getByRole("button", { name: "Save contact" }).click();
    await expect(page).toHaveURL(new RegExp(`/contacts/${s.id}$`));

    const saved = await contactOf(request, s.id);
    expect(saved).toMatchObject({
      update_from_ares: false,
      due_reminders: false,
      pdf_attachments: true,
      overdue_reminders: null,
      webinvoice_history: "last_5",
      due: 21,
      email_copy: "a@firma.cz, b@firma.cz",
      thank_you_email_text: "Děkujeme za platbu faktury #no#.",
    });

    await page.goto(`/contacts/${s.id}/edit`);
    await page.getByRole("button", { name: "More options" }).click();
    await page.getByLabel("Payment terms", { exact: true }).selectOption("");
    await page.getByLabel("Send a copy to").fill("");
    await page.getByRole("button", { name: "Save contact" }).click();
    await expect(page).toHaveURL(new RegExp(`/contacts/${s.id}$`));
    expect(await contactOf(request, s.id)).toMatchObject({
      due: null,
      email_copy: null,
      webinvoice_history: "last_5",
    });
  });

  test("allows at most three email copies", async ({ request }) => {
    const s = await createSubject(request);
    const res = await updateContact(request, s.id, {
      email_copy: "a@x.cz, b@x.cz, c@x.cz, d@x.cz",
    });
    expect(res.status).toBe(422);
    expect(res.text).toContain("up to three email addresses");
  });

  test("a fixed variable symbol goes on the contact's new invoices", async ({ request }) => {
    const s = await createSubject(request);
    await updateContact(request, s.id, { payment_reference: "778899" });
    const inv = await invoiceOn(request, s.id, daysAgo(0));
    expect(inv.payment_reference).toBe("778899");
  });
});

test.describe("contact delete and merge", () => {
  test("refuses to delete a contact with invoices", async ({ page, request }) => {
    const s = await createSubject(request);
    await createInvoice(request, { contact_id: s.id });
    await page.goto(`/contacts/${s.id}`);

    await page.getByRole("button", { name: "More", exact: true }).click();
    await page.getByRole("menuitem", { name: "Delete contact" }).click();
    await page.getByRole("button", { name: "Delete" }).click();

    await expect(page.getByText("The contact has documents and can't be deleted.")).toBeVisible();
    await expect(page).toHaveURL(new RegExp(`/contacts/${s.id}$`));
  });

  test("deletes a contact without documents", async ({ page, request }) => {
    const s = await createSubject(request);
    await page.goto(`/contacts/${s.id}`);
    await page.getByRole("button", { name: "More", exact: true }).click();
    await page.getByRole("menuitem", { name: "Delete contact" }).click();
    await page.getByRole("button", { name: "Delete" }).click();
    await expect(page).toHaveURL(/\/contacts$/);
  });

  test("merges a contact with the same name and moves its invoices", async ({ page, request }) => {
    const name = unique("Dvojník s.r.o.");
    const keep = await plainSubject(request, name);
    const other = await plainSubject(request, name);
    const inv = await createInvoice(request, { contact_id: other.id });

    await page.goto(`/contacts/${keep.id}`);
    await page.getByRole("button", { name: "More", exact: true }).click();
    await page.getByRole("menuitem", { name: "Merge with…" }).click();
    await expect(page.getByRole("heading", { name: "Merge contacts" })).toBeVisible();
    await expect(page.getByTestId("merge-card")).toHaveCount(2);

    const merge = page.getByRole("button", { name: "Merge contacts" });
    await page.keyboard.press("ControlOrMeta+k");
    await expect(merge).toBeVisible();
    await merge.click();
    const question = page.getByRole("region", { name: /Merge the contacts/ });
    await expect(page.locator('[role="dialog"], [role="alertdialog"]')).toHaveCount(1);
    await expect(question).toContainText(`ID ${other.id} → ${keep.name} · ID ${keep.id}`);
    await page.keyboard.press("Escape");
    await expect(question).toHaveCount(0);
    await expect(merge).toBeFocused();
    await merge.click();
    await question.getByRole("button", { name: "Merge contacts" }).click();
    await expect(page).toHaveURL(new RegExp(`/contacts/${keep.id}$`));
    await expect(page.getByText("Contacts merged.")).toBeVisible();

    const moved = await invoiceOf(request, inv.id);
    expect(moved.contact_id).toBe(keep.id);
    const res = await request.get(`/contacts/${other.id}`);
    expect(res.status()).toBe(404);
  });

  test("says when there is nothing to merge", async ({ page, request }) => {
    const s = await plainSubject(request, unique("Jedinečná firma"));
    await page.goto(`/contacts/${s.id}`);
    await page.getByRole("button", { name: "More", exact: true }).click();
    await page.getByRole("menuitem", { name: "Merge with…" }).click();
    await expect(
      page.getByText("No other contact matches this name or registration number."),
    ).toBeVisible();
  });
});

test.describe("contacts import and export", () => {
  test("imports contacts from a semicolon CSV", async ({ page, request }) => {
    const a = unique("Import Alfa");
    const b = "X";
    const csv = `name;city;type;due;email_copy\n${a};Brno;supplier;30;x@y.cz\n"${b}";"Ostrava";;;\n`;
    await page.goto("/contact-imports/create");
    await page.getByLabel("CSV file").setInputFiles({
      name: "kontakty.csv",
      mimeType: "text/csv",
      buffer: Buffer.from(csv),
    });
    await page.getByRole("button", { name: "Semicolon" }).click();
    await page.getByRole("button", { name: "Upload file" }).click();

    await expect(page.getByText("Contacts imported: 2").first()).toBeVisible();
    const list = await findContacts(request, a);
    expect(list).toEqual([expect.objectContaining({ name: a, type: "supplier", due: 30 })]);
  });

  test("rejects the whole file with row-numbered errors", async ({ page, request }) => {
    const ok = unique("Import OK");
    const csv = `name,type\n${ok},customer\n,customer\n${unique("Import Z")},nobody\n`;
    await page.goto("/contact-imports/create");
    await page.getByLabel("CSV file").setInputFiles({
      name: "kontakty.csv",
      mimeType: "text/csv",
      buffer: Buffer.from(csv),
    });
    await page.getByRole("button", { name: "Upload file" }).click();

    await expect(page.getByText("Contact import failed")).toBeVisible();
    await expect(page.getByText("Row 3 / name – The name field is required.")).toBeVisible();
    await expect(page.getByText("Row 4 / type – The selected type is invalid.")).toBeVisible();
    const list = await findContacts(request, ok);
    expect(list).toHaveLength(0);
  });

  test("exports contacts as CSV, XML and vCard", async ({ request }) => {
    const name = unique("Export, s.r.o.");
    await createSubject(request, name);
    const get = (format: string) => request.get(`/contact-exports/${format}`);

    const csv = await (await get("csv")).text();
    expect(csv.split("\n")[0]).toBe(
      "name,street,city,zip,country,registration_no,vat_no,identities,bank_account,iban,web,payment_reference,full_name,phone,email,email_copy,private_note,type,due,currency,language",
    );
    expect(csv).toContain(`"${name}",Testovací 1,Praha`);
    expect(await (await get("xml")).text()).toContain(`<name>${name}</name>`);
    expect(await (await get("vcf")).text()).toContain("BEGIN:VCARD");
  });

  test("titles the import page, offers a sample file and three export formats", async ({
    page,
  }) => {
    await page.goto("/contact-imports/create");
    await expect(page.getByRole("heading", { name: "Import contacts from CSV" })).toBeVisible();
    await expect(page.getByRole("link", { name: "Download a sample file" })).toHaveAttribute(
      "href",
      /^data:text\/csv/,
    );

    await page.goto("/contacts/export");
    for (const format of ["CSV", "XML", "vCard"]) {
      await expect(page.getByRole("link", { name: format, exact: true })).toBeVisible();
    }
  });
});

test.describe("contacts overview", () => {
  test("lists a contact invoiced regularly but not lately", async ({ page, request }) => {
    const s = await createSubject(request, unique("Spící klient"));
    await invoiceOn(request, s.id, daysAgo(200));
    await invoiceOn(request, s.id, daysAgo(170));

    await page.goto("/contacts/lately-uninvoiced");
    await expect(
      page.getByRole("heading", { name: "Customers you haven’t invoiced lately" }),
    ).toBeVisible();
    await expect(page.getByRole("link", { name: s.name })).toBeVisible();
  });

  test("does not list a contact invoiced recently", async ({ request }) => {
    const s = await createSubject(request, unique("Aktivní klient"));
    await invoiceOn(request, s.id, daysAgo(40));
    await invoiceOn(request, s.id, daysAgo(5));
    const list = (await app(request).props("/contacts/lately-uninvoiced")).contacts as {
      id: number;
    }[];
    expect(list.map((r) => r.id)).not.toContain(s.id);
  });

  test("shows recently added contacts on the overview", async ({ page, request }) => {
    const s = await createSubject(request, unique("Nováček"));
    const overview = (await app(request).props("/contacts/overview")) as {
      recent: { id: number }[];
    };
    await page.goto("/contacts/overview");
    await expect(page.getByText("Recently added contacts")).toBeVisible();
    expect(overview.recent.length).toBeLessThanOrEqual(5);
    expect(overview.recent[0]!.id).toBeGreaterThanOrEqual(s.id);
  });

  test("shows the contact's events and offers a vCard", async ({ page, request }) => {
    const s = await createSubject(request);
    await createInvoice(request, { contact_id: s.id });
    await page.goto(`/contacts/${s.id}`);
    await expect(page.getByRole("heading", { name: "Events" })).toBeVisible();
    await page.getByRole("button", { name: "Address and more details" }).click();
    await expect(
      page.getByRole("link", { name: "Save contact as a business card (VCF)" }),
    ).toBeVisible();
  });
});

test.describe("contact detail", () => {
  test("lists five unpaid invoices with their sum and links to the rest", async ({
    page,
    request,
  }) => {
    test.slow();
    const s = await createSubject(request);
    for (let n = 0; n < 6; n++) await createInvoice(request, { contact_id: s.id, price: "100" });
    const paid = await createInvoice(request, { contact_id: s.id, price: "250" });
    await payInvoice(request, paid.id);
    const cancelled = await createInvoice(request, { contact_id: s.id, price: "50" });
    await cancelInvoice(request, cancelled.id);

    await page.goto(`/contacts/${s.id}`);
    const unpaid = page.getByRole("region", { name: "Unpaid invoices" });
    await expect(unpaid.getByRole("heading")).toContainText("CZK 600.00");
    await expect(unpaid.getByRole("link", { name: /^\d{4}-\d{4}$/ })).toHaveCount(5);
    const paidSection = page.getByRole("region", { name: "Paid invoices", exact: true });
    await expect(paidSection.getByRole("heading")).toContainText("CZK 250.00");
    await expect(page.getByRole("region", { name: "Cancelled invoices" })).toBeVisible();

    await unpaid.getByRole("link", { name: "More unpaid invoices" }).click();
    await expect(page.getByRole("heading", { level: 1, name: s.name })).toBeVisible();
    await expect(
      page
        .getByRole("region", { name: "Unpaid invoices" })
        .getByRole("link", { name: /^\d{4}-\d{4}$/ }),
    ).toHaveCount(6);
  });

  test("separates recurring invoices from templates and links to all events", async ({
    page,
    request,
  }) => {
    test.slow();
    const s = await createSubject(request);
    const line = documentLine("500", "Hosting");
    const recurring = unique("Hosting měsíčně");
    const template = unique("Template");
    const client = app(request);
    await client.expectOk("POST", "/generators", {
      name: recurring,
      contact_id: s.id,
      recurring: true,
      start_on: inDays(40),
      lines: [line],
    });
    await client.expectOk("POST", "/generators", {
      name: template,
      contact_id: s.id,
      lines: [line],
    });
    for (let n = 0; n < 6; n++) await createInvoice(request, { contact_id: s.id });

    await page.goto(`/contacts/${s.id}`);
    await expect(
      page
        .getByRole("region", { name: "Recurring invoices" })
        .getByRole("link", { name: recurring }),
    ).toBeVisible();
    await expect(
      page.getByRole("region", { name: "Templates" }).getByRole("link", { name: template }),
    ).toBeVisible();

    await page.getByRole("link", { name: "More events" }).click();
    await expect(
      page.getByRole("region", { name: "Events" }).getByRole("listitem"),
    ).not.toHaveCount(0);
  });

  test("shows the contact's estimates and starts documents for it", async ({ page, request }) => {
    const s = await createSubject(request);
    await createEstimate(request, { contact_id: s.id, name: "Návrh webu", price: "9000" });

    await page.goto(`/contacts/${s.id}`);
    await expect(page.getByRole("region", { name: "Estimates" })).toBeVisible();
    await expect(page.getByRole("link", { name: "New estimate" })).toHaveAttribute(
      "href",
      `/estimates/create?contact_id=${s.id}`,
    );
    await page.getByRole("button", { name: "Address and more details" }).click();
    await expect(page.getByRole("link", { name: "Map" })).toHaveAttribute("href", /google/);
    await page.getByRole("link", { name: "Export invoices" }).click();
    await expect(page).toHaveURL(new RegExp(`/exports/create\\?kind=invoices&contact_id=${s.id}$`));
  });

  test("a supplier starts a new expense with itself as the supplier", async ({ page, request }) => {
    const supplier = await createContact(request, { name: unique("Supplier"), type: "supplier" });
    await createExpense(request, { contact_id: supplier.id, price: "1210" });

    await page.goto(`/contacts/${supplier.id}`);
    await expect(page.getByRole("region", { name: "Expenses", exact: true })).toBeVisible();
    await expect(page.getByRole("link", { name: "New invoice" })).toHaveCount(0);
    await page.getByRole("link", { name: "New expense" }).click();
    await expect(page).toHaveURL(/\/expenses\/create\?contact_id=/);
    const { values } = await app(request).props(`/expenses/create?contact_id=${supplier.id}`);
    expect(values.contact_id).toBe(supplier.id);
  });
});

test.describe("contact rows", () => {
  test("show the address, contact person and foreign flag in popovers", async ({
    page,
    request,
  }) => {
    const name = unique("Popover GmbH");
    await createContact(request, {
      name,
      street: "Teststr. 1",
      city: "Berlin",
      zip: "10115",
      country: "DE",
      identities: [],
      vat_no: "DE123456788",
      email: "popover@example.com",
      full_name: "Hans Muster",
      phone: "+49 30 123456",
    });

    await page.goto(`/contacts?q=${encodeURIComponent(name)}`);
    await expect(page.getByRole("heading", { level: 1, name: "All contacts" })).toBeAttached();
    await expect(page.getByRole("searchbox", { name: "Search contacts" })).toHaveValue(name);
    const row = page.getByRole("listitem").filter({ has: page.getByRole("link", { name }) });
    await expect(row.getByText("DE123456788")).toBeVisible();
    await expect(row.getByRole("img", { name: "DE" })).toBeVisible();

    await row.getByRole("button", { name: "Billing address" }).click();
    const address = page.getByRole("dialog");
    await expect(address.getByText("10115 Berlin")).toBeVisible();
    await expect(address.getByRole("link", { name: "Show on map" })).toHaveAttribute(
      "href",
      /google\.com\/maps\?q=Teststr/,
    );
    await page.keyboard.press("Escape");
    await expect(page.getByRole("dialog")).toHaveCount(0);

    await row.getByRole("button", { name: "Contact person" }).click();
    await expect(
      page.getByRole("dialog", { name: "Contact person" }).getByText("Hans Muster"),
    ).toBeVisible();
    await expect(
      page
        .getByRole("dialog", { name: "Contact person" })
        .getByRole("link", { name: "+49 30 123456" }),
    ).toHaveAttribute("href", "tel:+4930123456");
  });

  test("group a Czech postcode by the contact's country", async ({ page, request }) => {
    const name = unique("Praha s.r.o.");
    await createContact(request, {
      name,
      city: "Praha",
      zip: "11000",
      country: "CZ",
      identities: [],
    });

    await page.goto(`/contacts?q=${encodeURIComponent(name)}`);
    const row = page.getByRole("listitem").filter({ has: page.getByRole("link", { name }) });
    await row.getByRole("button", { name: "Billing address" }).click();
    await expect(page.getByRole("dialog").getByText("110 00 Praha")).toBeVisible();
  });

  test("search on the overview lists matches in place and says when nothing matches", async ({
    page,
    request,
  }) => {
    const name = unique("Hledaný klient");
    await createContact(request, { name });

    await page.goto("/contacts/overview");
    const search = page.getByRole("searchbox", { name: "Search contacts" });
    await search.fill(name);
    await expect(page.getByRole("link", { name })).toBeVisible();
    await expect(page.getByText("Recently added contacts")).toHaveCount(0);
    await expect(page).toHaveURL(/\/contacts\/overview$/);

    await search.fill(unique("nic takového"));
    await expect(page.getByText("No contacts match your search.")).toBeVisible();
  });
});

test.describe("contact form", () => {
  test("keeps the company ID across countries, warns about a duplicate and asks for SK DIČ only for Slovakia", async ({
    page,
    request,
  }) => {
    const existing = await createSubject(request);
    const ico = String(Date.now()).slice(-8);
    await updateContact(request, existing.id, {
      country: "SK",
      identities: [{ type: "sk-ico", code: ico }],
    });

    await page.goto("/contacts/create");
    await expect(page.getByRole("heading", { name: "Fill from ARES" })).toBeVisible();
    await expect(
      page.getByRole("textbox", { name: "Company name or registration number" }),
    ).toBeVisible();
    await expect(page.getByLabel("Slovak tax ID")).toHaveCount(0);
    const registration = page.getByLabel("Registration number", { exact: true });
    await registration.fill(ico);
    await page.getByLabel("Country").selectOption("SK");
    await expect(page.getByLabel("Slovak tax ID")).toBeVisible();
    await expect(registration).toHaveValue(ico);
    await expect(
      page.getByRole("link", { name: "A contact with this registration number already exists" }),
    ).toHaveAttribute("href", `/contacts/${existing.id}`);

    await page.getByLabel("Country").selectOption("DE");
    await expect(
      page.getByRole("link", { name: "A contact with this registration number already exists" }),
    ).toHaveCount(0);
    await page.getByLabel("Country").selectOption("SK");
    await expect(registration).toHaveValue(ico);

    await page.getByRole("button", { name: "More options" }).click();
    await expect(page.getByText("Contact preferences")).toBeVisible();
    await expect(page.getByText("Invoice copies")).toBeVisible();
    await expect(page.getByLabel("Private note")).toHaveCount(0);

    const name = unique("Slovenská firma");
    await page.getByLabel(/Company name or full name/).fill(name);
    await page.getByRole("button", { name: "Create contact" }).click();
    await expect(page.getByText("The contact was created.")).toBeVisible();
    await expect(page.getByRole("heading", { level: 1, name })).toBeVisible();
  });
});

test("keeps the archive and contact type when searching", async ({ page, request }) => {
  const q = unique("Archive");
  const supplier = await createContact(request, {
    name: q + " A",
    type: "supplier",
    archived: true,
  });
  const buyer = await createContact(request, { name: q + " B", archived: true });
  const active = await createContact(request, { name: q + " C", type: "supplier" });
  await page.goto("/contacts?type=supplier&archived=true");
  await page.getByRole("searchbox", { name: "Search contacts" }).fill(q);
  await expect(page).toHaveURL((url) => url.searchParams.get("q") === q);
  await expect(page.getByRole("link", { name: supplier.name })).toBeVisible();
  await expect(page.getByRole("link", { name: buyer.name })).toHaveCount(0);
  await expect(page.getByRole("link", { name: active.name })).toHaveCount(0);
});

test("refreshes filtered contacts across the subscription boundary", async ({ page, request }) => {
  const prefix = unique("Adresář");
  const original = await createSubject(request, prefix + " A");
  const ready = Promise.withResolvers<void>();
  const resume = Promise.withResolvers<void>();
  await page.route("**/broadcasting/auth", async (route) => {
    ready.resolve();
    await resume.promise;
    await route.continue();
  });
  await page.goto("/contacts?q=" + encodeURIComponent(prefix));
  try {
    await ready.promise;
    await expect(page.getByRole("link", { name: original.name })).toBeVisible();
    await updateContact(request, original.id, { name: prefix + " B" });
  } finally {
    resume.resolve();
  }
  await expect(page.getByRole("link", { name: prefix + " B" })).toBeVisible();
  await updateContact(request, original.id, { name: prefix + " C" });
  await expect(page.getByRole("link", { name: prefix + " C" })).toBeVisible();
  await expect(page.getByRole("searchbox", { name: "Search contacts" })).toHaveValue(prefix);
});

test("keeps a private note draft when another session edits the contact", async ({
  page,
  request,
}) => {
  const contact = await createSubject(request);
  const subscribed = page
    .waitForEvent("websocket")
    .then((socket) =>
      socket.waitForEvent("framereceived", ({ payload }) =>
        payload.toString().includes("subscription_succeeded"),
      ),
    );
  await page.goto("/contacts/" + contact.id);
  await subscribed;
  const note = page.getByRole("region", { name: "Private note" });
  await note.getByRole("button", { name: "Add", exact: true }).click();
  const draft = note.getByRole("textbox");
  await draft.fill("Unfinished note");
  const name = unique("Updated");
  await updateContact(request, contact.id, { name, private_note: "Saved in another tab" });
  await expect(page.getByRole("heading", { name, exact: true })).toBeVisible();
  await expect(draft).toHaveValue("Unfinished note");
  await note.getByRole("button", { name: "Cancel" }).click();
  await expect(note.getByText("Saved in another tab")).toBeVisible();
});

test("hides lookup results immediately when the company or VAT number changes", async ({
  page,
  request,
}) => {
  const ico = String(Date.now()).slice(-8);
  const existing = await createContact(request, { identities: [{ type: "cz-ico", code: ico }] });
  await page.goto("/contacts/create");
  const registration = page.getByLabel("Registration number", { exact: true });
  const warning = page.getByRole("link", {
    name: "A contact with this registration number already exists",
  });
  await registration.fill(ico);
  await expect(warning).toHaveAttribute("href", `/contacts/${existing.id}`);
  await registration.fill(ico + "1");
  expect(await warning.count()).toBe(0);
  const vat = page.getByRole("textbox", { name: "VAT ID", exact: true });
  await vat.fill("CZ99999999");
  const invalid = page.getByText(/VIES reports this VAT ID as invalid/);
  await expect(invalid).toBeVisible();
  await vat.fill("CZ88888888");
  expect(await invalid.count()).toBe(0);
});
