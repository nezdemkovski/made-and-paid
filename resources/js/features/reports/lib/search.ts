import { router } from "@inertiajs/react";

import type { ReportFilters } from "@/types/reports";
import { ReportBasis, ReportPeriod } from "@/types/reports";

export type ReportQuery = Partial<ReportFilters> & Record<string, string | number | undefined>;

const DEFAULTS: Record<string, string> = {
  period: ReportPeriod.Months,
  basis: ReportBasis.Issued,
};

export const reportParams = (query: ReportQuery) =>
  Object.fromEntries(
    Object.entries(query).filter(
      ([key, value]) => value !== undefined && value !== "" && DEFAULTS[key] !== value,
    ),
  ) as Record<string, string | number>;

export const reportHref = (path: string, query: ReportQuery) => {
  const params = new URLSearchParams(
    Object.entries(reportParams(query)).map(([k, v]) => [k, String(v)]),
  ).toString();
  return params ? `${path}?${params}` : path;
};

export const visitReport = (path: string, query: ReportQuery) =>
  router.get(path, reportParams(query), {
    preserveState: true,
    preserveScroll: true,
    replace: true,
  });

export const cashBasis = (basis: ReportBasis | undefined) =>
  basis === ReportBasis.Paid || basis === ReportBasis.Cashflow;
