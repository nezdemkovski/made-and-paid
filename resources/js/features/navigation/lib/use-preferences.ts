import { useEffect } from "react";
import { router, usePage } from "@inertiajs/react";

import type { Preferences } from "@/features/navigation/lib/shell-props";
import { applyLanguage, currentLanguage } from "@/i18n";
import { setAppearance } from "@/lib/appearance";

export function useAppPreferences() {
  const { preferences } = usePage().props;
  const theme = preferences?.app_theme;
  const language = preferences?.interface_language;
  useEffect(() => {
    if (language) void applyLanguage(language);
  }, [language]);
  useEffect(() => {
    if (theme) setAppearance(theme);
  }, [theme]);
}

export function useSavePreferences() {
  return (change: Pick<Preferences, "app_theme"> | Pick<Preferences, "interface_language">) => {
    const previous = currentLanguage();
    const language = "interface_language" in change ? change.interface_language : null;
    if (language) void applyLanguage(language);
    let saved = false;
    router.put("/settings/interface", change, {
      preserveScroll: true,
      preserveState: true,
      onSuccess: () => {
        saved = true;
      },
      onFinish: () => {
        if (language && !saved) void applyLanguage(previous);
      },
    });
  };
}
