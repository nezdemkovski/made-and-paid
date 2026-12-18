import { expect, test } from "../fixtures/test";
import { createContact } from "../fixtures/contacts";
import { line } from "../fixtures/documents";
import { createInvoice, invoiceOf } from "../fixtures/invoices";

for (const size of [1, 100, 500]) {
  test(`recalculates and saves the last of ${size} lines with a 2 KB URL limit`, async ({
    page,
    request,
  }) => {
    test.setTimeout(120_000);
    const contact = await createContact(request);
    const invoice = await createInvoice(request, {
      contact_id: contact.id,
      lines: Array.from({ length: size }, () => line("1.25")),
    });
    const path = `/invoices/${invoice.id}`;
    await page.route("**/invoices/**", (route) =>
      route.request().url().length > 2048 ? route.fulfill({ status: 414 }) : route.continue(),
    );
    const nextPreview = () =>
      page.waitForResponse((r) => r.request().headers()["x-inertia-partial-data"] === "preview");
    const initial = nextPreview();
    await page.goto(path + "/edit");
    expect((await (await initial).json()).props.preview.total).toBe(invoice.total);
    const changed = nextPreview();
    await page.getByRole("textbox", { name: "Unit price" }).last().fill("22,90");
    const response = await changed;
    expect(response.request().method()).toBe("POST");
    expect(response.request().postDataJSON().lines).toHaveLength(size);
    const total = (await response.json()).props.preview.total;
    expect(total).not.toBe(invoice.total);
    await page.getByRole("button", { name: "Save invoice", exact: true }).click();
    await expect(page).toHaveURL(path, { timeout: 20000 });
    expect((await invoiceOf(request, invoice.id)).total).toBe(total);
  });
}
