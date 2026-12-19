import type { ComponentProps } from "react";
import { cs, de, deAT, enUS } from "react-day-picker/locale";

import { Calendar } from "@/components/ui/calendar";
import { currentLanguage, Language } from "@/i18n";

const calendarLocales = {
  [Language.Czech]: cs,
  [Language.English]: enUS,
  [Language.German]: de,
  [Language.AustrianGerman]: deAT,
};

export default function LocalizedCalendar(props: ComponentProps<typeof Calendar>) {
  return <Calendar {...props} locale={calendarLocales[currentLanguage()]} />;
}
