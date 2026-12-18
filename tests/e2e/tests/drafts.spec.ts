import { expect, test } from "../fixtures/test";

import type { APIRequestContext, Request } from "@playwright/test";

import { app, today, unique } from "../fixtures/app";
import { createContact } from "../fixtures/contacts";
import { line } from "../fixtures/documents";
import { invoiceOf } from "../fixtures/invoices";

const draftsOf = async (request: APIRequestContext, kind: "invoices" | "estimates") => {
  const { drafts } = await app(request).props(`/drafts/${kind}`);
  return [...drafts.manual, ...drafts.autosaved] as {
    description: string | null;
    autosaved: boolean;
  }[];
};

const AUTOSAVED = 15_000;

test.describe("drafts", () => {
  test("a failed preview clears the old total and can be retried", async ({ page }) => {
    await page.goto("/invoices/create");
    await page.getByRole("textbox", { name: "Description" }).fill("Ž".repeat(900));
    const price = page.getByRole("textbox", { name: "Unit price" });
    await price.fill("1200");
    await expect(page.getByText("CZK 1,200.00").first()).toBeVisible();
    let refuse = true;
    await page.route("**/invoices/create*", async (route) => {
      const req = route.request();
      if (req.headers()["x-inertia-partial-data"] !== "preview") return route.continue();
      if (req.url().length > 2048) return route.fulfill({ status: 414 });
      if (refuse) {
        refuse = false;
        return route.fulfill({ status: 413 });
      }
      return route.continue();
    });
    await price.fill("1500");
    await expect(page.getByText("Could not update totals.")).toBeVisible();
    await expect(page.getByText("CZK 1,200.00")).toHaveCount(0);
    await page.getByRole("button", { name: "Try again" }).click();
    await expect(page.getByText("CZK 1,500.00").first()).toBeVisible();
  });

  test("autosaves the invoice introduction without recalculating the totals", async ({ page }) => {
    await page.goto("/invoices/create");
    await page.getByRole("textbox", { name: "Description" }).fill("Konzultace");
    const price = page.getByRole("textbox", { name: "Unit price" });
    await price.fill("1200");
    await expect(page.getByText("CZK 1,200.00").first()).toBeVisible();
    await page.getByRole("button", { name: "More options" }).click();

    const previews: Request[] = [];
    page.on("request", (req) => {
      if (req.headers()["x-inertia-partial-data"] === "preview") previews.push(req);
    });
    const note = unique("Děkuji");
    const saving = page.waitForRequest(
      (req) =>
        req.headers()["x-inertia-partial-data"] === "autosave" && req.postDataJSON()?.note === note,
    );
    await page.getByRole("textbox", { name: "Text above the invoice items" }).fill(note);
    await saving;
    expect(previews).toHaveLength(0);

    await price.fill("1500");
    await expect(page.getByText("CZK 1,500.00").first()).toBeVisible();
    expect(previews).toHaveLength(1);
    expect(previews[0].method()).toBe("POST");
    expect(new URL(previews[0].url()).search).toBe("");
    expect(previews[0].postDataJSON()).not.toHaveProperty("note");
  });

  test("autosaves an unfinished invoice and keeps it", async ({ page, request }) => {
    const subject = await createContact(request);
    const text = unique("Rozepsaná práce");
    await page.goto("/invoices/create");

    await page.getByRole("combobox", { name: "Client" }).fill(subject.name);
    await page
      .getByRole("option", { name: new RegExp(subject.name) })
      .first()
      .click();
    await page.getByRole("textbox", { name: "Description" }).fill(text);
    await expect
      .poll(async () => (await draftsOf(request, "invoices")).some((d) => d.description === text), {
        timeout: AUTOSAVED,
      })
      .toBe(true);

    await page.goto("/drafts/invoices");
    const row = page.getByRole("listitem").filter({ hasText: text });
    await expect(row).toContainText(subject.name);
    await row.getByRole("button", { name: "Keep" }).click();
    await expect(page.getByText("Draft saved permanently")).toBeVisible();
    const drafts = await draftsOf(request, "invoices");
    expect(drafts.find((d) => d.description === text)?.autosaved).toBe(false);
  });

  test("continues a draft and issues it", async ({ page, request }) => {
    const subject = await createContact(request);
    const text = unique("Koncept k dokončení");
    const draft = await app(request).expectOk("POST", "/invoices", {
      contact_id: subject.id,
      draft: true,
      issued_on: today(),
      lines: [line("700", text)],
    });
    await page.goto("/drafts/invoices");

    await page
      .getByRole("listitem")
      .filter({ hasText: text })
      .getByRole("link", { name: "Continue…" })
      .click();
    await expect(page.getByRole("textbox", { name: "Description" })).toHaveValue(text);
    await page.getByRole("button", { name: "Create invoice", exact: true }).click();

    await expect(page).toHaveURL(new RegExp(`/invoices/${draft.id}$`));
    const issued = await invoiceOf(request, draft.id!);
    expect(issued.draft).toBe(false);
    expect(issued.number).toMatch(/^\d{4}-\d{4}$/);
  });

  test("saves a draft by hand and deletes it", async ({ page, request }) => {
    const subject = await createContact(request);
    const text = unique("Ruční koncept");
    await page.goto("/invoices/create");
    await page.getByRole("combobox", { name: "Client" }).fill(subject.name);
    await page
      .getByRole("option", { name: new RegExp(subject.name) })
      .first()
      .click();
    await page.getByRole("textbox", { name: "Description" }).fill(text);
    await page.getByRole("button", { name: "Save as draft" }).click();
    await expect(page).toHaveURL(/\/invoices\/\d+$/);

    await page.goto("/drafts/invoices");
    const row = page.getByRole("listitem").filter({ hasText: text });
    await expect(row.getByRole("button", { name: "Keep" })).toHaveCount(0);
    await row.getByRole("button", { name: "Delete draft" }).click();

    await expect(page.getByRole("listitem").filter({ hasText: text })).toHaveCount(0);
  });

  test("autosaves an unfinished estimate", async ({ page, request }) => {
    const subject = await createContact(request);
    const text = unique("Rozepsaná nabídka");
    await page.goto("/estimates/create");
    await page.getByRole("combobox", { name: "Client" }).fill(subject.name);
    await page
      .getByRole("option", { name: new RegExp(subject.name) })
      .first()
      .click();
    await page.getByRole("textbox", { name: "Description" }).fill(text);

    await expect
      .poll(
        async () => (await draftsOf(request, "estimates")).some((d) => d.description === text),
        {
          timeout: AUTOSAVED,
        },
      )
      .toBe(true);
  });
});
