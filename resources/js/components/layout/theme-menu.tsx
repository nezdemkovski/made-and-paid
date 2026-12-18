import { MoonIcon, SunIcon, SunMoonIcon } from "@/components/icons";
import { useTranslation } from "react-i18next";

import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuLabel,
  DropdownMenuRadioGroup,
  DropdownMenuRadioItem,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import { Button } from "@/components/ui/button";
import { useSavePreferences } from "@/features/navigation/lib/use-preferences";
import { useAppearance } from "@/lib/appearance";
import { AppTheme } from "@/types/shared";

const THEMES: AppTheme[] = [AppTheme.Light, AppTheme.Dark, AppTheme.Auto];
const THEME_ICON = { light: SunIcon, dark: MoonIcon, auto: SunMoonIcon } as const;

type Props = { side?: "top" | "bottom"; onSelect?: (theme: AppTheme) => void };

export function ThemeMenu({ side = "top", onSelect }: Props) {
  const { t } = useTranslation("shell");
  const theme = useAppearance();
  const save = useSavePreferences();
  const select = onSelect ?? ((choice: AppTheme) => save({ app_theme: choice }));
  const ThemeIcon = THEME_ICON[theme];
  return (
    <DropdownMenu>
      <DropdownMenuTrigger
        render={
          <Button
            type="button"
            variant="ghost-muted"
            size="icon"
            aria-label={t("appAppearance.title")}
            title={t("appAppearance.title")}
          />
        }
      >
        <ThemeIcon />
      </DropdownMenuTrigger>
      <DropdownMenuContent side={side} align="start">
        <DropdownMenuGroup>
          <DropdownMenuLabel>{t("appAppearance.title")}</DropdownMenuLabel>
          <DropdownMenuRadioGroup value={theme} onValueChange={(v) => select(v as AppTheme)}>
            {THEMES.map((m) => (
              <DropdownMenuRadioItem key={m} value={m} closeOnClick>
                {t(`appAppearance.${m}`)}
              </DropdownMenuRadioItem>
            ))}
          </DropdownMenuRadioGroup>
        </DropdownMenuGroup>
      </DropdownMenuContent>
    </DropdownMenu>
  );
}
