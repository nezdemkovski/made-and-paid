import { use, type ComponentProps } from "react";
import type { Locale } from "react-day-picker";

import { Calendar } from "@/components/ui/calendar";
import { chainOf, currentLanguage, type Language } from "@/i18n";

const localeFiles = new Map(
  Object.entries(
    import.meta.glob<Record<string, Locale>>("/node_modules/react-day-picker/dist/esm/locale/*.js"),
  ).map(([path, load]) => [path.slice(path.lastIndexOf("/") + 1, -".js".length), load]),
);

const loaded = new Map<Language, Promise<Locale | undefined>>();

const calendarLocale = (language: Language) => {
  let locale = loaded.get(language);
  if (!locale) {
    const load = chainOf(language)
      .map((tag) => localeFiles.get(tag))
      .find(Boolean);
    locale = load
      ? load().then(
          (module) => Object.values(module)[0],
          () => {
            loaded.delete(language);
            return undefined;
          },
        )
      : Promise.resolve(undefined);
    loaded.set(language, locale);
  }
  return locale;
};

void calendarLocale(currentLanguage());

export default function LocalizedCalendar(props: ComponentProps<typeof Calendar>) {
  return <Calendar {...props} locale={use(calendarLocale(currentLanguage()))} />;
}
