import type { ContactWithCounts } from "@/types/contacts";
import type { DealListItem } from "@/types/deals";
import type { EstimateListItem } from "@/types/estimates";
import type { EventView } from "@/types/events";
import type { ExpenseView } from "@/types/expenses";
import type { GeneratorView } from "@/types/generators";
import type { InvoiceListItem } from "@/types/invoices";
import type { Paginator } from "@/types/shared";
import type { TodoView } from "@/types/todos";

export const ContactDetailBasis = {
  Invoices: "invoices",
  Expenses: "expenses",
} as const;
export type ContactDetailBasis = (typeof ContactDetailBasis)[keyof typeof ContactDetailBasis];
export const ContactInvoiceScope = {
  Unpaid: "unpaid",
  Refunds: "refunds",
  Paid: "paid",
  TaxDocuments: "tax_documents",
  Cancelled: "cancelled",
} as const;
export type ContactInvoiceScope = (typeof ContactInvoiceScope)[keyof typeof ContactInvoiceScope];
export const ContactExpenseScope = {
  Unpaid: "unpaid",
  All: "all",
} as const;
export type ContactExpenseScope = (typeof ContactExpenseScope)[keyof typeof ContactExpenseScope];

export interface ContactOverview {
  year: number;
  basis: ContactDetailBasis;
  with_vat: boolean;
  chart: { month: number; amount: string }[];
  year_subtotal: string;
  year_total: string;
  document_count: number;
  documents_subtotal: string;
  documents_total: string;
  average_payment_delay: number | null;
}

export interface ContactInvoiceSection {
  scope: ContactInvoiceScope;
  count: number;
  total: string | null;
  items: InvoiceListItem[];
}

export interface ContactExpenseSection {
  scope: ContactExpenseScope;
  count: number;
  total: string;
  items: ExpenseView[];
}

export interface ContactEstimateSection {
  count: number;
  items: EstimateListItem[];
}

export interface ContactGenerators {
  recurring: GeneratorView[];
  templates: GeneratorView[];
}

export interface ContactDetailProps {
  overview?: ContactOverview;
  deals?: DealListItem[];
  events?: EventView[];
  moreEvents?: boolean;
  eventPage?: Paginator<EventView>;
  merge?: { contact: ContactWithCounts; candidates: ContactWithCounts[] };
  openTodos?: TodoView[];
  invoiceSections?: ContactInvoiceSection[];
  estimateSection?: ContactEstimateSection;
  generators?: ContactGenerators;
  expenseSections?: ContactExpenseSection[];
  invoices?: ContactInvoiceSection;
  estimates?: ContactEstimateSection;
  expenses?: ContactExpenseSection;
}
