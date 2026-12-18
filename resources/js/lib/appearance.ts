import { useSyncExternalStore } from "react";

import { AppTheme } from "@/types/shared";

export type Appearance = AppTheme;

const KEY = "appearance";
const listeners = new Set<() => void>();
const media =
  typeof window === "undefined" ? null : window.matchMedia("(prefers-color-scheme: dark)");

const stored = (): Appearance => {
  if (typeof window === "undefined") return AppTheme.Auto;
  try {
    const v = localStorage.getItem(KEY);
    return v === AppTheme.Light || v === AppTheme.Dark ? v : AppTheme.Auto;
  } catch {
    return AppTheme.Auto;
  }
};

let current = stored();
const read = () => current;

const apply = () => {
  const dark = current === AppTheme.Dark || (current === AppTheme.Auto && !!media?.matches);
  document.documentElement.classList.toggle("dark", dark);
};

media?.addEventListener("change", apply);

export const setAppearance = (mode: Appearance) => {
  try {
    localStorage.setItem(KEY, mode);
  } catch {}
  current = mode;
  apply();
  listeners.forEach((l) => l());
};

export const useAppearance = () =>
  useSyncExternalStore(
    (cb) => {
      listeners.add(cb);
      return () => listeners.delete(cb);
    },
    read,
    () => AppTheme.Auto,
  );
