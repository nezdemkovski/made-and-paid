import { SettingsGroup } from "@/types/settings";
import type { FlashData } from "@/types/flash";
import { BankSuggestion } from "@/features/bank-lookup/components/bank-suggestion";
import { SudoGate } from "@/features/settings/components/sudo-gate";
import { useProtectedSettings } from "@/features/settings/lib/sudo";
import type { VisitOptions } from "@inertiajs/core";
import {
  SettingsSplit,
  SettingsDetail,
  DefaultStar,
} from "@/features/settings/components/settings-split";
import { SettingsArt } from "@/features/settings/components/settings-art";
import { useRecordEditor, useCanLeave } from "@/features/settings/lib/pending-changes";
import { BankAccountKind } from "@/types/bank";
import { Link, router, useForm } from "@inertiajs/react";
import { useTranslation } from "react-i18next";

import { CurrencyOptions } from "@/components/common/currency-options";
import { FormRow } from "@/components/common/form-row";
import { PageHeader } from "@/components/layout/page";
import { Button } from "@/components/ui/button";
import { Checkbox } from "@/components/ui/checkbox";
import { Input } from "@/components/ui/input";
import { NativeSelect } from "@/components/ui/native-select";
import { SettingsForm } from "@/features/settings/components/settings-form";
import { CountryFeature, Section } from "@/types/shared";
import { useLocalCurrency, useAccess } from "@/features/navigation/lib/shell-props";
import { decimalString } from "@/lib/amount";
import { storedDecimalInput } from "@/lib/format";
import { bindFields } from "@/lib/fields";

interface BankAccount {
  id: number;
  name: string;
  number: string | null;
  iban: string | null;
  swift_bic: string | null;
  currency: string;
  is_default: boolean;
  kind: BankAccountKind;
  initial_balance: string;
  active: boolean;
  currency_locked: boolean;
  deletable: boolean;
}

interface Props {
  bankAccounts: BankAccount[];
  currencies: string[];
}

interface BankAccountValues {
  name: string;
  number: string;
  iban: string;
  swift_bic: string;
  currency: string;
  initial_balance: string;
  is_default: boolean;
}

const payload = (v: BankAccountValues) => ({
  name: v.name,
  number: v.number || null,
  iban: v.iban.replace(/\s/g, "") || null,
  swift_bic: v.swift_bic || null,
  currency: v.currency,
  initial_balance: decimalString(v.initial_balance),
  is_default: v.is_default,
});

const colors = [
  "[--card-color:var(--icon-mint)]",
  "[--card-color:var(--icon-lilac)]",
  "[--card-color:var(--icon-peach)]",
  "[--card-color:var(--icon-gold)]",
];

function accountIcon(account: BankAccount) {
  return (
    <span className={colors[(account.id - 1) % colors.length]}>
      <SettingsArt group={SettingsGroup.Payments} />
    </span>
  );
}

function BankAccountEditor({
  account,
  currencies,
  currency,
  onSaved,
  onClose,
}: {
  account?: BankAccount;
  currencies: string[];
  currency: string;
  onSaved: (flash: FlashData) => void;
  onClose: () => void;
}) {
  const { t } = useTranslation("bank");
  const { supports } = useAccess();
  const { confirm, save, dialog } = useProtectedSettings();
  const form = useForm<BankAccountValues>({
    name: account?.name ?? "",
    number: account?.number ?? "",
    iban: account?.iban ?? "",
    swift_bic: account?.swift_bic ?? "",
    currency: account?.currency ?? currency,
    initial_balance: storedDecimalInput(account?.initial_balance ?? "0"),
    is_default: false,
  });
  const { errors, error, text } = bindFields(form);
  return (
    <>
      {dialog}
      <SettingsForm
        form={form}
        onDismiss={account ? undefined : onClose}
        label={t("settings.form.save")}
        className="min-w-0"
        onSave={(done) => {
          form.transform(payload);
          const options: VisitOptions = {
            preserveScroll: true,
            onFlash: onSaved,
            onSuccess: done,
          };
          save(t("settings.form.save"), () => {
            if (account) form.put(`/settings/bank-accounts/${account.id}`, options);
            else form.post("/settings/bank-accounts", options);
          });
        }}
      >
        <SettingsDetail
          title={account?.name ?? t("settings.form.newTitle")}
          icon={account ? accountIcon(account) : <SettingsArt group={SettingsGroup.Payments} />}
        >
          <div className="grid grid-cols-2 items-start gap-x-3 gap-y-4 @lg/detail:gap-5">
            <div className="col-span-full">
              <FormRow label={t("settings.form.name")} htmlFor="ba-name" required>
                <Input {...text("name")} id="ba-name" required />
                {error("name")}
              </FormRow>
            </div>
            <div className="col-span-full grid grid-cols-[minmax(0,1fr)_6rem] items-start gap-3 @xs/detail:grid-cols-[minmax(0,1fr)_8rem] @xl/detail:grid-cols-2 @lg/detail:gap-5">
              <FormRow label={t("settings.form.number")} htmlFor="ba-number">
                <Input
                  {...text("number")}
                  id="ba-number"
                  placeholder={
                    supports(CountryFeature.DomesticBankLookup) ? "123456789/0800" : undefined
                  }
                />
                <BankSuggestion
                  number={form.data.number}
                  apply={(values) => form.setData((prev) => ({ ...prev, ...values }))}
                />
                {error("number")}
              </FormRow>
              <FormRow
                label={t("settings.form.currency")}
                htmlFor="ba-currency"
                hint={account?.currency_locked ? t("settings.form.currencyLocked") : undefined}
              >
                <NativeSelect
                  id="ba-currency"
                  className="w-full"
                  disabled={account?.currency_locked}
                  aria-invalid={!!errors.currency}
                  value={form.data.currency}
                  onChange={(e) => form.setData("currency", e.target.value)}
                >
                  <CurrencyOptions currencies={currencies} />
                </NativeSelect>
                {error("currency")}
              </FormRow>
            </div>
            <FormRow
              className="col-span-full @xl/detail:col-span-1"
              label={t("settings.form.iban")}
              htmlFor="ba-iban"
            >
              <Input {...text("iban")} id="ba-iban" />
              <BankSuggestion
                iban
                number={form.data.iban}
                apply={(values, name) =>
                  form.setData((prev) => ({ ...prev, ...values, name: prev.name || name || "" }))
                }
              />
              {error("iban")}
            </FormRow>
            <FormRow label={t("settings.form.swiftBic")} htmlFor="ba-swift">
              <Input {...text("swift_bic")} id="ba-swift" />
              {error("swift_bic")}
            </FormRow>
            <FormRow label={t("settings.form.initialBalance")} htmlFor="ba-initial">
              <Input {...text("initial_balance")} id="ba-initial" inputMode="decimal" />
              {error("initial_balance")}
            </FormRow>
            <div className="col-span-full flex min-h-10 items-center self-end @xl/detail:col-span-1">
              {account?.is_default ? (
                <div
                  className="flex items-center gap-2 text-sm font-semibold"
                  title={t("settings.form.defaultLocked")}
                >
                  <DefaultStar label={t("settings.form.defaultLocked")} />
                  {t("settings.defaultAccount")}
                </div>
              ) : (
                <label
                  className="flex min-h-10 cursor-pointer items-center gap-2 text-sm font-semibold"
                  htmlFor="ba-default"
                >
                  <Checkbox
                    id="ba-default"
                    checked={form.data.is_default}
                    onCheckedChange={(on) => form.setData("is_default", on === true)}
                  />
                  {t("settings.makeDefault")}
                  {error("is_default")}
                </label>
              )}
            </div>
          </div>
          {account && !account.is_default && account.deletable && (
            <div className="flex justify-end">
              <Button
                type="button"
                variant="link-destructive"
                size="inline"
                disabled={form.processing}
                onClick={() =>
                  confirm({
                    title: t("settings.form.confirmDelete"),
                    description: [account.name, account.number || account.iban, account.currency]
                      .filter(Boolean)
                      .join(" · "),
                    confirm: t("settings.form.delete"),
                    destructive: true,
                    onConfirm: () =>
                      router.delete(`/settings/bank-accounts/${account.id}`, {
                        preserveScroll: true,
                      }),
                  })
                }
              >
                {t("settings.form.delete")}
              </Button>
            </div>
          )}
        </SettingsDetail>
      </SettingsForm>
    </>
  );
}

export default function Index({ bankAccounts, currencies }: Props) {
  const { t } = useTranslation("bank");
  const { t: ts } = useTranslation("settings");
  const localCurrency = useLocalCurrency();
  const canLeave = useCanLeave();
  const access = useAccess();
  const banks = bankAccounts.filter((a) => a.kind === BankAccountKind.Bank);
  const editor = useRecordEditor(
    banks,
    banks.find((a) => a.is_default),
  );
  const account = editor.current;
  const help = (
    <aside aria-labelledby="pairing-help" className="flex flex-col gap-1.5 text-sm">
      <h3 id="pairing-help" className="font-bold">
        {t("settings.pairingHelpTitle")}
      </h3>
      <p className="text-muted-foreground">
        {t(
          access.supports(CountryFeature.AutomaticPaymentReference)
            ? "settings.pairingSummary"
            : "reference.pairing",
        )}
      </p>
      {access.sees(Section.Expenses) && (
        <Link href="/bank/accounts" onBefore={() => canLeave(() => router.visit("/bank/accounts"))}>
          {t("settings.matchLink")}
        </Link>
      )}
    </aside>
  );
  return (
    <>
      <PageHeader title={ts("menu.bankAccounts.title")} />
      <SettingsSplit
        label={t("settings.activeAccounts")}
        empty={{
          art: <SettingsArt group={SettingsGroup.Payments} large />,
          title: t("settings.form.newTitle"),
          description: t("settings.bankEmpty"),
          extra: <div className="text-center">{help}</div>,
        }}
        selected={account?.id}
        items={banks.map((a) => {
          const number = (a.number?.split("/")[0] || a.iban)?.replace(/\s/g, "").slice(-4);
          return {
            id: a.id,
            title: a.name,
            detail: number ? `${a.currency} · •• ${number}` : a.currency,
            keywords: [a.number, a.iban, a.swift_bic].join(" "),
            icon: accountIcon(a),
            star: a.is_default ? t("settings.defaultAccount") : undefined,
            onSelect: () => editor.pick(a.id),
          };
        })}
        add={{ label: t("settings.addAccount"), active: editor.creating, onClick: editor.start }}
      >
        {(account || editor.creating) && (
          <SudoGate key={account?.id ?? "new"} keepEditor description={ts("sudo.bank")}>
            <BankAccountEditor
              key={JSON.stringify(account) ?? "new"}
              account={account}
              currencies={currencies}
              currency={localCurrency}
              onSaved={editor.saved}
              onClose={editor.cancel}
            />
          </SudoGate>
        )}
        <div className="mt-7">{help}</div>
      </SettingsSplit>
    </>
  );
}
