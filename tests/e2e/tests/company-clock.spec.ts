import { expect, test } from "../fixtures/test";
import { createAccount, pageFor } from "../fixtures/accounts";
import { createContact } from "../fixtures/contacts";
import { createInvoice } from "../fixtures/invoices";
import { app } from "../fixtures/app";

test("invoice history uses the company clock even when the browser is in Prague", async ({
  browser,
}) => {
  const timeZone = "Pacific/Honolulu";
  const owner = await createAccount("Island Studio", { country: "US", time_zone: timeZone });
  const page = await pageFor(browser, owner);
  try {
    const contact = await createContact(owner.request, { country: "US", registration_no: null });
    const invoice = await createInvoice(owner.request, { contact_id: contact.id });
    const path = "/invoices/" + invoice.id;
    const { events } = await app(owner.request).props(path);
    const at = new Intl.DateTimeFormat("en-GB", {
      timeZone,
      hourCycle: "h23",
      hour: "2-digit",
      minute: "2-digit",
    }).format(new Date(events[0].created_at));
    await page.goto(path);
    await expect(page.locator("li time").first()).toContainText(at);
  } finally {
    await page.context().close();
    await owner.request.dispose();
  }
});
