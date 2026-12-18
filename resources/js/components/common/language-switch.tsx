import { CountryCode } from "@/types/countries";
import { useTranslation } from "react-i18next";

import { currentLanguage, Language, setLanguage } from "@/i18n";
import { flag } from "@/lib/flag";
import { Button } from "@/components/ui/button";

export function LanguageSwitch({ className }: { className?: string }) {
  const { t } = useTranslation();
  const next = currentLanguage() === Language.Czech ? Language.English : Language.Czech;
  return (
    <Button
      variant="link-muted"
      size="inline"
      lang={next}
      aria-label={t("language.switch")}
      onClick={() => setLanguage(next)}
      className={className}
    >
      <span aria-hidden>
        {flag(next === Language.English ? CountryCode.UnitedKingdom : CountryCode.Czechia)}
      </span>
      <span className="hidden sm:inline">{t("language.switch")}</span>
      <span className="uppercase sm:hidden">{next}</span>
    </Button>
  );
}
