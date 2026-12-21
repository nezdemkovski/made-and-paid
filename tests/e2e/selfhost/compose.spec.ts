import { expect, test } from "@playwright/test";
import { execFileSync } from "node:child_process";
import { randomBytes } from "node:crypto";

import { ACCOUNT_PASSWORD, newSession, signedIn } from "../fixtures/accounts";
import { app } from "../fixtures/app";
import { uploadFile } from "../fixtures/uploads";
import { assertPortFree } from "../scripts/port";
import { E2E, root, webUrl } from "../scripts/stack";

test("the owner can sign in and retrieve a file after Compose recreates the stack", async () => {
  if (!process.env.MP_IMAGE) throw new Error("Set MP_IMAGE to the release candidate");
  await assertPortFree(E2E.appPort);
  const project = "mp-local-" + randomBytes(8).toString("hex");
  const compose = (...args: string[]) =>
    execFileSync("docker", ["compose", "--env-file", "/dev/null", "-p", project, ...args], {
      cwd: root,
      env: {
        ...process.env,
        MP_URL: webUrl,
        MP_BIND: "127.0.0.1:" + E2E.appPort,
        MP_SMTP_URL: "",
        MP_TRUSTED_PROXIES: "",
        LANDING_ENABLED: "false",
      },
      encoding: "utf8",
      timeout: 120_000,
    });
  const start = async () => {
    compose("up", "-d");
    await expect(async () => {
      expect((await fetch(webUrl + "/up")).ok).toBe(true);
    }).toPass({ timeout: 20_000 });
  };
  const email = "owner@example.com";
  const bytes = Buffer.from("%PDF-1.4\nlocal attachment\n%%EOF");
  try {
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
    const { file } = await uploadFile(first, "proof.pdf", "application/pdf", bytes);
    expect(file).toBeTruthy();
    await first.dispose();
    compose("down");
    await start();
    const { request, ok } = await signedIn(email, ACCOUNT_PASSWORD);
    expect(ok).toBeTruthy();
    const download = await request.get("/files/" + file!.id);
    expect(await download.body()).toEqual(bytes);
    await request.dispose();
  } finally {
    compose("down", "--volumes");
  }
});
