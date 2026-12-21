import { Link, router } from "@inertiajs/react";
import { useTranslation } from "react-i18next";

import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardFooter, CardHeader, CardTitle } from "@/components/ui/card";
import { Label } from "@/components/ui/label";
import { RadioGroup, RadioGroupItem } from "@/components/ui/radio-group";
import { Switch } from "@/components/ui/switch";
import { useShellProps } from "@/features/navigation/lib/shell-props";
import { money } from "@/lib/format";
import type { BalanceVisibility, LedgerAccount } from "@/types/bank";

type LedgerAccountPatch = Partial<
  Pick<
    LedgerAccount,
    "balance_visibility" | "pairing" | "expense_pairing" | "payment_adjustment" | "active"
  >
>;

const saveLedgerAccount = (id: number, patch: LedgerAccountPatch) =>
  router.put(`/bank/accounts/${id}`, patch, { preserveScroll: true });

export function BalanceVisibilityField({
  account,
  options,
}: {
  account: LedgerAccount;
  options: BalanceVisibility[];
}) {
  const { t } = useTranslation("bank");
  const name = `balance-${account.id}`;
  return (
    <fieldset className="flex flex-col gap-2">
      <legend className="mb-2 font-bold">{t("settings.balance")}</legend>
      <RadioGroup
        aria-label={`${t("settings.balance")} – ${account.name}`}
        value={account.balance_visibility}
        onValueChange={(v) =>
          saveLedgerAccount(account.id, { balance_visibility: v as BalanceVisibility })
        }
        className="flex flex-wrap gap-4"
      >
        {options.map((value) => (
          <Label key={value}>
            <RadioGroupItem value={value} id={`${name}-${value}`} />
            {t(`settings.balanceOptions.${value}`).split(" – ")[0]}
          </Label>
        ))}
      </RadioGroup>
      <div className="text-sm text-muted-foreground">
        <p>{t("settings.balanceHelp")}</p>
        <p className="tabular-nums">
          {t("settings.balanceNow", { amount: money(account.balance, account.currency) })}
        </p>
        <ul className="mt-1">
          {options.map((value) => (
            <li key={value}>{t(`settings.balanceOptions.${value}`)}</li>
          ))}
        </ul>
      </div>
    </fieldset>
  );
}

function SwitchRow({
  id,
  label,
  checked,
  onChange,
  children,
}: {
  id: string;
  label: string;
  checked: boolean;
  onChange: (v: boolean) => void;
  children?: React.ReactNode;
}) {
  return (
    <div className="flex flex-col gap-1">
      <Label htmlFor={id}>
        <Switch id={id} checked={checked} onCheckedChange={onChange} />
        {label}
      </Label>
      {children}
    </div>
  );
}

export function DetailRow({ label, children }: { label: string; children: React.ReactNode }) {
  return (
    <div className="flex flex-wrap gap-x-4">
      <span className="w-48 text-muted-foreground">{label}</span>
      <span>{children}</span>
    </div>
  );
}

export function BankAccountCard({
  account: a,
  balanceVisibilities,
}: {
  account: LedgerAccount;
  balanceVisibilities: BalanceVisibility[];
}) {
  const { t } = useTranslation("bank");
  const { account } = useShellProps();
  const adjustable = account?.capabilities.paymentAdjustment?.currency === a.currency;
  const save = (patch: LedgerAccountPatch) => saveLedgerAccount(a.id, patch);
  return (
    <Card aria-labelledby={`bank-account-${a.id}`} role="region">
      <CardHeader>
        <CardTitle id={`bank-account-${a.id}`}>
          {t("settings.accountTitle")} <Link href="/settings/bank-accounts">{a.name}</Link>
        </CardTitle>
      </CardHeader>
      <CardContent className="flex flex-col gap-5">
        <div className="flex flex-col gap-1">
          <DetailRow label={t("settings.number")}>{a.number}</DetailRow>
          <DetailRow label={t("settings.iban")}>
            {a.iban ?? <Link href="/settings/bank-accounts">{t("settings.fill")}</Link>}
          </DetailRow>
          <DetailRow label={t("settings.swiftBic")}>
            {a.swift_bic ?? <Link href="/settings/bank-accounts">{t("settings.fill")}</Link>}
          </DetailRow>
          <DetailRow label={t("settings.currency")}>{a.currency}</DetailRow>
        </div>
        {a.active ? (
          <>
            <div className="flex flex-col gap-3">
              <SwitchRow
                id={`pairing-${a.id}`}
                label={t("settings.pairing")}
                checked={a.pairing}
                onChange={(pairing) => save({ pairing })}
              />
              <SwitchRow
                id={`expense-pairing-${a.id}`}
                label={t("settings.expensePairing")}
                checked={a.expense_pairing}
                onChange={(expense_pairing) => save({ expense_pairing })}
              />
              {adjustable && (
                <SwitchRow
                  id={`adjustment-${a.id}`}
                  label={t("settings.adjustment")}
                  checked={a.payment_adjustment}
                  onChange={(payment_adjustment) => save({ payment_adjustment })}
                >
                  <details className="text-muted-foreground">
                    <summary className="cursor-pointer">
                      {t("settings.adjustmentHelpTitle")}
                    </summary>
                    <p>{t("settings.adjustmentHelp", { currency: a.currency })}</p>
                    <p>{t("settings.adjustmentExample", { currency: a.currency })}</p>
                  </details>
                </SwitchRow>
              )}
              {a.movement_count === 0 && (
                <p className="text-muted-foreground">{t("settings.waiting")}</p>
              )}
            </div>
            <BalanceVisibilityField account={a} options={balanceVisibilities} />
          </>
        ) : null}
      </CardContent>
      <CardFooter className="flex-wrap">
        {!a.active ? (
          <Button variant="outline" size="sm" onClick={() => save({ active: true })}>
            {t("settings.activate")}
          </Button>
        ) : a.is_default ? (
          <Badge>{t("settings.defaultAccount")}</Badge>
        ) : (
          <Button variant="destructive" size="sm" onClick={() => save({ active: false })}>
            {t("settings.form.deactivate")}
          </Button>
        )}
      </CardFooter>
    </Card>
  );
}
