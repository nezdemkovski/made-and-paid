import { expect, test } from "../fixtures/test";

import {
  ACCOUNT_PASSWORD,
  createAccount,
  newSession,
  pageFor,
  signedIn as signIn,
} from "../fixtures/accounts";
import type { Account } from "../fixtures/accounts";
import { app, unique } from "../fixtures/app";
import { createContact } from "../fixtures/contacts";
import { mailsTo } from "../fixtures/mail";
import { webUrl } from "../scripts/stack";

const tokenOf = (url: string) => new URL(url).pathname.split("/").pop()!;

const LINK = /https?:\/\/\S+\/public\/ownership-transfers\/\S+/;

const linkTo = async (address: string) => {
  for (const end = Date.now() + 15_000; Date.now() < end;) {
    const mail = (await mailsTo(address)).findLast((m) => LINK.test(m.text));
    if (mail) return LINK.exec(mail.text)![0];
    await new Promise((r) => setTimeout(r, 500));
  }
  return "";
};

const linksFor = async (owner: Account, newEmail: string) => ({
  ownerUrl: await linkTo(owner.email),
  newOwnerUrl: await linkTo(newEmail),
});

const accountsOf = async (account: Account) =>
  (await app(account.request).props("/settings/accounts")).accounts as {
    name: string;
    role: string;
  }[];

test("hands the account to a new owner once both sides confirm", async ({ browser }) => {
  const owner = await createAccount("Předávaná");
  await createContact(owner.request, { name: "Klient předávané", country: "CZ" });
  const newEmail = `${unique("novy").replace(/\W+/g, "-")}@fakturace.test`.toLowerCase();
  const page = await pageFor(browser, owner);

  await page.goto("/settings/members");
  await page.getByRole("link", { name: "Transfer ownership" }).click();
  await expect(page.getByRole("heading", { name: "Account ownership transfer" })).toBeVisible();
  await page.getByRole("textbox", { name: "Your password" }).fill("not-the-password");
  await page.getByLabel("New owner's email").fill(newEmail);
  await page.getByRole("button", { name: "Send requests" }).click();
  await expect(page.getByText("The password is incorrect.")).toBeVisible();

  await page.getByRole("textbox", { name: "Your password" }).fill(ACCOUNT_PASSWORD);
  await page.getByLabel("New owner's email").fill(newEmail);
  await page.getByRole("button", { name: "Send requests" }).click();
  await expect(page.getByText(`Transfer to ${newEmail} awaiting confirmation`)).toBeVisible();
  const { ownerUrl, newOwnerUrl } = await linksFor(owner, newEmail);

  await page.goto(new URL(newOwnerUrl).pathname);
  await expect(page.getByText(/Someone else is signed in/)).toBeVisible();
  await expect(page.getByRole("button", { name: "Sign out" })).toBeVisible();
  await expect(page.getByRole("button", { name: "Confirm" })).toHaveCount(0);

  const outside = await (
    await browser.newContext({
      baseURL: webUrl,
      locale: "en-GB",
      storageState: { cookies: [], origins: [] },
    })
  ).newPage();
  await outside.goto(new URL(ownerUrl).pathname);
  await expect(
    outside.getByRole("heading", { name: "Handing over Předávaná s.r.o." }),
  ).toBeVisible();
  await outside.getByRole("button", { name: "Confirm" }).click();
  await expect(
    outside.getByText(/It will take effect once the other person confirms/),
  ).toBeVisible();

  await outside.goto(new URL(newOwnerUrl).pathname);
  await expect(
    outside.getByRole("heading", { name: "Taking over Předávaná s.r.o." }),
  ).toBeVisible();
  await outside.getByLabel("Full name").fill("Nový Majitel");
  await outside.getByLabel("Password", { exact: true }).fill("novy-majitel-heslo");
  await outside.getByRole("button", { name: "Confirm" }).click();
  await expect(
    outside.getByText(/The ownership of Předávaná s\.r\.o\. has been transferred/),
  ).toBeVisible();

  const newOwner = await signIn(newEmail, "novy-majitel-heslo");
  expect(newOwner.ok).toBeTruthy();
  const accounts = await accountsOf({ email: newEmail, request: newOwner.request });
  expect(accounts).toMatchObject([{ name: "Předávaná s.r.o.", role: "owner" }]);
  const subjects = (await app(newOwner.request).page("/contacts")).props;
  expect(JSON.stringify(subjects)).toContain("Klient předávané");
  expect((await signIn(owner.email, ACCOUNT_PASSWORD)).ok).toBeFalsy();
});

test("merges logins: the account moves to another login of the owner", async () => {
  const first = await createAccount("Slučovaná");
  const other = await createAccount("Hlavní přihlášení");
  await app(first.request).expectOk("POST", "/settings/ownership-transfers", {
    password: ACCOUNT_PASSWORD,
    email: other.email,
  });
  const request = await linksFor(first, other.email.toLowerCase());
  const anonymous = await newSession();
  await app(anonymous).expectOk(
    "POST",
    `/public/ownership-transfers/${tokenOf(request.ownerUrl)}/confirmations`,
    {},
  );
  const newOwnerToken = tokenOf(request.newOwnerUrl);
  await app(anonymous).expectOk(
    "POST",
    `/public/ownership-transfers/${newOwnerToken}/confirmations`,
    {},
  );
  const done = await app(anonymous).page(`/public/ownership-transfers/${newOwnerToken}`);
  expect(done.props.transfer.completed).toBe(true);

  const accounts = await accountsOf(other);
  expect(accounts.map((a) => a.name).toSorted()).toEqual([
    "Hlavní přihlášení s.r.o.",
    "Slučovaná s.r.o.",
  ]);
});

test("only the owner's password starts a transfer", async () => {
  const owner = await createAccount("Bez předání");
  const res = await app(owner.request).send("POST", "/settings/ownership-transfers", {
    password: "wrong-password-1",
    email: "someone@fakturace.test",
  });
  expect(res.status).toBe(422);
  expect((res.body as { errors: Record<string, string[]> }).errors.password).toBeDefined();
});
