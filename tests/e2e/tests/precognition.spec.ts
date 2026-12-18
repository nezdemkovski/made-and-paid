import { expect, test } from "../fixtures/test";
import { contactOf, createContact } from "../fixtures/contacts";

test("checks a new contact email before saving", async ({ page }) => {
  await page.goto("/contacts/create");
  const email = page.locator("#s-email");
  await email.fill("invalid");
  await email.blur();
  await expect(email).toHaveAttribute("aria-invalid", "true");
  await email.fill("contact@example.com");
  await email.blur();
  await expect(email).toHaveAttribute("aria-invalid", "false");
  await expect(page).toHaveURL(/\/contacts\/create$/);
});

test("checks the bank details and changes the contact only on submit", async ({
  page,
  request,
}) => {
  const contact = await createContact(request);
  await page.goto(`/contacts/${contact.id}/edit`);
  await page.getByRole("button", { name: "More options", exact: true }).click();
  const iban = page.locator("#s-iban");
  await iban.fill("invalid");
  await iban.blur();
  await expect(iban).toHaveAttribute("aria-invalid", "true");
  await iban.fill("DE89370400440532013000");
  await iban.blur();
  await expect(iban).toHaveAttribute("aria-invalid", "false");
  expect((await contactOf(request, contact.id)).iban).toBeFalsy();
  await page.getByRole("button", { name: "Save contact", exact: true }).click();
  await expect(page).toHaveURL(new RegExp(`/contacts/${contact.id}$`));
  expect((await contactOf(request, contact.id)).iban).toBe("DE89370400440532013000");
});

test("checks the reply address before saving email settings", async ({ page }) => {
  await page.goto("/settings/emails/edit");
  const replyTo = page.locator("#replyTo");
  await replyTo.fill("invalid");
  await replyTo.blur();
  await expect(replyTo).toHaveAttribute("aria-invalid", "true");
  await replyTo.clear();
  await replyTo.blur();
  await expect(replyTo).toHaveAttribute("aria-invalid", "false");
});
