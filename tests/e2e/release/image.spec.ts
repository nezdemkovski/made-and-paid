import { expect, test } from "@playwright/test";
import { execFileSync, spawnSync } from "node:child_process";
import { randomBytes } from "node:crypto";
import { fileURLToPath } from "node:url";

import { createAccount } from "../fixtures/accounts";
import { uniqueEmail } from "../fixtures/app";
import { createContact } from "../fixtures/contacts";
import { emailDraftOf, sendEmail } from "../fixtures/emails";
import { createInvoice, invoiceOf } from "../fixtures/invoices";
import { uploadFile } from "../fixtures/uploads";
import { assertPortFree } from "../scripts/port";
import { E2E, webUrl } from "../scripts/stack";

test("the published image preserves invoices across migration hooks", async () => {
  const digest = process.env.RELEASE_DIGEST;
  expect(digest).toMatch(/^sha256:[a-f0-9]{64}$/);
  await assertPortFree(E2E.appPort);
  const storageKey = randomBytes(24).toString("hex");
  const appKey = randomBytes(32).toString("base64");
  const project = "mp-release-" + randomBytes(8).toString("hex");
  const compose = (...args: string[]) => {
    const result = spawnSync(
      "docker",
      ["compose", "-f", "compose.yaml", "--env-file", "/dev/null", "-p", project, ...args],
      {
        cwd: fileURLToPath(new URL(".", import.meta.url)),
        env: {
          ...process.env,
          RELEASE_APP_KEY: "base64:" + appKey,
          RELEASE_STORAGE_KEY: storageKey,
        },
        encoding: "utf8",
      },
    );
    if (result.error) throw result.error;
    const log = result.stdout + result.stderr;
    if (result.status !== 0) throw new Error(log);
    return log;
  };
  const bucket = "http://127.0.0.1:" + (process.env.RELEASE_S3_PORT ?? 8386) + "/smoke";
  const storage = (path: string, ...args: string[]) =>
    execFileSync("curl", [
      "-fsS",
      "--aws-sigv4",
      "aws:amz:us-east-1:s3",
      "--user",
      "local082:" + storageKey,
      ...args,
      bucket + path,
    ]);
  try {
    compose("up", "-d", "--wait", "pg", "mail", "pdf", "s3");
    storage("", "-X", "PUT", "--retry", "5", "--retry-connrefused");
    const migrate = () => compose("run", "--rm", "migrate");
    expect(migrate()).toContain("Migrating");
    compose("up", "-d", "app");
    await expect
      .poll(
        async () =>
          fetch(webUrl + "/up")
            .then((r) => r.ok)
            .catch(() => false),
        { timeout: 20000 },
      )
      .toBe(true);
    const { request } = await createAccount("Install");
    const email = uniqueEmail("release");
    const contact = await createContact(request, { email });
    const bytes = Buffer.from("%PDF-1.4\nrelease-" + project + "\n%%EOF");
    const { file } = await uploadFile(request, "probe.pdf", "application/pdf", bytes);
    expect(file).toBeTruthy();
    const invoice = await createInvoice(request, {
      contact_id: contact.id,
      price: "1250",
      name: "Published smoke",
      attachment_ids: [file!.id],
    });
    expect(migrate()).toContain("No pending migrations found");
    const current = await invoiceOf(request, invoice.id);
    expect(current.number).toBe(invoice.number);
    expect(current.total).toBe("1250.00");
    const pdf = await request.get("/invoices/" + invoice.id + "/pdf");
    expect(pdf.ok()).toBe(true);
    const text = execFileSync("pdftotext", ["-", "-"], {
      input: await pdf.body(),
      encoding: "utf8",
    });
    expect(text).toContain("Published smoke");
    expect(text).toContain(invoice.number);
    const returned = await request.get("/files/" + file!.id);
    expect(await returned.body()).toEqual(bytes);
    const key = storage("?list-type=2")
      .toString()
      .match(/<Key>(files\/[^<]+)<\/Key>/)?.[1];
    expect(key).toBeTruthy();
    expect(storage("/" + key)).toEqual(bytes);
    const draft = await emailDraftOf(request, "invoices", invoice.id);
    await sendEmail(request, "invoices", invoice.id, { ...draft, to: email, attach_pdf: true });
    const inbox = E2E.mailpitUrl + "/api/v1";
    const delivered = async () => {
      const result = await request.get(inbox + "/search", {
        params: { query: 'to:"' + email + '"' },
      });
      expect(result.ok()).toBe(true);
      return (await result.json()).messages;
    };
    await expect.poll(delivered).toHaveLength(1);
    const [message] = await delivered();
    const detail = await (await request.get(inbox + "/message/" + message.ID)).json();
    expect(detail.To).toContainEqual(expect.objectContaining({ Address: email }));
    expect(detail.Attachments).toContainEqual(
      expect.objectContaining({ ContentType: "application/pdf" }),
    );
    await request.dispose();
  } finally {
    compose("down", "--volumes");
  }
});
