import type { APIRequestContext } from "@playwright/test";

import { app } from "./app";

export type Generator = {
  id: number;
  name: string;
  occurrences: number;
  next_occurrence_on: string | null;
  active: boolean;
  [key: string]: any;
};

export const expenseGeneratorOf = async (request: APIRequestContext, id: number) =>
  (await app(request).props(`/expense-generators/${id}`)).generator as Generator;

export const expenseGenerators = async (request: APIRequestContext) =>
  (await app(request).props("/expense-generators")).generators as Generator[];

export const createExpenseGenerator = async (
  request: APIRequestContext,
  data: Record<string, unknown>,
) => {
  const sent = await app(request).expectOk("POST", "/expense-generators", data);
  return expenseGeneratorOf(request, sent.id!);
};

export const generatorOf = async (request: APIRequestContext, id: number) =>
  (await app(request).props(`/generators/${id}`)).generator as Generator;

export const generators = async (request: APIRequestContext, query = "") =>
  (await app(request).props(`/generators${query}`)).generators as Generator[];

export const createGenerator = async (
  request: APIRequestContext,
  data: Record<string, unknown>,
) => {
  const sent = await app(request).expectOk("POST", "/generators", data);
  return generatorOf(request, sent.id!);
};
