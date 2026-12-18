import { createContext, useContext } from "react";
import { useShellProps } from "@/features/navigation/lib/shell-props";

export const SettingsOrigin = createContext<string | undefined>(undefined);

export function useSettingsExit() {
  const { account } = useShellProps();
  const origin = useContext(SettingsOrigin);
  return origin ?? (account ? "/dashboard" : "/settings/accounts");
}
