import type { AppHotkey, HotkeyChord, HotkeySequence } from "@tanstack/react-hotkeys";
import { Hotkeys } from "./hotkeys";
import type { IconComponent } from "@/components/icons";
import {
  ArrowLeftRightIcon,
  BarChart3Icon,
  BellIcon,
  BoxIcon,
  CopyIcon,
  ArrowDownToLineIcon,
  ArrowUpFromLineIcon,
  CalendarCheckIcon,
  ChartNoAxesColumnIcon,
  CircleCheckIcon,
  CircleXIcon,
  ClipboardCheckIcon,
  GoalIcon,
  PrinterIcon,
  ReceiptTextIcon,
  UserRoundClockIcon,
  WalletIcon,
  DownloadIcon,
  FileSignatureIcon,
  FileTextIcon,
  HandshakeIcon,
  HistoryIcon,
  InboxIcon,
  LandmarkIcon,
  LayoutDashboardIcon,
  MailIcon,
  PercentIcon,
  ReceiptIcon,
  RepeatIcon,
  SearchIcon,
  TagIcon,
  UserPlusIcon,
  UsersIcon,
} from "@/components/icons";

import type { resources } from "@/i18n";
import type { Gated } from "@/features/navigation/lib/shell-props";
import { CountryFeature, Fiscalization, MenuItem, Section } from "@/types/shared";

type ShellKey = keyof (typeof resources)["en"]["shell"]["items"];

export type NavTarget = Gated & {
  key: ShellKey;
  href: string;
  icon: IconComponent;
  shortcut?: AppHotkey<string, HotkeySequence>;
  children?: NavTarget[];
  paths?: string[];
  parent?: ShellKey;
};

export type QuickAddTarget = NavTarget & {
  group: 1 | 2 | 3;
  small?: boolean;
  menuShortcut?: AppHotkey<string, HotkeyChord>;
};

export const DASHBOARD: NavTarget = {
  key: "dashboard",
  href: "/dashboard",
  icon: LayoutDashboardIcon,
  shortcut: Hotkeys.GoToDashboard,
};

const recurring: NavTarget = {
  key: "recurringInvoices",
  href: "/generators?recurring=true",
  icon: RepeatIcon,
  shortcut: Hotkeys.GoToRecurringInvoices,
  section: Section.Invoices,
};
const templates: NavTarget = {
  key: "templates",
  href: "/generators?recurring=false",
  icon: CopyIcon,
  shortcut: Hotkeys.GoToTemplates,
  section: Section.Invoices,
};
const estimates: NavTarget = {
  key: "estimates",
  href: "/estimates",
  icon: FileSignatureIcon,
  shortcut: Hotkeys.GoToEstimates,
  section: Section.Invoices,
  paths: ["/drafts/estimates", "/trashed-estimates"],
};
const contacts: NavTarget = {
  key: "allSubjects",
  href: "/contacts",
  icon: UsersIcon,
  shortcut: Hotkeys.GoToAllContacts,
  section: Section.Contacts,
};
const vat: NavTarget = {
  key: "vatStatements",
  capability: CountryFeature.VatFilings,
  href: "/vat-statements",
  icon: PercentIcon,
  shortcut: Hotkeys.GoToVatStatements,
  section: Section.Reports,
};
const events: NavTarget = {
  key: "events",
  href: "/events",
  icon: HistoryIcon,
  shortcut: Hotkeys.GoToEvents,
};
const invoiceExport: NavTarget = {
  key: "invoiceExport",
  href: "/exports/create?kind=invoices",
  icon: DownloadIcon,
  shortcut: Hotkeys.ExportInvoices,
  section: Section.Reports,
};

export const SECTION_NAV: NavTarget[] = [
  DASHBOARD,
  {
    key: "invoices",
    href: "/invoices",
    icon: FileTextIcon,
    shortcut: Hotkeys.GoToInvoices,
    menuItem: MenuItem.Invoices,
    paths: ["/generators", "/trashed-invoices", "/drafts/invoices"],
    children: [
      recurring,
      templates,
      { key: "scheduledEmails", href: "/scheduled-emails", icon: MailIcon },
      { key: "printHistory", href: "/invoice-bundles", icon: PrinterIcon },
    ],
  },
  estimates,
  {
    key: "expenses",
    href: "/expenses",
    icon: ReceiptIcon,
    shortcut: Hotkeys.GoToExpenses,
    menuItem: MenuItem.Expenses,
    paths: ["/trashed-expenses", "/bulk-expenses"],
    children: [{ key: "recurringExpenses", href: "/expense-generators", icon: RepeatIcon }],
  },
  {
    key: "subjects",
    href: "/contacts/overview",
    icon: UsersIcon,
    shortcut: Hotkeys.GoToContacts,
    menuItem: MenuItem.Subjects,
    paths: ["/contacts", "/contact-exports"],
    children: [
      contacts,
      { key: "uninvoiced", href: "/contacts/lately-uninvoiced", icon: UserRoundClockIcon },
      { key: "importContacts", href: "/contact-imports/create", icon: ArrowDownToLineIcon },
      { key: "exportContacts", href: "/contacts/export", icon: ArrowUpFromLineIcon },
    ],
  },
  {
    key: "deals",
    href: "/deal-board",
    icon: HandshakeIcon,
    menuItem: MenuItem.Deals,
    paths: ["/deals"],
    children: [
      { key: "nextSteps", href: "/deal-next-steps", icon: CalendarCheckIcon },
      { key: "won", href: "/deals?status=won", icon: CircleCheckIcon },
      { key: "lost", href: "/deals?status=lost", icon: CircleXIcon },
    ],
  },
  {
    key: "inventory",
    href: "/inventory-items",
    icon: BoxIcon,
    menuItem: MenuItem.Inventory,
    paths: ["/inventory-batches", "/inventory-export", "/inventory-stocktake"],
    children: [
      { key: "priceList", href: "/inventory-items?filter=price_list", icon: TagIcon },
      { key: "movements", href: "/inventory-moves", icon: ArrowLeftRightIcon },
      {
        key: "stocktake",
        href: "/inventory-imports/create?view=stocktake",
        icon: ClipboardCheckIcon,
      },
      { key: "importInventory", href: "/inventory-imports/create", icon: ArrowDownToLineIcon },
      {
        key: "exportInventory",
        href: "/inventory-imports/create?view=export",
        icon: ArrowUpFromLineIcon,
      },
    ],
  },
  {
    key: "bank",
    href: "/bank",
    icon: LandmarkIcon,
    section: Section.Expenses,
    children: [
      { key: "ledgerAccounts", href: "/bank/accounts", icon: WalletIcon },
      { key: "unpaired", href: "/bank/unpaired", icon: ArrowLeftRightIcon },
      {
        key: "eetSales",
        capability: { fiscalization: Fiscalization.Eet },
        href: "/bank/eet-sales",
        icon: ReceiptTextIcon,
      },
    ],
  },
  { key: "inbox", href: "/inbox", icon: InboxIcon, section: Section.Expenses },
  {
    key: "reports",
    href: "/reports",
    icon: BarChart3Icon,
    shortcut: Hotkeys.GoToReports,
    menuItem: MenuItem.Reports,
    children: [
      { key: "tags", href: "/reports/tags", icon: TagIcon },
      { key: "rankings", href: "/reports/rankings", icon: ChartNoAxesColumnIcon },
      { key: "goals", href: "/reports/goals", icon: GoalIcon },
      vat,
      {
        key: "taxes",
        capability: CountryFeature.IncomeTax,
        href: "/settings/taxes",
        icon: ReceiptTextIcon,
      },
    ],
  },
  {
    key: "exports",
    href: "/exports",
    icon: DownloadIcon,
    section: Section.Reports,
    shortcut: Hotkeys.GoToExports,
    children: [
      invoiceExport,
      { key: "expenseExport", href: "/exports/create?kind=expenses", icon: ReceiptIcon },
      { key: "recurringExport", href: "/exports/create?kind=recurring", icon: RepeatIcon },
    ],
  },
];

export const JUMP_TO: NavTarget[] = [
  ...SECTION_NAV,
  { key: "notifications", href: "/todos", icon: BellIcon, shortcut: Hotkeys.GoToNotifications },
  events,
  ...SECTION_NAV.flatMap(
    (parent) =>
      parent.children?.map((child) => ({
        section: parent.section,
        menuItem: parent.menuItem,
        parent: parent.key,
        ...child,
      })) ?? [],
  ),
];

export const QUICK_ADD: QuickAddTarget[] = [
  {
    key: "newInvoice",
    menuShortcut: Hotkeys.MenuInvoice,
    href: "/invoices/create",
    icon: FileTextIcon,
    shortcut: Hotkeys.CreateInvoice,
    section: Section.Invoices,
    group: 1,
  },
  {
    key: "newEstimate",
    menuShortcut: Hotkeys.MenuEstimate,
    href: "/estimates/create",
    icon: FileSignatureIcon,
    shortcut: Hotkeys.CreateEstimate,
    section: Section.Invoices,
    group: 1,
  },
  {
    key: "newExpense",
    menuShortcut: Hotkeys.MenuExpense,
    href: "/expenses/create",
    icon: ReceiptIcon,
    shortcut: Hotkeys.CreateExpense,
    section: Section.Expenses,
    group: 2,
  },
  {
    key: "newInboxFile",
    menuShortcut: Hotkeys.MenuInboxFile,
    href: "/inbox",
    icon: InboxIcon,
    section: Section.Expenses,
    group: 2,
    small: true,
  },
  {
    key: "newSubject",
    menuShortcut: Hotkeys.MenuContact,
    href: "/contacts/create",
    icon: UserPlusIcon,
    shortcut: Hotkeys.CreateContact,
    section: Section.Contacts,
    group: 3,
    small: true,
  },
  {
    key: "newTemplate",
    menuShortcut: Hotkeys.MenuTemplate,
    href: "/generators/create",
    icon: CopyIcon,
    shortcut: Hotkeys.CreateTemplate,
    section: Section.Invoices,
    group: 3,
    small: true,
  },
  {
    key: "newRecurringInvoice",
    menuShortcut: Hotkeys.MenuRecurringInvoice,
    href: "/generators/create?recurring=true",
    icon: RepeatIcon,
    shortcut: Hotkeys.CreateRecurringInvoice,
    section: Section.Invoices,
    group: 3,
    small: true,
  },
  {
    key: "newRecurringExpense",
    href: "/expense-generators/create",
    icon: RepeatIcon,
    section: Section.Expenses,
    group: 3,
    small: true,
  },
  {
    key: "newDeal",
    href: "/deals/create",
    icon: HandshakeIcon,
    section: Section.Contacts,
    group: 3,
    small: true,
  },
  {
    key: "newStockItem",
    href: "/inventory-items/create?kind=stock",
    icon: BoxIcon,
    section: Section.Invoices,
    group: 3,
    small: true,
  },
  {
    key: "newPriceListItem",
    href: "/inventory-items/create?kind=price_list",
    icon: TagIcon,
    section: Section.Invoices,
    group: 3,
    small: true,
  },
  {
    key: "newInventoryMoves",
    href: "/inventory-batches/create",
    icon: ArrowLeftRightIcon,
    section: Section.Invoices,
    group: 3,
    small: true,
  },
];

export const INVOICE_SEARCH: NavTarget = {
  key: "searchInvoices",
  href: "/invoices?focus=1",
  icon: SearchIcon,
  shortcut: Hotkeys.SearchInvoices,
  section: Section.Invoices,
};

export type ShortcutTarget = NavTarget & { shortcut: NonNullable<NavTarget["shortcut"]> };

const hasShortcut = <T extends NavTarget>(target: T): target is T & ShortcutTarget =>
  !!target.shortcut;

export const SHORTCUT_TARGETS = [...JUMP_TO, INVOICE_SEARCH].filter(hasShortcut);

export const QUICK_ADD_SHORTCUTS = QUICK_ADD.filter(hasShortcut);

const PRIMARY_CREATE: [prefix: string, key: ShellKey][] = [
  ["/estimates", "newEstimate"],
  ["/drafts/estimates", "newEstimate"],
  ["/generators?recurring=true", "newRecurringInvoice"],
  ["/generators", "newTemplate"],
  ["/expense-generators", "newRecurringExpense"],
  ["/inbox", "newInboxFile"],
  ["/expenses", "newExpense"],
  ["/bank", "newExpense"],
  ["/inventory-items?filter=price_list", "newPriceListItem"],
  ["/inventory-moves", "newInventoryMoves"],
  ["/inventory-batches", "newInventoryMoves"],
  ["/inventory", "newStockItem"],
  ["/contacts", "newSubject"],
  ["/deal", "newDeal"],
];

export const primaryCreate = (url: string): ShellKey => {
  const [path = "", query = ""] = url.split("?");
  const match = PRIMARY_CREATE.find(([prefix]) => {
    const [base = "", wanted] = prefix.split("?");
    return (
      path.startsWith(base) &&
      (!wanted ||
        [...new URLSearchParams(wanted)].every(
          ([key, value]) => new URLSearchParams(query).get(key) === value,
        ))
    );
  });
  return match?.[1] ?? "newInvoice";
};
