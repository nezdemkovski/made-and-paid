import type { APIRequestContext } from "@playwright/test";

import { app, unique } from "./app";

export type Contact = { id: number; name: string; [key: string]: any };

export const contactOf = async (request: APIRequestContext, id: number) =>
  (await app(request).props(`/contacts/${id}`)).contact as Contact;

export const createContact = async (
  request: APIRequestContext,
  data: Record<string, unknown> = {},
): Promise<Contact> => {
  const sent = await app(request).expectOk("POST", "/contacts", {
    type: "customer",
    name: unique("Client"),
    street: "Testovací 1",
    city: "Praha",
    zip: "110 00",
    country: "CZ",
    registration_no: "12345678",
    ...data,
  });
  return contactOf(request, sent.id!);
};

export const updateContact = async (
  request: APIRequestContext,
  id: number,
  changes: Record<string, unknown>,
) => {
  const client = app(request);
  const { contact } = await client.props(`/contacts/${id}/edit`);
  return client.send("PATCH", `/contacts/${id}`, { ...contact, ...changes });
};
