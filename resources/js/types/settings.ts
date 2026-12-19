import type { VatMode } from "@/types/documents";
import type { Identity } from "@/lib/identities";

export const SettingsGroup = {
  Business: "business",
  Documents: "documents",
  Tax: "tax",
  Payments: "payments",
  Workflow: "workflow",
  Integrations: "integrations",
  Mail: "mail",
  Personal: "personal",
  Security: "security",
  Assistants: "assistants",
} as const;
export type SettingsGroup = (typeof SettingsGroup)[keyof typeof SettingsGroup];

export const SettingsIllustration = { ...SettingsGroup, Pipeline: "pipeline" } as const;
export type SettingsIllustration = (typeof SettingsIllustration)[keyof typeof SettingsIllustration];

export interface CountryDefaults {
  local_currency: string;
  time_zone: string;
  confirm_currency?: boolean;
}

export interface CompanyProfile {
  name: string;
  full_name: string | null;
  street: string | null;
  city: string | null;
  zip: string | null;
  country: string;
  time_zone: string;
  identities: Identity[];
  vat_no: string | null;
  vat_mode: VatMode;
  registration_note: string | null;
  email: string | null;
  phone: string | null;
  web: string | null;
  vat_payer: boolean;
  local_currency: string;
}

export const AppearanceTab = { Look: "look", Options: "options" } as const;
export type AppearanceTab = (typeof AppearanceTab)[keyof typeof AppearanceTab];
