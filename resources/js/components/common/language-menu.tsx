import { Link, usePage } from "@inertiajs/react";
import { useEffect } from "react";
import { useTranslation } from "react-i18next";

import { Button } from "@/components/ui/button";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuLabel,
  DropdownMenuRadioGroup,
  DropdownMenuRadioItem,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import { applyLanguage, Language, rememberLanguage, SUPPORTED_LANGUAGES } from "@/i18n";
import { flag } from "@/lib/flag";
import { CountryCode } from "@/types/countries";

const endonyms = {
  [Language.Czech]: "Čeština",
  [Language.English]: "English",
} as const;

const flags = {
  [Language.Czech]: CountryCode.Czechia,
  [Language.English]: CountryCode.UnitedKingdom,
} as const;

function useLandingLanguages() {
  return usePage<{ seo: Record<Language, string> & { language: Language } }>().props.seo;
}

export function LanguageLinks() {
  const { t } = useTranslation();
  const seo = useLandingLanguages();
  return (
    <nav aria-label={t("language.title")} className="flex items-center gap-4">
      {SUPPORTED_LANGUAGES.map((choice) =>
        choice === seo.language ? (
          <span key={choice} lang={choice} aria-current="page">
            {endonyms[choice]}
          </span>
        ) : (
          <Link
            key={choice}
            className="home-link font-bold"
            href={seo[choice]}
            hrefLang={choice}
            lang={choice}
            onSuccess={() => rememberLanguage(choice)}
          >
            {endonyms[choice]}
          </Link>
        ),
      )}
    </nav>
  );
}

export function LanguageMenu() {
  const { t } = useTranslation();
  const seo = useLandingLanguages();
  const language = seo.language;
  useEffect(() => {
    void applyLanguage(language);
  }, [language]);
  return (
    <DropdownMenu>
      <DropdownMenuTrigger
        render={
          <Button
            type="button"
            variant="ghost-muted"
            size="sm"
            aria-label={t("language.title")}
            title={t("language.title")}
          />
        }
      >
        <span aria-hidden>{flag(flags[language])}</span>
        <span className="uppercase">{language}</span>
      </DropdownMenuTrigger>
      <DropdownMenuContent side="bottom" align="end">
        <DropdownMenuGroup>
          <DropdownMenuLabel>{t("language.title")}</DropdownMenuLabel>
          <DropdownMenuRadioGroup value={language}>
            {SUPPORTED_LANGUAGES.map((choice) => (
              <DropdownMenuRadioItem
                key={choice}
                value={choice}
                lang={choice}
                closeOnClick
                render={
                  <Link
                    href={seo[choice]}
                    hrefLang={choice}
                    onSuccess={() => rememberLanguage(choice)}
                  />
                }
              >
                {endonyms[choice]}
              </DropdownMenuRadioItem>
            ))}
          </DropdownMenuRadioGroup>
        </DropdownMenuGroup>
      </DropdownMenuContent>
    </DropdownMenu>
  );
}
