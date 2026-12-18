import type { PaymentMethod } from "@/types/documents";

export const ListKind = {
  Invoices: "invoices",
  Estimates: "estimates",
  Expenses: "expenses",
} as const;
export type ListKind = (typeof ListKind)[keyof typeof ListKind];

export const ListPeriod = {
  ThisMonth: "this_month",
  LastMonth: "last_month",
  ThisQuarter: "this_quarter",
  LastQuarter: "last_quarter",
  ThisYear: "this_year",
  LastYear: "last_year",
} as const;
export type ListPeriod = (typeof ListPeriod)[keyof typeof ListPeriod];
export const DateBasis = {
  Issued: "issued",
  Taxable: "taxable",
  Paid: "paid",
  Received: "received",
  Expires: "expires",
} as const;
export type DateBasis = (typeof DateBasis)[keyof typeof DateBasis];
export const PaidAmount = {
  Less: "less",
  More: "more",
} as const;
export type PaidAmount = (typeof PaidAmount)[keyof typeof PaidAmount];
export const YesNo = {
  Yes: "yes",
  No: "no",
} as const;
export type YesNo = (typeof YesNo)[keyof typeof YesNo];
export const LockState = {
  Unlocked: "unlocked",
  Locked: "locked",
} as const;
export type LockState = (typeof LockState)[keyof typeof LockState];
export const Attachment = {
  With: "with",
  Without: "without",
} as const;
export type Attachment = (typeof Attachment)[keyof typeof Attachment];

export type PeriodOption = { value: ListPeriod; from: string; to: string };

export type ListFilters = {
  q?: string;
  contact_ids?: number[];
  tag_ids?: number[];
  currencies?: string[];
  period?: ListPeriod;
  date_basis?: DateBasis;
  date_from?: string;
  date_to?: string;
  amount_from?: string;
  amount_to?: string;
  statuses?: string[];
  documents?: string[];
  payment_methods?: PaymentMethod[];
  countries?: string[];
  paid_amount?: PaidAmount;
  reverse_charge?: YesNo;
  tax_deductible?: YesNo;
  attachment?: Attachment;
  lock?: LockState;
};

export type ListMoreOptions = {
  statuses: string[];
  documents?: string[];
  amount: boolean;
  payment_methods?: PaymentMethod[];
  countries: boolean;
  paid_amounts?: PaidAmount[];
  reverse_charge?: YesNo[];
  tax_deductible?: YesNo[];
  attachments?: Attachment[];
  locks?: LockState[];
  date_bases: DateBasis[];
};

type ValueFacet = { value: string; count: number };

export type ListFacets = {
  contacts_limited: boolean;
  contacts: { id: number; name: string; count: number }[];
  tags: { id: number; name: string; color: string; count: number }[];
  currencies: { code: string; count: number }[];
  statuses: ValueFacet[];
  documents: ValueFacet[] | null;
  payment_methods: ValueFacet[] | null;
  countries: ValueFacet[];
};

export const SortOrder = {
  Asc: "asc",
  Desc: "desc",
} as const;
export type SortOrder = (typeof SortOrder)[keyof typeof SortOrder];

export const SelectionState = {
  None: "none",
  Some: "some",
  All: "all",
} as const;
export type SelectionState = (typeof SelectionState)[keyof typeof SelectionState];
