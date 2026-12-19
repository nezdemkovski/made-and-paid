import { expect, test } from "../fixtures/test";

import { createAccount, pageFor } from "../fixtures/accounts";
import type { Account } from "../fixtures/accounts";
import { app, inDays } from "../fixtures/app";
import { createExpense } from "../fixtures/expenses";
import { runJob } from "../fixtures/jobs";
import { settledMails } from "../fixtures/mail";

test.describe.configure({ mode: "serial" });

let account: Account;

const day = inDays;

test.beforeAll(async () => {
  account = await createAccount("Upozornění");
});

test.afterAll(async () => {
  await account?.request.dispose();
});

test("notification switches can be reset and are saved together", async ({ browser }) => {
  const page = await pageFor(browser, account);
  await page.goto("/settings/user");
  await page
    .getByRole("navigation", { name: "My profile" })
    .getByRole("link", { name: "Notifications", exact: true })
    .click();

  await expect(page.getByRole("heading", { name: "Notifications", level: 1 })).toBeVisible();
  await expect(
    page.getByText(`morning summary sent to ${account.email.toLowerCase()}`, { exact: false }),
  ).toBeVisible();
  for (const legend of ["Unmatched payments", "Reminders", "Other"]) {
    await expect(page.getByRole("group", { name: legend })).toBeVisible();
  }
  const switches = page.getByRole("switch");
  await expect(switches).toHaveCount(13);
  for (const s of await switches.all()) await expect(s).not.toBeChecked();

  const expenseDue = page.getByRole("switch", { name: "Expense due date By email" });
  const incoming = page.getByRole("switch", { name: "Incoming payments By email" });
  await expenseDue.click();
  await incoming.click();
  await page.getByRole("button", { name: "Undo changes" }).click();
  await expect(expenseDue).not.toBeChecked();
  await expect(incoming).not.toBeChecked();
  await expect(page.getByRole("button", { name: "Save", exact: true })).toBeHidden();
  await expect(page.getByRole("button", { name: "Undo changes" })).toBeHidden();
  await expenseDue.click();
  await incoming.click();

  await page.getByRole("button", { name: "Save", exact: true }).click();
  await expect(page.getByText("Notifications saved.")).toBeVisible();
  await page.reload();
  await expect(expenseDue).toBeChecked();
  await expect(page.getByRole("switch", { name: "Incoming payments By email" })).toBeChecked();
  await expect(page.getByRole("switch", { name: "Outgoing payments By email" })).not.toBeChecked();
  await page.close();
});

test("the morning summary lists yesterday's notifications of the enabled groups", async () => {
  const client = app(account.request);
  await client.expectOk("PUT", "/settings/interface", { app_theme: "auto", language: "cs" });
  await client.expectOk("PUT", "/settings/notifications", {
    group: "expense_due_date_reminder",
    email: true,
  });
  const expense = await createExpense(account.request, {
    issued_on: day(-10),
    due_on: day(3),
    name: "Toner",
    price: "990",
  });
  runJob("todos:scan");
  runJob("notifications:send-digests", day(1));

  const digest = (
    await settledMails(account.email, (items) =>
      items.some((m) => m.subject.startsWith("Souhrn upozornění")),
    )
  ).find(
    (m) => m.subject.startsWith("Souhrn upozornění") && m.to.includes(account.email.toLowerCase()),
  );
  expect(digest?.to).toEqual([account.email.toLowerCase()]);
  expect(digest?.text).toContain("Splatnost nákladu (1)");
  expect(digest?.text).toContain(expense.number);

  await client.expectOk("PUT", "/settings/notifications", {
    group: "expense_due_date_reminder",
    email: false,
  });
});
