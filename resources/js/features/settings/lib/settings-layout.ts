import { createContext } from "react";

export const SETTINGS_HOME = "/settings";
export const SettingsYear = createContext<number | undefined>(undefined);

export function isSettingsPage({ component, url }: { component: string; url: string }) {
  return component !== "Error" && /^\/settings(?:[/?#]|$)/.test(url);
}
