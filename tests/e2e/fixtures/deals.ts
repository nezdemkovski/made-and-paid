import type { APIRequestContext } from "@playwright/test";

import { app, today, unique } from "./app";
import { createContact } from "./contacts";

export type Flow = { id: number; name: string; stages: { id: number; name: string }[] };
export type Deal = {
  id: number;
  name: string;
  contact_id: number;
  deal_stage_id: number;
  status: string;
  owner_name: string;
  [key: string]: any;
};

export const createFlow = async (request: APIRequestContext, name = unique("Typ")) => {
  const client = app(request);
  await client.expectOk("POST", "/settings/deal-flows", {
    name,
    stages: [{ name: "Oslovení" }, { name: "Nabídka poslána" }, { name: "Vyjednávání" }],
  });
  const { flows } = await client.props("/settings/deal-flows");
  return (flows as Flow[]).find((f) => f.name === name)!;
};

export const dealOf = async (request: APIRequestContext, id: number) =>
  (await app(request).props(`/deals/${id}`)).deal as Deal;

export const createDeal = async (
  request: APIRequestContext,
  data: { deal_flow_id: number; contact_id?: number } & Record<string, unknown>,
) => {
  const contact_id = data.contact_id ?? (await createContact(request)).id;
  const sent = await app(request).expectOk("POST", "/deals", {
    name: unique("Deal"),
    amount: "50000",
    ...data,
    contact_id,
  });
  return dealOf(request, sent.id!);
};

export const boardOf = async (request: APIRequestContext, flowId: number) =>
  (await app(request).props(`/deal-board?deal_flow_id=${flowId}`)).board as {
    columns: { stage_id: number; name: string; deals: { id: number }[]; total: string }[];
  };

export const addNextStep = (
  request: APIRequestContext,
  dealId: number,
  step: { name: string; due_on?: string; assignee_id?: number },
) => app(request).expectOk("POST", `/deals/${dealId}/next-steps`, { due_on: today(), ...step });

export const closeDeal = (request: APIRequestContext, dealId: number, status: "won" | "lost") =>
  app(request).expectOk("POST", `/deals/${dealId}/closure`, { status });
