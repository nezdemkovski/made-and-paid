import type { APIRequestContext } from "@playwright/test";

import { app, today } from "./app";
import { line } from "./documents";

export type Estimate = {
  id: number;
  number: string | null;
  status: string;
  total: string;
  [key: string]: any;
};

export const estimateOf = async (request: APIRequestContext, id: number) =>
  (await app(request).props(`/estimates/${id}`)).estimate as Estimate;

export const createEstimate = async (
  request: APIRequestContext,
  {
    price = "1000",
    name = "Vývoj softwaru",
    ...data
  }: { contact_id?: number; price?: string | number; name?: string } & Record<string, unknown>,
) => {
  const sent = await app(request).expectOk("POST", "/estimates", {
    issued_on: today(),
    lines: [line(price, name)],
    ...data,
  });
  return estimateOf(request, sent.id!);
};

const change = (method: string, step: string) => async (request: APIRequestContext, id: number) => {
  await app(request).expectOk(method, `/estimates/${id}/${step}`);
  return estimateOf(request, id);
};

export const orderEstimate = change("POST", "order");
export const rejectEstimate = change("POST", "rejection");
export const markEstimateSent = change("POST", "sent");
