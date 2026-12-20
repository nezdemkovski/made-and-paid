import { useTranslation } from "react-i18next";
import { cn } from "cn";
import { CalendarDaysIcon } from "@/components/icons";
import { isNegative, isZero } from "@/features/dashboard/lib/panels";
import { intlLocale } from "@/i18n";
import { date, money } from "@/lib/format";
import { WidgetSize, type CashflowForecast, type Flow } from "@/types/dashboard";
import { WidgetFrame } from "./widget-frame";

const columns = ["income", "expenses", "net"] as const;

export function ExpectedCashflowWidget({
  data,
  currency,
  size,
}: {
  data: CashflowForecast;
  currency: string;
  size: WidgetSize;
}) {
  const { t } = useTranslation("dashboard");
  const small = size === WidgetSize.Small;
  const overdue = !isZero(data.overdue.income) || !isZero(data.overdue.expenses);
  const values = (flow: Flow) =>
    columns.map((key) => (
      <td
        key={key}
        className={cn(
          "min-w-0 text-right tabular-nums wrap-anywhere",
          isZero(flow[key]) && "text-muted-foreground",
          key === "net" && "font-bold",
          key === "net" && isNegative(flow.net) && "text-destructive",
        )}
      >
        {money(flow[key], currency)}
      </td>
    ));
  const dates = new Intl.DateTimeFormat(intlLocale(), {
    day: "numeric",
    month: "short",
    timeZone: "UTC",
  });
  const row =
    "grid grid-cols-3 items-center gap-x-2 gap-y-0.5 px-2 py-1 @lg/slot:grid-cols-[1.3fr_repeat(3,1fr)] @lg/slot:py-2 @3xl/slot:px-3";
  const label = "col-span-full text-left font-medium @lg/slot:col-span-1";
  return (
    <WidgetFrame size={size} title={t("panels.expected_cashflow")} icon={CalendarDaysIcon}>
      {small ? (
        <dl className="flex flex-1 flex-col justify-evenly gap-1">
          {columns.map((key) => (
            <div
              key={key}
              className={cn(
                "flex items-center justify-between gap-2 px-2 text-body",
                key === "net" && "rounded-lg bg-surface py-2 font-bold",
              )}
            >
              <dt>{t(`cashflow.${key}`)}</dt>
              <dd
                className={cn(
                  "text-right font-bold tabular-nums wrap-anywhere",
                  key === "net" && "text-lg",
                  key === "net" && isNegative(data.totals.net) && "text-destructive",
                )}
              >
                {money(data.totals[key], currency)}
              </dd>
            </div>
          ))}
        </dl>
      ) : (
        <>
          <p className="-mt-1 text-body leading-snug text-muted-foreground">
            {t("cashflow.hint")}{" "}
            {data.recurring_count > 0 && t("cashflow.recurring", { count: data.recurring_count })}{" "}
            {data.recurring_expense_count > 0 &&
              t("cashflow.recurringExpenses", { count: data.recurring_expense_count })}{" "}
            {data.recurring_foreign && t("cashflow.foreignRate")}
          </p>
          <table className="-mx-2 flex flex-1 flex-col text-sm @lg/slot:text-body @3xl/slot:-mx-3 @3xl/slot:text-base">
            <thead>
              <tr className={cn(row, "pb-1 text-right text-muted-foreground")}>
                <th className="hidden @lg/slot:block" />
                {columns.map((key) => (
                  <th key={key} scope="col" className="font-medium">
                    {t(`cashflow.${key}`)}
                  </th>
                ))}
              </tr>
            </thead>
            <tbody className="flex flex-1 flex-col justify-evenly">
              {overdue && (
                <tr className={cn(row, "rounded-lg bg-destructive-soft/60")}>
                  <th scope="row" className={cn(label, "font-semibold text-destructive")}>
                    {t("cashflow.overdue")}
                  </th>
                  {values(data.overdue)}
                </tr>
              )}
              {data.weeks.map((w) => (
                <tr key={w.from} className={cn(row, "rounded-lg hover:bg-surface")}>
                  <th scope="row" className={label} title={`${date(w.from)} – ${date(w.to)}`}>
                    {w.from &&
                      w.to &&
                      `${dates.format(new Date(w.from))} – ${dates.format(new Date(w.to))}`}
                  </th>
                  {values(w)}
                </tr>
              ))}
            </tbody>
            <tfoot className="rounded-xl bg-surface py-1 font-bold">
              <tr className={row}>
                <th scope="row" className={cn(label, "font-bold")}>
                  {t("cashflow.total")}
                </th>
                {values(data.totals)}
              </tr>
            </tfoot>
          </table>
        </>
      )}
    </WidgetFrame>
  );
}

ExpectedCashflowWidget.field = "cashflow" as const;
ExpectedCashflowWidget.icon = CalendarDaysIcon;
