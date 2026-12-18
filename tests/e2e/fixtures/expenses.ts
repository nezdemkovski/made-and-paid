import type { APIRequestContext } from "@playwright/test";

import { app, today } from "./app";
import { line } from "./documents";

export type Expense = {
  id: number;
  number: string;
  status: string;
  total: string;
  payment_reference: string | null;
  [key: string]: any;
};

export const expenseOf = async (request: APIRequestContext, id: number) =>
  (await app(request).props(`/expenses/${id}`)).expense as Expense;

export const createExpense = async (
  request: APIRequestContext,
  {
    price = "1000",
    name = "Kancelářské potřeby",
    ...data
  }: { price?: string | number; name?: string } & Record<string, unknown> = {},
) => {
  const sent = await app(request).expectOk("POST", "/expenses", {
    issued_on: today(),
    lines: [line(price, name)],
    ...data,
  });
  return expenseOf(request, sent.id!);
};

export const payExpense = async (request: APIRequestContext, id: number, paid_on?: string) => {
  await app(request).expectOk("POST", `/expenses/${id}/paid`, paid_on ? { paid_on } : {});
  return expenseOf(request, id);
};

export const lockExpense = async (request: APIRequestContext, id: number) => {
  await app(request).expectOk("POST", `/expenses/${id}/lock`);
  return expenseOf(request, id);
};

export const deleteExpense = (request: APIRequestContext, id: number) =>
  app(request).expectOk("DELETE", `/expenses/${id}`);

export const recordExpensePayment = async (
  request: APIRequestContext,
  id: number,
  payment: { amount: string | number; paid_on?: string } & Record<string, unknown>,
) => {
  await app(request).expectOk("POST", `/expenses/${id}/payments`, {
    paid_on: today(),
    ...payment,
    amount: String(payment.amount),
  });
  return expenseOf(request, id);
};
