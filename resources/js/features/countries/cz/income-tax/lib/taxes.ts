import { CountryCode } from "@/types/countries";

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
