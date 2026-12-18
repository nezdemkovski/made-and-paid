import { CountryFeature } from "@/types/shared";
import { Link } from "@inertiajs/react";
import { CirclePlusIcon } from "@/components/icons";
import { useState } from "react";
import { useTranslation } from "react-i18next";

import { inner, Panel, SectionTitle } from "@/components/layout/page";
import { ButtonLink } from "@/components/common/button-link";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { NewCashRegisterDialog } from "@/features/bank/components/account-forms";
import { useAccess, useLocalCurrency } from "@/features/navigation/lib/shell-props";
import { money } from "@/lib/format";
import { DetailRow } from "@/features/bank/components/bank-settings";
import { cn } from "cn";
import type { LedgerAccount } from "@/types/bank";
import { BankAccountKind } from "@/types/bank";

interface Props {
  ledgerAccounts: LedgerAccount[];
  currencies: string[];
}

function AccountCard({ account: a }: { account: LedgerAccount }) {
  const { t } = useTranslation("bank");
  return (
    <Card aria-labelledby={`ledger-account-${a.id}`} role="region">
      <CardHeader>
        <CardTitle id={`ledger-account-${a.id}`}>
          {a.kind === BankAccountKind.Bank && `${t("settings.accountTitle")} `}
          <Link href={`/bank/accounts/${a.id}`}>{a.name}</Link>{" "}
          {a.kind === BankAccountKind.Cash && (
            <span className="text-muted-foreground">({a.currency})</span>
          )}
        </CardTitle>
      </CardHeader>
      <CardContent className="flex flex-col gap-1">
        {a.kind === BankAccountKind.Bank && (
          <>
            <DetailRow label={t("settings.number")}>{a.number}</DetailRow>
            <DetailRow label={t("settings.iban")}>{a.iban}</DetailRow>
            <DetailRow label={t("settings.swiftBic")}>{a.swift_bic}</DetailRow>
            <DetailRow label={t("settings.currency")}>{a.currency}</DetailRow>
          </>
        )}
        <DetailRow label={t("balance")}>
          <span className={cn("tabular-nums", a.balance.startsWith("-") && "text-destructive")}>
            {money(a.balance, a.currency)}
          </span>{" "}
          <span className="text-muted-foreground">
            ({t("movements", { count: a.movement_count })})
          </span>
        </DetailRow>
        {a.is_default && (
          <div className="pt-2">
            <Badge>{t("settings.defaultAccount")}</Badge>
          </div>
        )}
      </CardContent>
    </Card>
  );
}

export default function Index({ ledgerAccounts, currencies }: Props) {
  const { t } = useTranslation("bank");
  const { supports } = useAccess();
  const localCurrency = useLocalCurrency();
  const [addingCash, setAddingCash] = useState(false);
  const banks = ledgerAccounts.filter((a) => a.kind === BankAccountKind.Bank);
  const active = banks.filter((a) => a.active);
  const inactive = banks.filter((a) => !a.active);
  const cash = ledgerAccounts.filter((a) => a.kind === BankAccountKind.Cash);
  return (
    <>
      {addingCash && (
        <NewCashRegisterDialog
          currencies={currencies}
          currency={localCurrency}
          onClose={() => setAddingCash(false)}
        />
      )}
      <Panel>
        <SectionTitle>{t("settings.activeAccounts")}</SectionTitle>
        <div className={cn(inner, "grid gap-6 pt-2 pb-6 lg:grid-cols-[2fr_1fr]")}>
          <div className="flex flex-col gap-4">
            {active.map((a) => (
              <AccountCard key={a.id} account={a} />
            ))}
            <ButtonLink variant="dashed" size="card" href="/settings/bank-accounts">
              <CirclePlusIcon data-icon="inline-start" />
              {t("settings.addAccount")}
            </ButtonLink>
          </div>
          <aside className="flex flex-col gap-6 text-sm">
            <section aria-labelledby="pairing-help" className="flex flex-col gap-2">
              <h2 id="pairing-help" className="text-sm font-bold tracking-wide uppercase">
                {t("settings.pairingHelpTitle")}
              </h2>
              <p className="text-muted-foreground">
                {t(
                  supports(CountryFeature.AutomaticPaymentReference)
                    ? "settings.pairingHelp"
                    : "reference.pairing",
                )}
              </p>
              <h3 className="font-bold">{t("settings.pairingHowTitle")}</h3>
              <p className="text-muted-foreground">{t("settings.pairingHow")}</p>
            </section>
          </aside>
        </div>
        {inactive.length > 0 && (
          <>
            <SectionTitle>{t("settings.inactiveAccounts")}</SectionTitle>
            <div className={cn(inner, "grid gap-4 pt-2 pb-8 md:grid-cols-2")}>
              {inactive.map((a) => (
                <AccountCard key={a.id} account={a} />
              ))}
            </div>
          </>
        )}
        <SectionTitle>{t("settings.cash.active")}</SectionTitle>
        <div className={cn(inner, "flex max-w-3xl flex-col gap-4 pt-2 pb-8")}>
          {cash.map((a) => (
            <AccountCard key={a.id} account={a} />
          ))}
          <Button variant="dashed" size="card" onClick={() => setAddingCash(true)}>
            <CirclePlusIcon data-icon="inline-start" />
            {t("settings.cash.add")}
          </Button>
        </div>
      </Panel>
    </>
  );
}
