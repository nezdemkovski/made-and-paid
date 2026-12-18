export const EetSaleStatus = {
  Pending: "pending",
  Recorded: "recorded",
  RecordedWithWarning: "recorded_with_warning",
  WaitingForCertificate: "waiting_for_certificate",
  Rejected: "rejected",
  Cancelled: "cancelled",
} as const;
export type EetSaleStatus = (typeof EetSaleStatus)[keyof typeof EetSaleStatus];

export const EetSaleKind = {
  Sale: "sale",
  Storno: "storno",
} as const;
export type EetSaleKind = (typeof EetSaleKind)[keyof typeof EetSaleKind];

export const EetEnvironment = {
  Playground: "playground",
  Production: "production",
} as const;
export type EetEnvironment = (typeof EetEnvironment)[keyof typeof EetEnvironment];

export interface EetSettings {
  configured: boolean;
  eic: string;
  unit_number: string;
  cash_register: string;
  invoice_default: boolean;
  playground: boolean;
  playground_available: boolean;
  certificate_subject: string | null;
  certificate_expires_at: string | null;
  renewal_error: string | null;
}

export interface EetSaleView {
  id: number;
  invoice_id: number;
  kind: EetSaleKind;
  status: EetSaleStatus;
  environment: EetEnvironment;
  number: string;
  total: string;
  sold_at: string;
  pok: string | null;
  error: string | null;
  client_name: string | null;
}

export interface InvoiceEet {
  status: EetSaleStatus;
  pok: string | null;
  error: string | null;
}

export interface EetCertificateWarning {
  expires_at: string;
  reason: string | null;
}
