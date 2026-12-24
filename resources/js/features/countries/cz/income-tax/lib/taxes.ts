import { CountryCode } from "@/types/countries";
import type { FlatTaxBand, TaxYear } from "@/types/taxes";

interface TaxYearConstants {
  min_social: string;
  min_social_base: string;
  min_reduced_social: string | null;
  min_reduced_social_base: string | null;
  min_health: string;
  basic_discount: string;
  spouse_discount: string;
  spouse_income_limit: string;
  child_benefits: string[];
  mortgage_cap: string;
  mortgage_cap_after_2021: string;
  savings_cap: string;
  pension_threshold: string;
  child_bonus_income: string;
}

interface TaxYearDetails {
  constants: TaxYearConstants;
  health_prefill: { with_minimum: string; without_minimum: string | null };
  student_credit: boolean;
  registration_credit: boolean;
  eet_off_bands: FlatTaxBand[];
  social_prefill: { normal: string; reduced: string }[];
}

export const taxYearDetails = (data: TaxYear) => data.details as TaxYearDetails;

export const NATIONALITIES_FIRST = [CountryCode.Czechia, CountryCode.Slovakia] as const;

export const AccountingSoftware = {
  Other: "other",
  None: "none",
} as const;
export type AccountingSoftware = (typeof AccountingSoftware)[keyof typeof AccountingSoftware];

export const ACCOUNTING_SOFTWARE = [
  "Pohoda",
  "Money S3",
  "Helios",
  "EKONOM",
  "ABRA Flexi",
  "Ježek DUEL",
  "Premier",
  "MRP",
  "Stereo Kastner",
  "Harmonik",
  AccountingSoftware.Other,
  AccountingSoftware.None,
] as const;

export const TAX_OFFICES = [
  "Finanční úřad pro hlavní město Prahu",
  "Finanční úřad pro Středočeský kraj",
  "Finanční úřad pro Jihočeský kraj",
  "Finanční úřad pro Plzeňský kraj",
  "Finanční úřad pro Karlovarský kraj",
  "Finanční úřad pro Ústecký kraj",
  "Finanční úřad pro Liberecký kraj",
  "Finanční úřad pro Královéhradecký kraj",
  "Finanční úřad pro Pardubický kraj",
  "Finanční úřad pro Kraj Vysočina",
  "Finanční úřad pro Jihomoravský kraj",
  "Finanční úřad pro Olomoucký kraj",
  "Finanční úřad pro Moravskoslezský kraj",
  "Finanční úřad pro Zlínský kraj",
  "Specializovaný finanční úřad",
] as const;
