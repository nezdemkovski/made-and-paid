import type { ComponentProps } from "react";
import { cs, enUS } from "react-day-picker/locale";

import { Calendar } from "@/components/ui/calendar";
import { currentLanguage, Language } from "@/i18n";

export default function LocalizedCalendar(props: ComponentProps<typeof Calendar>) {
  return <Calendar {...props} locale={currentLanguage() === Language.Czech ? cs : enUS} />;
}
