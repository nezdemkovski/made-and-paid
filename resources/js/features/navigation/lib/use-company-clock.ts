import { useShellProps } from "@/features/navigation/lib/shell-props";
import { dateTime, relativeDateTime, zonedDay } from "@/lib/format";

export function useCompanyClock() {
  const { account, today } = useShellProps();
  return {
    day: (iso: string) => zonedDay(iso, account?.time_zone),
    dateTime: (iso: string) => dateTime(iso, account?.time_zone),
    relativeDateTime: (iso: string) => relativeDateTime(iso, today, account?.time_zone),
  };
}
