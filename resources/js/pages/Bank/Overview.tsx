import { useState } from "react";
import { Link } from "@inertiajs/react";
import { CirclePlusIcon, LandmarkIcon, WalletIcon } from "@/components/icons";
import { useTranslation } from "react-i18next";

import { ButtonLink } from "@/components/common/button-link";
import { Cat } from "@/components/layout/cats";
import { inner, Panel } from "@/components/layout/page";
import { Button } from "@/components/ui/button";
import { NewCashRegisterDialog } from "@/features/bank/components/account-forms";
import { NewMovementDialog } from "@/features/bank/components/movement-form";
import { MovementTable } from "@/features/bank/components/movement-table";
import { Fiscalization, Section } from "@/types/shared";
import { useAccess, useLocalCurrency } from "@/features/navigation/lib/shell-props";
import { money } from "@/lib/format";
import { cn } from "cn";
import type { LedgerAccount, Movement } from "@/types/bank";
import { BankAccountKind } from "@/types/bank";
import { BalanceVisibility } from "@/types/bank";

interface Props {
  ledgerAccounts: LedgerAccount[];
  recent: Movement[];
  currencies: string[];
  eetConfigured: boolean;
}

function AccountSection({
  account: a,
  movements,
  onNewMovement,
}: {
  account: LedgerAccount;
  movements: Movement[];
  onNewMovement: () => void;
}) {
  const { t } = useTranslation("bank");
  const Icon = a.kind === BankAccountKind.Cash ? WalletIcon : LandmarkIcon;
  return (
    <section aria-labelledby={`account-${a.id}`} className={cn(inner, "py-6")}>
      <div className="mb-3 flex flex-wrap items-center justify-between gap-3">
        <div className="flex items-center gap-3">
          <span
            className={cn(
              "grid size-11 shrink-0 place-items-center rounded-full text-ink",
              a.kind === BankAccountKind.Cash ? "bg-secondary" : "bg-lilac",
            )}
          >
            <Icon className="size-5" />
          </span>
          <div>
            <h3 id={`account-${a.id}`} className="text-xl">
              <Link href={`/bank/accounts/${a.id}`} className="text-foreground">
                {a.name}
              </Link>
            </h3>
            {a.kind === BankAccountKind.Bank && (
              <div className="text-sm text-muted-foreground">{a.number ?? a.iban}</div>
            )}
          </div>
        </div>
        <div className="flex flex-wrap items-center gap-4">
          {a.balance_visibility !== BalanceVisibility.DoNotRecord && (
            <span
              className={cn(
                "font-semibold tabular-nums",
                a.balance.startsWith("-") && "text-destructive",
              )}
            >
              {t("balance")}: {money(a.balance, a.currency)}
            </span>
          )}
          <Link href={`/bank/accounts/${a.id}`} className="text-sm">
            {t("exportLink")}
          </Link>
          <Button
            variant="outline"
            size="sm"
            aria-label={`${t("newMovement")} – ${a.name}`}
            onClick={onNewMovement}
          >
            <CirclePlusIcon data-icon="inline-start" className="text-primary" />
            {t("newMovement")}
          </Button>
        </div>
      </div>
      <MovementTable movements={movements} showVs={a.kind === BankAccountKind.Bank} />
    </section>
  );
}

export default function Overview({ ledgerAccounts, recent, currencies, eetConfigured }: Props) {
  const { t } = useTranslation("bank");
  const localCurrency = useLocalCurrency();
  const access = useAccess();
  const { t: todos } = useTranslation("todos");
  const [adding, setAdding] = useState<LedgerAccount | null>(null);
  const [addingCash, setAddingCash] = useState(false);
  const banks = ledgerAccounts.filter((a) => a.kind === BankAccountKind.Bank);
  const cash = ledgerAccounts.filter((a) => a.kind === BankAccountKind.Cash);
  const byAccount = Object.groupBy(recent, (m) => m.bank_account_id);
  const section = (a: LedgerAccount) => (
    <AccountSection
      key={a.id}
      account={a}
      movements={byAccount[a.id] ?? []}
      onNewMovement={() => setAdding(a)}
    />
  );
  return (
    <>
      {adding && <NewMovementDialog account={adding} onClose={() => setAdding(null)} />}
      {addingCash && (
        <NewCashRegisterDialog
          currencies={currencies}
          currency={localCurrency}
          onClose={() => setAddingCash(false)}
        />
      )}
      <Panel>
        <h2 className="sr-only">{t("heading")}</h2>
        <nav
          className={cn(inner, "flex flex-wrap items-center gap-2 border-b py-4 text-sm")}
          aria-label={t("heading")}
        >
          <ButtonLink variant="outline" size="sm" href="/bank/unpaired">
            {todos("titles.unpaired_payments")}
          </ButtonLink>
          {access.supports({ fiscalization: Fiscalization.Eet }) && eetConfigured && (
            <ButtonLink variant="outline" size="sm" href="/bank/eet-sales">
              {t("eetSales")}
            </ButtonLink>
          )}
          <Link href="/bank/accounts" className="md:ml-auto">
            {t("settingsLink")}
          </Link>
        </nav>
        <h2 className="sr-only">{t("heading")}</h2>
        {banks.length ? (
          banks.map(section)
        ) : (
          <div className={cn(inner, "py-5")}>
            <div className="ticket relative flex flex-wrap items-center justify-center gap-4 px-6 py-5 text-center sm:justify-start sm:text-left">
              <img src={Cat.Counting} alt="" className="h-20 w-28 object-contain" />
              <p className="min-w-0 flex-1 basis-52 font-heading text-lg font-semibold tracking-tight">
                {t("noBankAccounts")}
              </p>
              {access.writes(Section.Settings) && (
                <ButtonLink href="/settings/bank-accounts">{t("addBankAccount")}</ButtonLink>
              )}
            </div>
          </div>
        )}
        <h2 className="flex items-center gap-4 px-4 pt-4 text-sm font-bold tracking-wide uppercase before:h-px before:flex-1 before:bg-border after:h-px after:flex-1 after:bg-border">
          {t("cashRegisters")}
        </h2>
        {cash.map(section)}
        <div className={cn(inner, "flex justify-center pb-6")}>
          <Button variant="outline" size="sm" onClick={() => setAddingCash(true)}>
            <CirclePlusIcon data-icon="inline-start" className="text-primary" />
            {t("settings.cash.add")}
          </Button>
        </div>
      </Panel>
    </>
  );
}
