import type { APIRequestContext } from "@playwright/test";

import { app } from "./app";

export type TaxYear = {
  year: number;
  reduced_social_insurance: boolean;
  advances: {
    month: number;
    social: string;
    health: string;
    income_tax: string;
    side_activity: boolean;
  }[];
  deductions: { gifts: string[]; [kind: string]: string[] };
  children: { months: number; handicapped: boolean }[];
  details: {
    health_prefill: { with_minimum: string; without_minimum: string | null };
    student_credit: boolean;
    registration_credit: boolean;
    eet_off_bands: string[];
    social_prefill: { normal: string; reduced: string }[];
    constants: { min_social: string; min_health: string; [key: string]: unknown };
  };
  [key: string]: unknown;
};

export type TaxEstimate = {
  income: string;
  expenses: string;
  profit: string;
  rows: { kind: string; due: string; paid: string; balance: string; underpayment: string }[];
  [key: string]: unknown;
};

export const taxSettingsOf = async (request: APIRequestContext) =>
  (await app(request).props("/settings/taxes/profile")).settings as Record<string, any>;

export const taxYearOf = async (request: APIRequestContext, year: number) =>
  (await app(request).props(`/settings/taxes?year=${year}`)).taxYear as TaxYear;

export const taxEstimateOf = async (request: APIRequestContext, year: number) =>
  (await app(request).partial(`/settings/taxes?year=${year}`, ["estimate"]))
    .estimate as TaxEstimate;
