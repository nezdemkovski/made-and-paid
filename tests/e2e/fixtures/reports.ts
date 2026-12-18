import type { APIRequestContext } from "@playwright/test";

import { app } from "./app";

export type ReportRow = {
  key: string;
  income: string;
  expenses: string;
  result: string;
  income_yoy: string | null;
  [key: string]: unknown;
};

export type YearReport = {
  rows: ReportRow[];
  totals: ReportRow;
  turnover: { amount: string; limit: string; [key: string]: unknown };
};

export type TagReport = {
  totals: { income: string; expenses: string; result: string };
  tags: { tag_id: number | null; name: string | null; income: string; expenses: string }[];
  invoices: { id: number; number: string }[];
  expenses: { id: number }[];
};

export type RankingRow = { contact_id: number; name: string; amount: string; count: number };

export type Rankings = Record<"customers" | "debtors" | "suppliers" | "creditors", RankingRow[]>;

export const yearReportOf = async (request: APIRequestContext, query: string) =>
  (await app(request).props(`/reports?${query}`)).report as YearReport;

export const tagReportOf = async (request: APIRequestContext, query: string) =>
  (await app(request).props(`/reports/tags?${query}`)).report as TagReport;

export const rankingsOf = async (request: APIRequestContext, year: number) =>
  (await app(request).props(`/reports/rankings?year=${year}`)).rankings as Rankings;

export const reportTagsOf = async (request: APIRequestContext, year: number) =>
  (await app(request).props(`/reports/tags?year=${year}`)).tags as { id: number; name: string }[];
