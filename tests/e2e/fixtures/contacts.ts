import type { APIRequestContext } from "@playwright/test";

import { app, unique } from "./app";
import declared from "../../../support/tax/country/identities.json" with { type: "json" };

type IdentityType = { key: string; role?: string };

const identityTypesOf = (country: string): IdentityType[] =>
  (declared as Record<string, IdentityType[]>)[country.toUpperCase()] ?? declared["*"];

export const registrationIdentity = (country: string, code: string) => ({
  type: identityTypesOf(country).find((t) => t.role === "registration")!.key,
  code,
});

export const otherIdentity = (country: string, code: string) => ({
  type: identityTypesOf(country).find((t) => t.role !== "registration")!.key,
  code,
});

export type Contact = { id: number; name: string; [key: string]: any };

export const contactOf = async (request: APIRequestContext, id: number) =>
  (await app(request).props(`/contacts/${id}`)).contact as Contact;

export const createContact = async (
  request: APIRequestContext,
  data: Record<string, unknown> = {},
): Promise<Contact> => {
  const country = (data.country as string | undefined) ?? "CZ";
  const sent = await app(request).expectOk("POST", "/contacts", {
    type: "customer",
    name: unique("Client"),
    street: "Testovací 1",
    city: "Praha",
    zip: "110 00",
    country,
    identities: [registrationIdentity(country, "12345678")],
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
