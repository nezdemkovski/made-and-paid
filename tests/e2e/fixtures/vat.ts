import type { APIRequestContext } from "@playwright/test";

import { app } from "./app";

export type VatPeriod = {
  code: string;
  documents: number;
  output_vat: string;
  deduction: string;
  result: string;
  [key: string]: unknown;
};

export const vatYearOf = async (request: APIRequestContext, year: number) =>
  (await app(request).props(`/vat-statements?year=${year}`)).vatYear as {
    periods: VatPeriod[];
    [key: string]: unknown;
  };
