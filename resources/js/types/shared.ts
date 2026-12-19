import type { Language } from "@/i18n";
import type { DocumentLanguage } from "@/types/documents";
import type { DashboardPanel } from "@/types/dashboard";
import type { TodoBadge } from "@/types/todos";

export const Role = {
  Owner: "owner",
  Write: "write",
  Read: "read",
  Accountant: "accountant",
} as const;
export type Role = (typeof Role)[keyof typeof Role];
export const Section = {
  Invoices: "invoices",
  Expenses: "expenses",
  Reports: "reports",
  Contacts: "contacts",
  Settings: "settings",
} as const;
export type Section = (typeof Section)[keyof typeof Section];
export const MenuItem = {
  Invoices: "invoices",
  Expenses: "expenses",
  Deals: "deals",
  Inventory: "inventory",
  Subjects: "subjects",
  Reports: "reports",
} as const;
export type MenuItem = (typeof MenuItem)[keyof typeof MenuItem];
export const AppTheme = {
  Light: "light",
  Dark: "dark",
  Auto: "auto",
} as const;
export type AppTheme = (typeof AppTheme)[keyof typeof AppTheme];

export interface SignedInUser {
  id: number;
  name: string;
  email: string;
}

export const Fiscalization = { None: "none", Eet: "eet" } as const;
export type Fiscalization = (typeof Fiscalization)[keyof typeof Fiscalization];

export const LocalInvoiceFormat = { Isdoc: "isdoc" } as const;
export type LocalInvoiceFormat = (typeof LocalInvoiceFormat)[keyof typeof LocalInvoiceFormat];

export const CountryFeature = {
  VatFilings: "vatFilings",
  IncomeTax: "incomeTax",
  VatThreshold: "vatThreshold",
  DailyExchangeRates: "dailyExchangeRates",
  AutomaticPaymentReference: "automaticPaymentReference",
  DomesticBankLookup: "domesticBankLookup",
  PaymentQRCode: "paymentQRCode",
  VatReportingFields: "vatReportingFields",
  RegistrationGuidance: "registrationGuidance",
  CompanyRegistry: "companyRegistry",
} as const;
export type CountryFeature = (typeof CountryFeature)[keyof typeof CountryFeature];

export interface CountryCapabilities extends Record<CountryFeature, boolean> {
  fiscalization: Fiscalization;
  localInvoiceFormat?: LocalInvoiceFormat;
}

export interface CurrentAccount {
  capabilities: CountryCapabilities;
  id: number;
  name: string;
  role: Role;
  sections: Section[];
  local_currency: string;
  time_zone: string;
  country: string;
}

export interface AccountChoice {
  country: string;
  id: number;
  name: string;
  registration_no: string | null;
  role: Role;
  current: boolean;
  default: boolean;
}

export interface Access {
  owner: boolean;
  menu_items: MenuItem[];
  panels: DashboardPanel[];
  writable_sections: Section[];
  manage_members: boolean;
}

export interface Preferences {
  interface_language: Language | null;
  language: typeof DocumentLanguage.Cz | typeof DocumentLanguage.En | typeof DocumentLanguage.De;
  app_theme: AppTheme;
  monthly_summary: boolean;
}

export interface SharedProps {
  connectedAppsEnabled: boolean;
  status: string | null;
  auth: { user: SignedInUser | null; password_confirmed: boolean };
  account: CurrentAccount | null;
  accounts: AccountChoice[] | null;
  access: Access | null;
  preferences: Preferences | null;
  inboxCount: number | null;
  todos?: TodoBadge | null;
  today: string;
  minYear: number;
  maxYear: number;
}

export interface Problem {
  code: string;
  message: string;
}

export type Lookup<T> = T | { error: Problem; errors?: Record<string, string[]> };

export interface PageLink {
  url: string | null;
  label: string;
  page?: number;
  active: boolean;
}

export interface Paginator<T> {
  data: T[];
  current_page: number;
  last_page: number;
  per_page: number;
  total: number;
  links: PageLink[];
}

export interface SummaryCard {
  count: number;
  amount: string;
}

export const FormMethod = {
  Post: "post",
  Put: "put",
} as const;
export type FormMethod = (typeof FormMethod)[keyof typeof FormMethod];

export const VisitMethod = { ...FormMethod, Get: "get", Delete: "delete" } as const;
export type VisitMethod = (typeof VisitMethod)[keyof typeof VisitMethod];
