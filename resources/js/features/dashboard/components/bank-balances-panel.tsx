import { WidgetFrame } from "./widget-frame";
import { cn } from "cn";
import { BankAccountKind } from "@/types/bank";
import { WidgetSize } from "@/types/dashboard";
import { LandmarkIcon, WalletIcon } from "@/components/icons";
import { Section } from "@/types/shared";
import { useAccess, useShellProps } from "@/features/navigation/lib/shell-props";
import { Link } from "@inertiajs/react";
import { Trans, useTranslation } from "react-i18next";

import { dateTime, money } from "@/lib/format";
import type { BankBalance } from "@/types/dashboard";

type BankBalanceProps = {
  size: WidgetSize;
  data: BankBalance[];
};

export function BankAccountBalancesWidget(props: BankBalanceProps) {
  const { account } = useShellProps();
  return <BankBalancesPanel {...props} timeZone={account?.time_zone} />;
}

export function BankBalancesPanel({
  data: accounts,
  size,
  timeZone,
}: BankBalanceProps & { timeZone?: string }) {
  const { t } = useTranslation("dashboard");
  const access = useAccess();
  const small = size === WidgetSize.Small;
  return (
    <WidgetFrame title={t("panels.bank_account_balances")} icon={LandmarkIcon} size={size}>
      {accounts.length === 0 ? (
        <div className="flex flex-1 flex-col items-center justify-center gap-3 text-center">
          <svg
            aria-hidden
            viewBox="0 0 172 110"
            className="w-24 text-ink in-data-[size=medium]:w-44 in-data-[size=large]:w-52"
            stroke="currentColor"
            strokeWidth="3"
            strokeLinejoin="round"
            strokeLinecap="round"
            fill="none"
          >
            <g transform="rotate(-12 76 56)">
              <rect x="22" y="21" width="111" height="66" rx="10" className="fill-lilac" />
              <path d="M22 35h111v12H22z" fill="currentColor" />
            </g>
            <g transform="rotate(7 93 66)">
              <rect x="43" y="31" width="111" height="66" rx="10" fill="currentColor" />
              <rect x="43" y="27" width="111" height="66" rx="10" className="fill-mint" />
              <rect x="55" y="43" width="23" height="17" rx="4" className="fill-gold" />
              <path d="M55 51h23M66 43v17M56 77h12m8 0h12m8 0h12m8 0h12" />
            </g>
            <path
              d="m141 6 2 7 7 3-7 2-2 7-3-7-7-2 7-3ZM12 59l3 6 6 3-6 2-3 7-2-7-7-2 7-3Z"
              className="fill-gold"
            />
          </svg>
          <p className="max-w-xs text-balance text-body in-data-[size=large]:text-base">
            {access.sees(Section.Settings) ? (
              <Trans
                t={t}
                i18nKey="balances.off"
                components={{ to: <Link href="/settings/bank-accounts" /> }}
              />
            ) : (
              t("noBalances")
            )}
          </p>
        </div>
      ) : (
        <ul
          className={cn(
            "flex min-h-0 flex-1 flex-col gap-3 overflow-y-auto pb-1",
            accounts.length === 1
              ? "justify-center"
              : "@3xl/slot:grid @3xl/slot:grid-cols-2 @3xl/slot:content-start",
          )}
        >
          {accounts.map((a, i) => {
            const cash = a.kind === BankAccountKind.Cash;
            const Icon = cash ? WalletIcon : LandmarkIcon;
            const featured = accounts.length === 1;
            const compact = small || !featured;
            return (
              <li
                key={a.id}
                className={cn(
                  "relative isolate flex w-full min-w-0 shrink-0 flex-col self-center overflow-hidden rounded-xl border-2 border-ink text-ink shadow-lip",
                  cash ? "bg-gold" : i % 2 ? "bg-lilac" : "bg-mint",
                  compact ? "gap-2 px-4 py-3" : "mx-auto max-w-xl gap-7 p-panel @3xl/slot:gap-10",
                )}
              >
                {!compact && (
                  <svg
                    aria-hidden
                    viewBox="0 0 164 160"
                    fill="none"
                    stroke="currentColor"
                    strokeWidth="3"
                    strokeLinejoin="round"
                    className="absolute -right-7 -bottom-6 -z-10 w-48 -rotate-12 text-ink/15 @3xl/slot:w-64"
                  >
                    {cash ? (
                      <>
                        <circle cx="82" cy="80" r="73" />
                        <circle cx="82" cy="80" r="61" />
                        <path d="M82 34 94 64 126 67 101 89 108 122 82 104 55 122 62 89 38 67 70 64Z" />
                      </>
                    ) : (
                      <>
                        <path d="M7 48 82 6 157 48v8H7ZM14 56h136v9H14ZM10 134h144v10H10ZM4 144h156v10H4Z" />
                        <circle cx="82" cy="35" r="10" />
                        {[20, 55, 90, 125].map((x) => (
                          <g key={x} transform={`translate(${x} 65)`}>
                            <path d="M0 0h19v6H0ZM3 6h13v57H3ZM0 63h19v6H0ZM9 11v47" />
                          </g>
                        ))}
                      </>
                    )}
                  </svg>
                )}
                <div className="flex items-center gap-2 font-semibold">
                  <Icon className={compact ? "size-5 shrink-0" : "size-7 shrink-0"} />
                  <span className="truncate" title={a.name}>
                    {a.name}
                  </span>
                  <span className="ml-auto rounded-full border border-ink bg-paper px-2 py-0.5 text-caption font-bold">
                    {a.currency}
                  </span>
                </div>
                {!compact && !cash && (
                  <svg
                    aria-hidden
                    viewBox="0 0 84 36"
                    className="w-20"
                    stroke="currentColor"
                    strokeWidth="2"
                    fill="none"
                    strokeLinecap="round"
                  >
                    <rect x="1" y="1" width="44" height="34" rx="7" className="fill-gold" />
                    <path d="M1 12h12l6-6V1m-18 23h12l6 6v5m26-23H32l-6-6V1m19 23H32l-6 6v5M13 12v12m19-12v12M57 13q3 5 0 10m6-14q6 9 0 18m6-22q9 13 0 26" />
                  </svg>
                )}
                <div className="grid gap-1">
                  <strong
                    className={cn(
                      "font-heading leading-tight font-bold tracking-tight tabular-nums wrap-anywhere",
                      compact ? "text-2xl" : "text-3xl @3xl/slot:text-hero",
                    )}
                  >
                    {money(a.balance, a.currency)}
                  </strong>
                  {a.updated_at && (
                    <div className={cn("text-ink/80", compact ? "text-caption" : "text-body")}>
                      {t("balances.updated", dateTime(a.updated_at, timeZone))}
                    </div>
                  )}
                </div>
              </li>
            );
          })}
        </ul>
      )}
    </WidgetFrame>
  );
}

BankAccountBalancesWidget.field = "bankBalances" as const;
BankAccountBalancesWidget.icon = LandmarkIcon;
BankAccountBalancesWidget.artwork = () => (
  <>
    <rect x="45" y="24" width="78" height="50" rx="6" className="fill-mint" />
    <rect x="54" y="36" width="16" height="12" rx="3" className="fill-gold" />
    <path d="M55 62h9m8 0h9m8 0h9m8 0h9" strokeWidth="3" />
  </>
);
