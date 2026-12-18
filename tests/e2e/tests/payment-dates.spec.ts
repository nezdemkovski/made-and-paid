import { expect, test } from "../fixtures/test";
import { inDays } from "../fixtures/app";
import { createContact } from "../fixtures/contacts";
import { createExpense, expenseOf } from "../fixtures/expenses";
import { createInvoice, invoiceOf } from "../fixtures/invoices";

for (const kind of ["invoice", "expense", "bulk"] as const) {
  test(`rejects an invalid ${kind} payment date and saves the corrected day`, async ({
    page,
    request,
  }) => {
    const contact = await createContact(request, { type: "both" });
    const create = kind === "expense" ? createExpense : createInvoice;
    const document = await create(request, { contact_id: contact.id, issued_on: inDays(-5) });
    if (kind === "bulk") {
      await page.goto(`/invoices?q=${encodeURIComponent(contact.name)}`);
      await page
        .getByRole("checkbox", { name: `Select ${document.number} for a bulk action` })
        .click();
      await page.getByRole("toolbar").getByRole("button", { name: "Paid" }).click();
    } else if (kind === "expense") {
      await page.goto(`/expenses/${document.id}`);
      await page.getByRole("button", { name: "Record payment" }).click();
    } else {
      await page.goto(`/invoices/${document.id}?dialog=payment`);
    }

    const dialog = page.getByRole("dialog");
    const day = dialog.getByRole("textbox", { name: /payment date$/i });
    const submit = dialog.getByRole("button", {
      name: /Paid today|Mark as paid|Record payment/,
    });
    await day.fill("31.02.2026");
    if (kind === "invoice") await day.press("Enter");
    else await submit.click();
    await expect(day).toHaveValue("31.02.2026");
    await expect(day).toHaveAttribute("aria-invalid", "true");
    const read = kind === "expense" ? expenseOf : invoiceOf;
    expect((await read(request, document.id)).payments).toHaveLength(0);

    const corrected = inDays(-1);
    await day.fill(corrected);
    if (kind === "bulk") await day.press("Enter");
    else await submit.click();
    await expect(day).toHaveCount(0);
    await expect
      .poll(async () => (await read(request, document.id)).payments)
      .toMatchObject([{ paid_on: corrected }]);
  });
}
