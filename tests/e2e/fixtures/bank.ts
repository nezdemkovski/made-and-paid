import type { APIRequestContext } from "@playwright/test";

import { TEST_USER } from "./user";
import { app } from "./app";
import { expenseOf } from "./expenses";

export type StatementResult = {
  format: string;
  imported: number;
  duplicates: number;
  paired: number;
  unpaired: number;
};

const columns: Record<string, string> = {
  date: "date_column",
  amount: "amount_column",
  credit: "credit_column",
  debit: "debit_column",
  paymentReference: "payment_reference_column",
  counterparty: "counterparty_column",
  counterpartyAccount: "counterparty_account_column",
  note: "note_column",
  externalId: "external_id_column",
};

export const uploadStatement = async (
  request: APIRequestContext,
  accountId: number,
  name: string,
  content: string,
  mapping: Record<string, number> = {},
): Promise<StatementResult> => {
  const client = app(request);
  const multipart: Record<string, any> = {
    file: { name, mimeType: "text/plain", buffer: Buffer.from(content) },
  };
  for (const [key, column] of Object.entries(mapping))
    multipart[columns[key] ?? key] = String(column);
  const sent = await client.expectOk("POST", `/bank/accounts/${accountId}/statements`, undefined, {
    multipart,
  });
  const page = (await client.page(new URL(sent.location!).pathname)) as any;
  const toast = page.flash?.toast;
  if (toast?.code !== "STATEMENT_IMPORTED")
    throw new Error(`no import result after the statement upload: ${JSON.stringify(page.flash)}`);
  return toast.params as StatementResult;
};

export const sendStatement = (
  request: APIRequestContext,
  accountId: number,
  name: string,
  csv: string,
  mapping: Record<string, number>,
) =>
  app(request).send("POST", `/bank/accounts/${accountId}/statements`, undefined, {
    multipart: {
      file: { name, mimeType: "text/csv", buffer: Buffer.from(csv) },
      ...Object.fromEntries(
        Object.entries(mapping).map(([k, v]) => [
          `${k.replace(/[A-Z]/g, (c) => `_${c.toLowerCase()}`)}_column`,
          String(v),
        ]),
      ),
    },
  });

export type LedgerAccount = {
  id: number;
  name: string;
  kind: string;
  currency: string;
  balance: string;
  [key: string]: any;
};
export type Movement = {
  id: number;
  amount: string;
  note: string | null;
  [key: string]: any;
};

export const ledgerAccounts = async (request: APIRequestContext) =>
  (await app(request).props("/bank/accounts")).ledgerAccounts as LedgerAccount[];

export const ledgerOf = async (request: APIRequestContext, id: number) => {
  const props = await app(request).props(`/bank/accounts/${id}`);
  const movements = props.movements;
  return {
    account: props.ledgerAccount as LedgerAccount,
    movements: (Array.isArray(movements) ? movements : (movements?.data ?? [])) as Movement[],
  };
};

export const updateLedger = async (
  request: APIRequestContext,
  id: number,
  changes: Record<string, unknown>,
) => {
  const { account } = await ledgerOf(request, id);
  const fields = [
    "name",
    "currency",
    "initial_balance",
    "balance_visibility",
    "pairing",
    "expense_pairing",
    "payment_adjustment",
    "active",
  ];
  const current = Object.fromEntries(fields.map((k) => [k, account[k]]));
  return app(request).expectOk("PATCH", `/bank/accounts/${id}`, { ...current, ...changes });
};

export const createCashRegister = async (
  request: APIRequestContext,
  data: { name: string; currency: string; initial_balance?: string | number },
) => {
  const sent = await app(request).expectOk("POST", "/bank/cash-registers", {
    ...data,
    ...(data.initial_balance !== undefined
      ? { initial_balance: String(data.initial_balance) }
      : {}),
  });
  return (await ledgerOf(request, sent.id!)).account;
};

export type BankAccount = { id: number; name: string; [key: string]: any };

export const bankAccounts = async (request: APIRequestContext) =>
  (await app(request).props("/settings/bank-accounts")).bankAccounts as BankAccount[];

export const createBankAccount = async (
  request: APIRequestContext,
  data: { name: string; currency: string } & Record<string, unknown>,
  password = TEST_USER.password,
) => {
  await app(request).expectOk("POST", "/settings/user/confirm-password", { password });
  await app(request).expectOk("POST", "/settings/bank-accounts", data);
  return (await bankAccounts(request)).filter((a) => a.name === data.name).at(-1)!;
};

const BANK_ACCOUNT_FIELDS = ["name", "number", "iban", "swift_bic", "currency", "is_default"];

export const updateBankAccount = async (
  request: APIRequestContext,
  id: number,
  changes: Record<string, unknown>,
) => {
  const account = (await bankAccounts(request)).find((a) => a.id === id)!;
  const current = Object.fromEntries(BANK_ACCOUNT_FIELDS.map((k) => [k, account[k] ?? null]));
  return app(request).expectOk("PATCH", `/settings/bank-accounts/${id}`, {
    ...current,
    ...changes,
  });
};

export const addMovement = (
  request: APIRequestContext,
  accountId: number,
  data: { paid_on: string; amount: string | number; note?: string; payment_reference?: string },
) =>
  app(request).expectOk("POST", `/bank/accounts/${accountId}/movements`, {
    ...data,
    amount: String(data.amount),
  });

export const deleteExpensePayments = async (request: APIRequestContext, id: number) => {
  for (const payment of (await expenseOf(request, id)).payments ?? [])
    await app(request).expectOk("DELETE", `/expenses/${id}/payments/${payment.id}`);
  return expenseOf(request, id);
};

export const updateLedgerAccount = (
  request: APIRequestContext,
  id: number,
  changes: Record<string, unknown>,
) => app(request).expectOk("PATCH", `/bank/accounts/${id}`, changes);

export const unpairedMovements = async (request: APIRequestContext) => {
  const { movements } = await app(request).props("/bank/unpaired");
  return (movements?.data ?? movements) as unknown[];
};
