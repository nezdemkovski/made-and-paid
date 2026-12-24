import { DocumentType, type DisplayStatus } from "@/types/invoices";

export const ExportDocumentType = {
  All: "all",
  Invoice: DocumentType.Invoice,
  TaxDocument: DocumentType.TaxDocument,
  Proforma: DocumentType.Proforma,
} as const;
export type ExportDocumentType = (typeof ExportDocumentType)[keyof typeof ExportDocumentType];

export type ExportInvoiceStatus = Exclude<DisplayStatus, typeof DisplayStatus.Draft>;

export const ExportKind = {
  Invoices: "invoices",
  Expenses: "expenses",
  Recurring: "recurring",
} as const;
export type ExportKind = (typeof ExportKind)[keyof typeof ExportKind];
export const ExportFormat = {
  Pdf: "pdf",
  Zip: "zip",
  Xlsx: "xlsx",
  Csv: "csv",
  IsdocZip: "isdoc.zip",
  XRechnungZip: "xrechnung.zip",
  UblZip: "ubl.zip",
  Xml: "xml",
} as const;
export type ExportFormat = (typeof ExportFormat)[keyof typeof ExportFormat];
export const ExportDateColumn = {
  Issued: "issued",
  Paid: "paid",
  Taxable: "taxable",
} as const;
export type ExportDateColumn = (typeof ExportDateColumn)[keyof typeof ExportDateColumn];

export interface ExportFilters {
  period?: string;
  year?: number;
  date_from?: string;
  date_to?: string;
  date_column?: ExportDateColumn;
  contact_id?: number;
  statuses?: ExportInvoiceStatus[];
  document_type?: ExportDocumentType;
  ids?: number[];
  lock_exported?: boolean;
}

export interface Export {
  id: number;
  kind: ExportKind;
  format: ExportFormat;
  status: ExportStatus;
  filters: ExportFilters;
  count: number;
  omitted_count: number;
  file_name: string;
  size: number;
  locked: boolean;
  created_at: string;
}

export interface ExportView extends Export {
  author: string | null;
}

export interface ExportOptions {
  kind: ExportKind;
  formats: ExportFormat[];
  statuses: ExportInvoiceStatus[];
  date_columns: ExportDateColumn[];
  period: string;
  year: number;
  years: number[];
  contact_id: number | null;
  e_invoices: ExportFormat[];
}

export const ExportStatus = {
  Pending: "pending",
  Ready: "ready",
  Failed: "failed",
} as const;
export type ExportStatus = (typeof ExportStatus)[keyof typeof ExportStatus];
