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
  currentLanguage,
  type Language,
  languages,
  setLanguage,
  SUPPORTED_LANGUAGES,
} from "@/i18n";
import { flag } from "@/lib/flag";

export function LanguageSwitch({ className }: { className?: string }) {
  const { t } = useTranslation();
  const language = currentLanguage();
  return (
    <DropdownMenu>
      <DropdownMenuTrigger
        render={
          <Button
            variant="link-muted"
            size="inline"
            aria-label={t("language.title")}
            className={className}
          />
        }
      >
        <span aria-hidden>{flag(languages[language].country)}</span>
        <span>{languages[language].endonym}</span>
      </DropdownMenuTrigger>
      <DropdownMenuContent side="bottom" align="end">
        <DropdownMenuGroup>
          <DropdownMenuLabel>{t("language.title")}</DropdownMenuLabel>
          <DropdownMenuRadioGroup
            value={language}
            onValueChange={(value: Language) => void setLanguage(value)}
          >
            {SUPPORTED_LANGUAGES.map((choice) => (
              <DropdownMenuRadioItem key={choice} value={choice} lang={choice} closeOnClick>
                <span aria-hidden>{flag(languages[choice].country)}</span>
                {languages[choice].endonym}
              </DropdownMenuRadioItem>
            ))}
          </DropdownMenuRadioGroup>
        </DropdownMenuGroup>
      </DropdownMenuContent>
    </DropdownMenu>
  );
}
