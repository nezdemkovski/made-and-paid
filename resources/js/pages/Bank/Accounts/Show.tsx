import { VisitMethod } from "@/types/shared";
import { useState } from "react";
import { CirclePlusIcon, FileUpIcon } from "@/components/icons";
import { useTranslation } from "react-i18next";

import { DateInput } from "@/components/common/date-input";
import { inner, PageHeader, Panel, SectionTitle } from "@/components/layout/page";
import { Button } from "@/components/ui/button";
import { Card, CardContent } from "@/components/ui/card";
import { Label } from "@/components/ui/label";
import { CashAccountForm } from "@/features/bank/components/account-forms";
import { BalanceVisibilityField, BankAccountCard } from "@/features/bank/components/bank-settings";
import { NewMovementDialog } from "@/features/bank/components/movement-form";
import { MovementTable } from "@/features/bank/components/movement-table";
import { StatementImport } from "@/features/bank/components/statement-import";
import { cn } from "cn";
import type { BalanceVisibility, LedgerAccount, Movement } from "@/types/bank";
import { BankAccountKind } from "@/types/bank";

interface Props {
  ledgerAccount: LedgerAccount;
  movements: Movement[];
  filters: { from?: string; to?: string };
  currencies: string[];
  balanceVisibilities: BalanceVisibility[];
}

export default function Show({
  ledgerAccount: a,
  movements,
  filters,
  currencies,
  balanceVisibilities,
}: Props) {
  const { t } = useTranslation("bank");
  const [from, setFrom] = useState(filters.from ?? "");
  const [to, setTo] = useState(filters.to ?? "");
  const [adding, setAdding] = useState(false);
  const [importing, setImporting] = useState(false);
  const path = `/bank/accounts/${a.id}`;
  return (
    <>
      {adding && <NewMovementDialog account={a} onClose={() => setAdding(false)} />}
      <Panel>
        <PageHeader
          title={a.name}
          actions={
            <div className="flex flex-wrap justify-end gap-2">
              <Button variant="secondary" size="sm" onClick={() => setAdding(true)}>
                <CirclePlusIcon data-icon="inline-start" />
                {t("newMovement")}
              </Button>
              {a.kind === BankAccountKind.Bank && (
                <Button
                  variant="outline"
                  size="sm"
                  aria-expanded={importing}
                  onClick={() => setImporting((open) => !open)}
                >
                  <FileUpIcon data-icon="inline-start" />
                  {t("import.button")}
                </Button>
              )}
            </div>
          }
        />
        {importing && <StatementImport account={a} onClose={() => setImporting(false)} />}
        <form
          className={cn(inner, "flex flex-wrap items-end gap-3 py-4")}
          method={VisitMethod.Get}
          action={`${path}/export`}
        >
          <Label className="flex items-center">
            {t("from")}
            <DateInput className="w-44" value={from} onChange={(e) => setFrom(e.target.value)} />
          </Label>
          {from && <input type="hidden" name="from" value={from} />}
          <Label className="flex items-center">
            {t("to")}
            <DateInput className="w-44" value={to} onChange={(e) => setTo(e.target.value)} />
          </Label>
          {to && <input type="hidden" name="to" value={to} />}
          <Button type="submit" variant="outline">
            {t("export")}
          </Button>
        </form>
        <div className={cn(inner, "pb-8")}>
          <MovementTable movements={movements} showVs={a.kind === BankAccountKind.Bank} />
        </div>
        {a.kind === BankAccountKind.Bank ? (
          <div className={cn(inner, "max-w-3xl border-t py-8")}>
            <BankAccountCard account={a} balanceVisibilities={balanceVisibilities} />
          </div>
        ) : (
          <div className="border-t">
            <SectionTitle>{t("settings.cash.editTitle")}</SectionTitle>
            <CashAccountForm key={a.id} account={a} currencies={currencies} />
            <div className={cn(inner, "max-w-3xl pb-8")}>
              <Card>
                <CardContent>
                  <BalanceVisibilityField account={a} options={balanceVisibilities} />
                </CardContent>
              </Card>
            </div>
          </div>
        )}
      </Panel>
    </>
  );
}
