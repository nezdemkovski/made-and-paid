import {
  HouseIcon,
  InvoiceIcon,
  FileSignatureIcon,
  ExpenseIcon,
  UsersIcon,
  BarChart3Icon,
  LandmarkIcon,
  GemIcon,
  BoxIcon,
  FolderExportIcon,
  InboxIcon,
} from "@/components/icons";
import type { NavTarget } from "@/features/navigation/lib/navigation";

const stamps = {
  dashboard: HouseIcon,
  invoices: InvoiceIcon,
  estimates: FileSignatureIcon,
  expenses: ExpenseIcon,
  subjects: UsersIcon,
  reports: BarChart3Icon,
  bank: LandmarkIcon,
  deals: GemIcon,
  inventory: BoxIcon,
  exports: FolderExportIcon,
  inbox: InboxIcon,
};

const aliases: Partial<Record<NavTarget["key"], keyof typeof stamps>> = {
  newInvoice: "invoices",
  newEstimate: "estimates",
  newExpense: "expenses",
  newInboxFile: "inbox",
  newSubject: "subjects",
  newDeal: "deals",
  newStockItem: "inventory",
  newPriceListItem: "inventory",
  newInventoryMoves: "inventory",
  newRecurringInvoice: "invoices",
  newRecurringExpense: "expenses",
  newTemplate: "estimates",
};

export function SectionArt({ item }: { item: NavTarget }) {
  const name = aliases[item.key] ?? item.key;
  return Object.hasOwn(stamps, name) ? (
    <SectionStamp name={name as keyof typeof stamps} />
  ) : (
    <item.icon className="size-6" />
  );
}

export function SectionStamp({ name }: { name: keyof typeof stamps }) {
  const Icon = stamps[name];
  return (
    <Icon className="size-6 shrink-0 transition-transform motion-safe:group-hover:-rotate-6 motion-safe:group-hover:scale-110" />
  );
}
