import { expect, test } from "../fixtures/test";
import type { APIRequestContext } from "@playwright/test";

import { app, unique } from "../fixtures/app";
import { createContact } from "../fixtures/contacts";
import { createInvoice, lockInvoice } from "../fixtures/invoices";
import { uploadFile } from "../fixtures/uploads";

const pdf = (name: string) => ({
  name,
  mimeType: "application/pdf",
  buffer: Buffer.from("%PDF-1.4\n% e2e\n"),
});

const upload = async (request: APIRequestContext, name: string, mimeType?: string) =>
  (await uploadFile(request, name, mimeType)).file!;

const newInvoice = async (request: APIRequestContext) => {
  const subject = await createContact(request);
  return createInvoice(request, { contact_id: subject.id });
};

const setAttachments = async (request: APIRequestContext, id: number, ids: number[]) => {
  const client = app(request);
  const { invoice } = await client.props(`/invoices/${id}/edit`);
  return client.send("PATCH", `/invoices/${id}`, { ...invoice, attachment_ids: ids });
};

test.describe("attachments", () => {
  test("attaches a file to an invoice on its detail page", async ({ page, request }) => {
    const invoice = await newInvoice(request);
    const name = `${unique("smlouva").replace(/\W+/g, "-")}.pdf`;
    await page.goto(`/invoices/${invoice.id}`);

    await page.getByLabel("Choose files…").setInputFiles(pdf(name));

    await expect(page.getByText(`Attachment ${name} was added.`)).toBeVisible();
    await page.reload();
    await expect(page.getByRole("link", { name })).toBeVisible();
  });

  test("accepts files dropped together on the invoice attachment picker", async ({
    page,
    request,
  }) => {
    const invoice = await newInvoice(request);
    await page.goto(`/invoices/${invoice.id}`);
    const files = [pdf("delivery.pdf"), pdf("contract.pdf")];
    await page.getByText("Choose files…", { exact: true }).drop({ files });
    for (const file of files) {
      await expect(page.getByRole("link", { name: file.name })).toBeVisible();
    }
    await page.reload();
    for (const file of files) {
      await expect(page.getByRole("link", { name: file.name })).toBeVisible();
    }
  });

  test("attaches a file on the new expense form", async ({ page }) => {
    const name = `${unique("uctenka").replace(/\W+/g, "-")}.pdf`;
    await page.goto("/expenses/create");

    await page.getByLabel("Choose files…").setInputFiles(pdf(name));
    await expect(page.getByRole("link", { name })).toBeVisible();
    await page.getByRole("textbox", { name: "Unit price" }).fill("250");
    await page.getByRole("button", { name: "Add expense" }).click();

    await expect(page).toHaveURL(/\/expenses\/\d+$/);
    await expect(page.getByRole("link", { name })).toBeVisible();
  });

  test("offers the attachments for download on the web invoice", async ({ browser, request }) => {
    const invoice = await newInvoice(request);
    const file = await upload(request, "podklady.pdf");
    const name = "příloha.csv";
    const { file: csv } = await uploadFile(request, name, "text/csv", Buffer.from("a,b\n1,2\n"));
    expect(csv).not.toBeNull();
    expect((await setAttachments(request, invoice.id, [file.id, csv!.id])).status).toBeLessThan(
      400,
    );
    const context = await browser.newContext({ storageState: { cookies: [], origins: [] } });
    const page = await context.newPage();

    await page.goto(`/public/invoices/${invoice.token}`);
    const link = page.getByRole("link", { name: "podklady.pdf" });

    await expect(link).toBeVisible();
    const res = await page.request.get((await link.getAttribute("href"))!);
    expect(res.status()).toBe(200);
    expect(res.headers()["content-disposition"]).toBe("inline; filename=podklady.pdf");

    const downloading = page.waitForEvent("download");
    await page.getByRole("link", { name }).click();
    expect((await downloading).suggestedFilename()).toBe(name);
    await context.close();
  });

  test("refuses a sixth attachment", async ({ request }) => {
    const invoice = await newInvoice(request);
    const ids: number[] = [];
    for (let i = 0; i < 6; i++) {
      const file = await upload(request, `soubor-${i}.pdf`);
      ids.push(file.id);
    }
    expect(new Set(ids).size).toBe(6);

    const res = await setAttachments(request, invoice.id, ids);

    expect(res.status, res.text).toBe(422);
    expect(res.text).toContain("attachment_ids");
  });

  test("refuses an executable", async ({ request }) => {
    const { sent } = await uploadFile(request, "program.exe", "application/octet-stream");

    expect(sent.status).toBe(422);
    expect(sent.body.errors?.file).toBeTruthy();
  });

  test("keeps the attachments of a locked invoice read-only", async ({ page, request }) => {
    const invoice = await newInvoice(request);
    const file = await upload(request, "zamceno.pdf");
    expect((await setAttachments(request, invoice.id, [file.id])).status).toBeLessThan(400);
    await lockInvoice(request, invoice.id);

    await page.goto(`/invoices/${invoice.id}`);

    await expect(page.getByRole("link", { name: "zamceno.pdf" })).toBeVisible();
    await expect(page.getByLabel("Choose files…")).toHaveCount(0);
  });
});
