import { createContext, useContext } from "react";

export const HeaderActionsContext = createContext<HTMLElement | null>(null);

export function useHeaderActions() {
  return useContext(HeaderActionsContext);
}
