import { useSyncExternalStore } from "react";
import { useTranslation } from "react-i18next";

import { t } from "@/i18n";

const problems = new Map<string, string>();
const listeners = new Set<() => void>();
let version = 0;

export const rememberProblem = (code: string, message: string) => {
  if (problems.get(message) === code) return;
  problems.set(message, code);
  version += 1;
  for (const listener of listeners) listener();
};

const subscribe = (listener: () => void) => {
  listeners.add(listener);
  return () => listeners.delete(listener);
};

export const useValidationMessage = (message: string | undefined) => {
  useTranslation();
  useSyncExternalStore(
    subscribe,
    () => version,
    () => version,
  );
  if (message === undefined) return undefined;
  const code = problems.get(message);
  return code ? t(`errors.${code}`, { defaultValue: message }) : message;
};
