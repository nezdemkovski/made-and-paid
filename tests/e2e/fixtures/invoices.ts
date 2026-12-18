import type { APIRequestContext } from "@playwright/test";

import { app, today } from "./app";
import { line } from "./documents";

export type Invoice = {
  id: number;
  number: string | null;
  token: string;
  status: string;
  total: string;
  remaining: string;
  [key: string]: any;
};

export const invoiceOf = async (request: APIRequestContext, id: number) =>
  (await app(request).props(`/invoices/${id}`)).invoice as Invoice;

export const createInvoice = async (
  request: APIRequestContext,
  {
    price = "1000",
    name = "Vývoj softwaru",
    ...data
  }: { contact_id?: number; price?: string | number; name?: string } & Record<string, unknown>,
) => {
  const sent = await app(request).expectOk("POST", "/invoices", {
    issued_on: today(),
    lines: [line(price, name)],
    ...data,
  });
  return invoiceOf(request, sent.id!);
};

const change = (method: string, step: string) => async (request: APIRequestContext, id: number) => {
  await app(request).expectOk(method, `/invoices/${id}/${step}`);
  return invoiceOf(request, id);
};

export const payInvoice = change("POST", "paid");
export const unpayInvoice = change("DELETE", "paid");
export const lockInvoice = change("POST", "lock");
export const unlockInvoice = change("DELETE", "lock");
export const markInvoiceSent = change("POST", "sent");
export const cancelInvoice = change("POST", "cancellation");
export const markInvoiceUncollectible = change("POST", "uncollectible");

export const deleteInvoice = (request: APIRequestContext, id: number) =>
  app(request).expectOk("DELETE", `/invoices/${id}`);

export const recordInvoicePayment = async (
  request: APIRequestContext,
  id: number,
  payment: { amount: string | number; paid_on?: string } & Record<string, unknown>,
) => {
  await app(request).expectOk("POST", `/invoices/${id}/payments`, {
    paid_on: today(),
    ...payment,
    amount: String(payment.amount),
  });
  return invoiceOf(request, id);
};
