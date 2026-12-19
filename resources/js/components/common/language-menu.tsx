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
import {
  applyLanguage,
  LANDING_LANGUAGES,
  type LandingLanguage,
  languages,
  regionalVariant,
  rememberLanguage,
} from "@/i18n";
import { flag } from "@/lib/flag";

function useLandingLanguages() {
  return usePage<{
    seo: { language: LandingLanguage; alternates: Record<LandingLanguage, string> };
  }>().props.seo;
}

export function LanguageLinks() {
  const { t } = useTranslation();
  const seo = useLandingLanguages();
  return (
    <nav aria-label={t("language.title")} className="flex items-center gap-4">
      {LANDING_LANGUAGES.map((choice) =>
        choice === seo.language ? (
          <span key={choice} lang={choice} aria-current="page">
            {languages[choice].name}
          </span>
        ) : (
          <Link
            key={choice}
            className="home-link font-bold"
            href={seo.alternates[choice]}
            hrefLang={choice}
            lang={choice}
            onSuccess={() => rememberLanguage(regionalVariant(choice))}
          >
            {languages[choice].name}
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
    void applyLanguage(regionalVariant(language));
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
        <span aria-hidden>{flag(languages[language].country)}</span>
        <span className="uppercase">{language.split("-")[0]}</span>
      </DropdownMenuTrigger>
      <DropdownMenuContent side="bottom" align="end">
        <DropdownMenuGroup>
          <DropdownMenuLabel>{t("language.title")}</DropdownMenuLabel>
          <DropdownMenuRadioGroup value={language}>
            {LANDING_LANGUAGES.map((choice) => (
              <DropdownMenuRadioItem
                key={choice}
                value={choice}
                lang={choice}
                closeOnClick
                render={
                  <Link
                    href={seo.alternates[choice]}
                    hrefLang={choice}
                    onSuccess={() => rememberLanguage(regionalVariant(choice))}
                  />
                }
              >
                {languages[choice].name}
              </DropdownMenuRadioItem>
            ))}
          </DropdownMenuRadioGroup>
        </DropdownMenuGroup>
      </DropdownMenuContent>
    </DropdownMenu>
  );
}
