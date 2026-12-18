export interface TagRef {
  id: number;
  name: string;
  color: string;
}

export interface TagUsage extends TagRef {
  invoice_count: number;
  expense_count: number;
}
