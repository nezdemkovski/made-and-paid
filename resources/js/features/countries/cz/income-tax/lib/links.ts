import { TaxTab } from "@/types/taxes";

export const taxesHref = (year: number, tab: TaxTab = TaxTab.Advances) =>
  tab === TaxTab.Deductions
    ? `/settings/taxes?year=${year}&tab=deductions`
    : `/settings/taxes?year=${year}`;
