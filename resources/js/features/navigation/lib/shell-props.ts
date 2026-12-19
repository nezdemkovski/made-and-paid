import { createContext, useContext, useMemo } from "react";
import { useWorkspacePage } from "@/lib/workspace";
import { invoiceFormatLabel } from "@/lib/labels";

import type {
  Access,
  CountryCapabilities,
  CountryFeature,
  CurrentAccount,
  MenuItem,
  Preferences,
  Section,
  SharedProps,
} from "@/types/shared";

export type { MenuItem, Preferences } from "@/types/shared";

export const useShellProps = (): SharedProps => useWorkspacePage().props;

type Capability =
  | CountryFeature
  | Pick<CountryCapabilities, "fiscalization">
  | { invoiceFormat: string };

export type Gated = {
  section?: Section;
  menuItem?: MenuItem;
  capability?: Capability;
};

function permissions(account: CurrentAccount | null, access: Access | null) {
  const supports = (feature: Capability) => {
    if (!account) return false;
    if (typeof feature === "string") return account.capabilities[feature];
    if ("fiscalization" in feature)
      return account.capabilities.fiscalization === feature.fiscalization;
    return account.capabilities.invoiceFormats.includes(feature.invoiceFormat);
  };
  const sees = (section: Section) => account?.sections.includes(section) ?? false;
  const writes = (section: Section) => access?.writable_sections.includes(section) ?? false;
  const seesMenuItem = (item: MenuItem) => access?.menu_items.includes(item) ?? false;
  const readable = account?.capabilities.readableFormat;
  const expense = account?.capabilities.expenseFormat;
  return {
    owner: access?.owner ?? false,
    structuredFormat: readable ? invoiceFormatLabel(readable) : null,
    expenseFormat: expense ? invoiceFormatLabel(expense) : null,
    invoiceFormats: account?.capabilities.invoiceFormats ?? [],
    supports,
    sees,
    writes,
    seesMenuItem,
    manageMembers: access?.manage_members ?? false,
    opens: ({ section, menuItem, capability }: Gated) =>
      (!capability || supports(capability)) &&
      (!menuItem || seesMenuItem(menuItem)) &&
      (!section || sees(section)),
    creates: ({ section, capability }: Gated) =>
      (!capability || supports(capability)) && (!section || writes(section)),
  };
}

export const AccessContext = createContext(permissions(null, null));
export const CurrencyContext = createContext<string | undefined>(undefined);

export function usePermissions({ account, access }: SharedProps) {
  return useMemo(() => permissions(account, access), [account, access]);
}

export const useAccess = () => useContext(AccessContext);

export const useToday = () => useShellProps().today;

export const useLocalCurrency = (fallback = "") => useContext(CurrencyContext) ?? fallback;

export function usePreferences(): Preferences {
  const { preferences } = useShellProps();
  if (!preferences) throw new Error("Preferences are shared with every signed-in page.");
  return preferences;
}
