import { useId } from "react";
import { useTranslation } from "react-i18next";
import { LanguagesIcon, SunMoonIcon } from "@/components/icons";
import { cn } from "cn";
import { Segmented } from "@/components/common/segmented";
import { PageHeader } from "@/components/layout/page";
import { Label } from "@/components/ui/label";
import { RadioGroup, RadioGroupItem } from "@/components/ui/radio-group";
import { useForm } from "@inertiajs/react";
import { usePreferences } from "@/features/navigation/lib/shell-props";
import { SettingsForm, SettingsSection } from "@/features/settings/components/settings-form";
import { NativeSelect, NativeSelectOption } from "@/components/ui/native-select";
import { currentLanguage, type Language, languages, SUPPORTED_LANGUAGES } from "@/i18n";

import { DocumentLanguage } from "@/types/documents";
import { AppTheme } from "@/types/shared";

const previewScreen = (dark: boolean) => (
  <g fill={dark ? "var(--ink)" : "var(--paper)"} color={dark ? "var(--paper)" : "var(--ink)"}>
    <rect width="240" height="144" rx="8" />
    <path fill="currentColor" opacity=".09" d="M0 0h52v144H0Z" />
    <circle
      cx="16"
      cy="17"
      r="8"
      fill="var(--color-peach)"
      stroke="currentColor"
      strokeWidth="1.5"
    />
    <path stroke="currentColor" strokeLinecap="round" strokeWidth="4" d="M31 17h10M69 18h61" />
    <rect x="7" y="34" width="38" height="11" rx="4" fill="var(--color-gold)" />
    <path
      stroke="currentColor"
      strokeLinecap="round"
      strokeWidth="4"
      opacity=".45"
      d="M11 55h27M11 70h23M11 85h29M11 100h20M11 115h17"
    />
    <rect
      x="66"
      y="34"
      width="158"
      height="48"
      rx="7"
      fill="var(--color-gold)"
      stroke="var(--ink)"
      strokeWidth="1.5"
    />
    <path stroke="var(--ink)" strokeWidth="4" strokeLinecap="round" d="M80 49h22M80 66h42" />
    <path
      d="M149 66l12-10 12 4 14-14 8 7 15-10m-9-1h10v9"
      fill="none"
      stroke="var(--ink)"
      strokeWidth="3"
      strokeLinejoin="round"
      strokeLinecap="round"
    />
    {[100, 116, 132].map((y, i) => (
      <g key={y}>
        <circle
          cx="73"
          cy={y}
          r="5"
          fill={["var(--color-mint)", "var(--color-peach)", "var(--color-gold)"][i]}
        />
        <path
          d={`M86 ${y}h${[45, 63, 33][i]}M195 ${y}h23`}
          stroke="currentColor"
          opacity=".5"
          strokeLinecap="round"
          strokeWidth="4"
        />
      </g>
    ))}
  </g>
);
function ThemePreview({ theme }: { theme: AppTheme }) {
  const clip = useId();
  return (
    <svg
      viewBox="0 0 240 144"
      className="block w-full overflow-hidden rounded-lg border border-ink"
      aria-hidden="true"
    >
      {previewScreen(theme === AppTheme.Dark)}
      {theme === AppTheme.Auto && (
        <>
          <defs>
            <clipPath id={clip}>
              <path d="M148 0H240V144H94Z" />
            </clipPath>
          </defs>
          <g clipPath={`url(#${clip})`}>{previewScreen(true)}</g>
        </>
      )}
    </svg>
  );
}

export default function Show({ appThemes }: { appThemes: AppTheme[] }) {
  const { t } = useTranslation("settings");
  const { t: shell } = useTranslation("shell");
  const { app_theme, language, interface_language } = usePreferences();
  const form = useForm({
    app_theme,
    language,
    interface_language: interface_language ?? currentLanguage(),
  });
  const mode = form.data.app_theme;
  const save = (done: () => void) => {
    form.put("/settings/interface", {
      preserveScroll: true,
      onSuccess: () => done(),
    });
  };
  return (
    <>
      <PageHeader title={t("menu.preferences.title")} />
      <SettingsForm form={form} onSave={save}>
        <SettingsSection icon={SunMoonIcon} title={shell("appAppearance.title")}>
          <RadioGroup
            aria-label={shell("appAppearance.title")}
            value={mode}
            onValueChange={(value) => form.setData("app_theme", value as AppTheme)}
            className="grid grid-cols-3 gap-2 sm:gap-4"
          >
            {appThemes.map((theme) => (
              <Label key={theme} className="flex min-w-0 flex-col items-stretch">
                <span
                  className={cn(
                    "flex w-full cursor-pointer flex-col gap-3 rounded-xl border p-1.5 transition-colors sm:p-3",
                    mode === theme
                      ? "border-foreground bg-highlight shadow-lip"
                      : "border-transparent hover:bg-wash",
                  )}
                >
                  <ThemePreview theme={theme} />
                  <span className="flex flex-col items-center justify-center gap-1 pb-1 text-xs sm:flex-row sm:gap-2 sm:text-base">
                    <RadioGroupItem value={theme} />
                    {shell(`appAppearance.${theme}`)}
                  </span>
                </span>
              </Label>
            ))}
          </RadioGroup>
        </SettingsSection>
        <SettingsSection icon={LanguagesIcon} title={t("appLanguage")}>
          <NativeSelect
            aria-label={t("appLanguage")}
            className="w-64"
            value={form.data.interface_language}
            onChange={(e) => form.setData("interface_language", e.target.value as Language)}
          >
            {SUPPORTED_LANGUAGES.map((choice) => (
              <NativeSelectOption key={choice} value={choice} lang={choice}>
                {languages[choice].endonym}
              </NativeSelectOption>
            ))}
          </NativeSelect>
        </SettingsSection>
        <SettingsSection icon={LanguagesIcon} title={t("communicationLanguage")}>
          <Segmented
            aria-label={t("communicationLanguage")}
            value={form.data.language}
            onChange={(v: typeof language) => form.setData("language", v)}
            options={[
              { value: DocumentLanguage.Cz, label: <span lang="cs">Čeština</span> },
              { value: DocumentLanguage.En, label: <span lang="en">English</span> },
              { value: DocumentLanguage.De, label: <span lang="de">Deutsch</span> },
            ]}
          />
        </SettingsSection>
      </SettingsForm>
    </>
  );
}
