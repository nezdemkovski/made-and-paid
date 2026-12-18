import { defineAppHotkeys, type LetterKey } from "@tanstack/react-hotkeys";

export const ShortcutGroup = {
  Jump: "jump",
  Create: "create",
  Documents: "documents",
  More: "more",
} as const;
export type ShortcutGroup = (typeof ShortcutGroup)[keyof typeof ShortcutGroup];

const sequence = (group: ShortcutGroup, ...hotkey: [LetterKey, LetterKey]) => ({
  hotkey,
  meta: { group },
});

export const Hotkeys = defineAppHotkeys({
  Launcher: { hotkey: "Mod+K" },
  Help: { hotkey: "?" },
  Create: { hotkey: "N" },
  Search: { hotkey: "/" },

  GoToDashboard: sequence(ShortcutGroup.Jump, "J", "P"),
  GoToInvoices: sequence(ShortcutGroup.Jump, "J", "F"),
  GoToExpenses: sequence(ShortcutGroup.Jump, "J", "N"),
  GoToContacts: sequence(ShortcutGroup.Jump, "J", "K"),
  GoToReports: sequence(ShortcutGroup.Jump, "J", "S"),
  GoToNotifications: sequence(ShortcutGroup.Jump, "J", "U"),
  SearchInvoices: sequence(ShortcutGroup.Jump, "J", "H"),

  CreateInvoice: sequence(ShortcutGroup.Create, "X", "F"),
  CreateEstimate: sequence(ShortcutGroup.Create, "X", "B"),
  CreateExpense: sequence(ShortcutGroup.Create, "X", "N"),
  CreateContact: sequence(ShortcutGroup.Create, "X", "K"),
  CreateTemplate: sequence(ShortcutGroup.Create, "X", "T"),
  CreateRecurringInvoice: sequence(ShortcutGroup.Create, "X", "P"),

  GoToEstimates: sequence(ShortcutGroup.Documents, "F", "N"),
  GoToRecurringInvoices: sequence(ShortcutGroup.Documents, "F", "P"),
  GoToTemplates: sequence(ShortcutGroup.Documents, "F", "S"),
  ExportInvoices: sequence(ShortcutGroup.Documents, "F", "E"),

  GoToExports: sequence(ShortcutGroup.More, "P", "E"),
  GoToEvents: sequence(ShortcutGroup.More, "P", "U"),
  GoToAllContacts: sequence(ShortcutGroup.More, "K", "V"),
  GoToVatStatements: sequence(ShortcutGroup.More, "P", "D"),

  MenuInvoice: { hotkey: "F" },
  MenuEstimate: { hotkey: "B" },
  MenuExpense: { hotkey: "E" },
  MenuInboxFile: { hotkey: "U" },
  MenuContact: { hotkey: "K" },
  MenuTemplate: { hotkey: "T" },
  MenuRecurringInvoice: { hotkey: "P" },
});
