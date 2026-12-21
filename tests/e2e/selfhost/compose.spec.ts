import { expect, test } from "@playwright/test";
import { execFileSync } from "node:child_process";
import { randomBytes } from "node:crypto";

import { ACCOUNT_PASSWORD, newSession, signedIn } from "../fixtures/accounts";
import { app } from "../fixtures/app";
import { createContact } from "../fixtures/contacts";
import { emailDraftOf } from "../fixtures/emails";
import { createInvoice, invoiceOf } from "../fixtures/invoices";
import { uploadFile } from "../fixtures/uploads";
import { assertPortFree } from "../scripts/port";
import { E2E, root, webUrl } from "../scripts/stack";

test("the self-hosted stack preserves invoices and files without SMTP or object storage", async () => {
  const image = process.env.MP_IMAGE;
  if (!image) throw new Error("Set MP_IMAGE to the release candidate");
  await assertPortFree(E2E.appPort);
  const project = "mp-local-" + randomBytes(8).toString("hex");
  const compose = (...args: string[]) =>
    execFileSync(
      "docker",
      ["compose", "--env-file", "/dev/null", "-p", project, "-f", "compose.selfhost.yaml", ...args],
      {
        cwd: root,
        env: {
          ...process.env,
          MP_IMAGE: image,
          MP_URL: webUrl,
          MP_BIND: "127.0.0.1:" + E2E.appPort,
          MP_SMTP_URL: "",
          MP_TRUSTED_PROXIES: "",
          LANDING_ENABLED: "false",
        },
        encoding: "utf8",
        timeout: 120_000,
      },
    );
  const start = async () => {
    compose("up", "-d");
    await expect
      .poll(
        async () =>
          fetch(webUrl + "/up")
            .then((r) => r.ok)
            .catch(() => false),
        { timeout: 20_000 },
      )
      .toBe(true);
    expect(compose("ps", "--services", "--status", "running").split("\n")).toEqual(
      expect.arrayContaining(["worker", "scheduler", "web", "postgres", "pdf"]),
    );
  };
  const email = "owner@example.com";
  const bytes = Buffer.from("%PDF-1.4\nlocal attachment\n%%EOF");
  try {
    compose("up", "-d", "--wait", "postgres");
    const sql = (query: string) =>
      compose("exec", "-T", "postgres", "psql", "-U", "mp", "-Atc", query).trim();
    sql("create table users (id bigint)");
    expect(() => compose("up", "-d")).toThrow();
    expect(compose("logs", "migrate")).toMatch(/relation "users" already exists|42P07/);
    const running = compose("ps", "--status", "running", "--services").trim().split("\n");
    for (const role of ["web", "worker", "scheduler"]) expect(running).not.toContain(role);
    sql("drop table users");
    await start();
    const first = await newSession();
    expect((await first.get("/")).url()).toBe(webUrl + "/register");
    await app(first).expectOk("POST", "/register", {
      first_owner: true,
      name: "Birch Studio",
      email,
      country: "CZ",
      password: ACCOUNT_PASSWORD,
    });
    const contact = await createContact(first, { email: "client@example.com" });
    const { file } = await uploadFile(first, "proof.pdf", "application/pdf", bytes);
    expect(file).toBeTruthy();
    const invoice = await createInvoice(first, {
      contact_id: contact.id,
      price: "1250",
      name: "Local invoice",
      attachment_ids: [file!.id],
    });
    expect(invoice.number).toBeTruthy();
    const path = "/invoices/" + invoice.id;
    const draft = await emailDraftOf(first, "invoices", invoice.id);
    const rejected = await app(first).send("POST", path + "/emails", draft);
    expect(rejected.status).toBe(400);
    expect(rejected.body.code).toBe("SMTP_NOT_CONFIGURED");
    expect(sql("select count(*) from email_messages")).toBe("0");
    await expect
      .poll(async () => (await first.get("/api/health/progress")).status(), { timeout: 85000 })
      .toBe(200);
    await first.dispose();
    compose("down");
    await start();
    const { request, ok } = await signedIn(email, ACCOUNT_PASSWORD);
    expect(ok).toBeTruthy();
    expect((await invoiceOf(request, invoice.id)).total).toBe("1250.00");
    const pdf = await request.get(path + "/pdf");
    expect(pdf.ok()).toBe(true);
    expect(
      execFileSync("pdftotext", ["-", "-"], { input: await pdf.body(), encoding: "utf8" }),
    ).toContain("Local invoice");
    expect(await (await request.get("/files/" + file!.id)).body()).toEqual(bytes);
    await request.dispose();
    compose("down");
    execFileSync("docker", ["volume", "rm", project + "_database"]);
    expect(() => compose("up", "-d")).toThrow();
    expect(compose("logs", "init")).toContain("Restore config, database and storage");
    expect(compose("ps", "--status", "running", "--services").trim()).toBe("");
  } finally {
    compose("down", "--volumes");
  }
});
