import type { DocumentContactOption } from "@/types/documents";
import type { EstimateListItem } from "@/types/estimates";
import type { ExpenseView } from "@/types/expenses";
import type { InvoiceListItem } from "@/types/invoices";

export interface QuickResults {
  invoices: InvoiceListItem[];
  estimates: EstimateListItem[];
  expenses: ExpenseView[];
  contacts: DocumentContactOption[];
}
