import { SelectChoice } from "@/lib/select-choice";
import { CountryFeature } from "@/types/shared";
import { VatRateSelect } from "@/components/common/vat-rate-select";
import { useAccess, useLocalCurrency } from "@/features/navigation/lib/shell-props";
import { useChangedSettings } from "@/features/settings/lib/changed-settings";
import { useState } from "react";
import { WalletCardsIcon, CoinsIcon, TextIcon } from "@/components/icons";
import {
  LiveSettingsEditor,
  SettingsSection,
  SettingsForm,
} from "@/features/settings/components/settings-form";
import { PaymentMethods } from "@/features/payments/components/payment-methods";
import { PaymentMethod } from "@/types/documents";
import { useCanLeave } from "@/features/settings/lib/pending-changes";
import { router, Link, useForm } from "@inertiajs/react";
import { useTranslation } from "react-i18next";

import { CurrencyOptions } from "@/components/common/currency-options";
import { FormRow } from "@/components/common/form-row";
import { Segmented } from "@/components/common/segmented";
import { PageHeader } from "@/components/layout/page";
import { Input } from "@/components/ui/input";
import { NativeSelect, NativeSelectOption } from "@/components/ui/native-select";
import { Switch } from "@/components/ui/switch";
import { Textarea } from "@/components/ui/textarea";
import { dueOptions, languageOptions } from "@/lib/labels";
import { bindFields } from "@/lib/fields";
import type { VatPriceMode } from "@/types/documents";

import type { RegistryUpdateMode } from "@/types/contacts";

interface DocumentSettings {
  due: number | "";
  payment_method: PaymentMethod;
  custom_payment_method: string | null;
  unit_name: string | null;
  language: string;
  currency: string;
  round_total: boolean;
  invoice_note: string | null;
  footer_note: string | null;
  default_vat_rate: number | "";
  vat_price_mode: VatPriceMode;
  registry_updates: RegistryUpdateMode;
  autoset_bank_account_by_currency: boolean;
}

interface Props {
  registryModes: RegistryUpdateMode[];
  settings: DocumentSettings;
  vatRates: number[];
  currencies: string[];
  languages: string[];
  paymentMethods: PaymentMethod[];
  vatPriceModes: VatPriceMode[];
  vatPayer: boolean;
}

const PRICE_MODE_LABELS = {
  without_vat: "vat.fromBase",
  from_total_with_vat: "vat.fromTotal",
} as const satisfies Record<VatPriceMode, string>;

export default function Documents(props: Props) {
  const { t } = useTranslation("settings");
  return (
    <>
      <PageHeader title={t("menu.defaults.title")} />
      <LiveSettingsEditor value={props.settings}>
        <Editor {...props} />
      </LiveSettingsEditor>
    </>
  );
}

function Editor({
  registryModes,
  settings,
  vatRates,
  currencies,
  languages,
  paymentMethods,
  vatPriceModes,
  vatPayer,
}: Props) {
  const { t } = useTranslation("settings");
  const { t: tc } = useTranslation();
  const { t: tb } = useTranslation("bank");
  const form = useForm<DocumentSettings>(settings);
  const localCurrency = useLocalCurrency();
  const { supports } = useAccess();
  const registry = supports(CountryFeature.CompanyRegistry);
  const changed = useChangedSettings(settings);
  form.transform((data) => ({
    ...changed(data),
    registry_updates: registry ? data.registry_updates : undefined,
  }));
  const canLeave = useCanLeave();
  const v = form.data;
  const { errors, error, optional: text } = bindFields(form);
  const dues = dueOptions();
  const initialCustom = !dues.some((o) => Number(o.value) === settings.due);
  const [custom, setCustom] = useState(initialCustom);
  return (
    <SettingsForm
      form={form}
      onReset={() => setCustom(initialCustom)}
      onSave={(done) => {
        form.put("/settings/documents", { preserveScroll: true, onSuccess: done });
      }}
    >
      <fieldset className="settings-stack" disabled={form.processing}>
        <SettingsSection title={t("payTerms")} icon={WalletCardsIcon}>
          <FormRow label={t("defaults.due")} htmlFor="due">
            <NativeSelect
              id="due"
              className="w-44"
              value={custom ? SelectChoice.Custom : String(v.due)}
              onChange={(e) => {
                const value = e.target.value;
                setCustom(value === SelectChoice.Custom);
                if (value !== SelectChoice.Custom) form.setData("due", Number(value));
              }}
            >
              {dues.map((o) => (
                <NativeSelectOption key={o.value} value={o.value}>
                  {o.label}
                </NativeSelectOption>
              ))}
              <NativeSelectOption value={SelectChoice.Custom}>{t("customTerm")}</NativeSelectOption>
            </NativeSelect>
            {custom && (
              <>
                <Input
                  aria-label={t("defaults.customDue")}
                  type="number"
                  min={0}
                  max={365}
                  className="w-24"
                  required
                  aria-invalid={!!errors.due}
                  value={v.due}
                  onChange={(e) =>
                    form.setData("due", e.target.value === "" ? "" : Number(e.target.value))
                  }
                />
                <span className="text-sm text-muted-foreground">{t("defaults.daysUnit")}</span>
              </>
            )}
            {error("due")}
          </FormRow>
          <FormRow label={t("defaults.paymentMethod")}>
            <div className="flex w-full min-w-0 flex-col gap-2">
              <PaymentMethods
                label={t("defaults.paymentMethod")}
                value={v.payment_method}
                methods={paymentMethods}
                onChange={(payment_method) => form.setData("payment_method", payment_method)}
              />
              {error("payment_method")}
            </div>
          </FormRow>
          {v.payment_method === PaymentMethod.Custom && (
            <FormRow label={t("defaults.customPaymentMethod")} htmlFor="custom_payment_method">
              <Input {...text("custom_payment_method")} className="max-w-sm" />
            </FormRow>
          )}
        </SettingsSection>
        <SettingsSection title={t("priceSection")} icon={CoinsIcon}>
          <FormRow
            label={t("defaults.currency")}
            htmlFor="currency"
            hint={t("defaults.currencyHint", { localCurrency })}
          >
            <NativeSelect
              id="currency"
              className="w-28"
              aria-invalid={!!errors.currency}
              value={v.currency}
              onChange={(e) => form.setData("currency", e.target.value)}
            >
              <CurrencyOptions currencies={currencies} />
            </NativeSelect>
            {error("currency")}
          </FormRow>
          <FormRow label={t("defaults.fixedRate")}>
            <Link
              href="/settings/exchange-rates"
              onBefore={() => canLeave(() => router.visit("/settings/exchange-rates"))}
            >
              {t("defaults.customRates")}
            </Link>
          </FormRow>
          <FormRow
            label={tb("settings.autosetTitle")}
            htmlFor="autoset_bank_account_by_currency"
            hint={tb("settings.autosetHelp")}
          >
            <Switch
              id="autoset_bank_account_by_currency"
              checked={v.autoset_bank_account_by_currency}
              onCheckedChange={(on) => form.setData("autoset_bank_account_by_currency", on)}
            />
          </FormRow>
          {registry && (
            <FormRow
              label={t("defaults.aresTitle")}
              htmlFor="registry_updates"
              hint={t("defaults.aresHint")}
            >
              <NativeSelect
                id="registry_updates"
                value={v.registry_updates}
                onChange={(e) =>
                  form.setData("registry_updates", e.target.value as RegistryUpdateMode)
                }
              >
                {registryModes.map((mode) => (
                  <NativeSelectOption key={mode} value={mode}>
                    {t(`defaults.registryModes.${mode}`)}
                  </NativeSelectOption>
                ))}
              </NativeSelect>
            </FormRow>
          )}
          {vatPayer && (
            <FormRow label={t("defaults.defaultVatRate")} htmlFor="default_vat_rate">
              <VatRateSelect
                id="default_vat_rate"
                className="w-24"
                rates={vatRates}
                aria-invalid={!!errors.default_vat_rate}
                value={String(v.default_vat_rate)}
                onChange={(value) =>
                  form.setData("default_vat_rate", value === "" ? "" : Number(value))
                }
              />
              {error("default_vat_rate")}
            </FormRow>
          )}
          {vatPayer && (
            <FormRow label={t("defaults.vatPriceMode")}>
              <Segmented
                aria-label={t("defaults.vatPriceMode")}
                value={v.vat_price_mode}
                onChange={(mode: VatPriceMode) => form.setData("vat_price_mode", mode)}
                options={vatPriceModes.map((mode) => ({
                  value: mode,
                  label: tc(PRICE_MODE_LABELS[mode]),
                }))}
              />
            </FormRow>
          )}
          <FormRow toggle label={t("defaults.roundTotal")} htmlFor="round_total">
            <Switch
              id="round_total"
              checked={v.round_total}
              onCheckedChange={(round_total) => form.setData("round_total", round_total)}
            />
          </FormRow>
        </SettingsSection>
        <SettingsSection title={t("defaults.texts")} icon={TextIcon}>
          <FormRow label={t("defaults.language")} htmlFor="language">
            <NativeSelect
              id="language"
              className="w-44"
              value={v.language}
              onChange={(e) => form.setData("language", e.target.value)}
            >
              {languageOptions(languages).map((l) => (
                <NativeSelectOption key={l.value} value={l.value}>
                  {l.label}
                </NativeSelectOption>
              ))}
            </NativeSelect>
            {error("language")}
          </FormRow>
          <FormRow
            label={t("defaults.unitName")}
            htmlFor="unit_name"
            hint={t("defaults.unitNameHint")}
          >
            <Input {...text("unit_name")} className="w-32" />
          </FormRow>

          <FormRow label={t("defaults.invoiceNote")} htmlFor="invoice_note">
            <Textarea {...text("invoice_note")} className="max-w-xl" />
          </FormRow>
          <FormRow
            label={t("defaults.footerNote")}
            htmlFor="footer_note"
            hint={
              supports(CountryFeature.RegistrationGuidance) && (
                <>
                  <span className="block">{t("defaults.footerPerson")}</span>
                  <span className="block">{t("defaults.footerCompany")}</span>
                  <span className="block">{t("defaults.footerTip")}</span>
                </>
              )
            }
          >
            <Textarea {...text("footer_note")} className="max-w-xl" />
          </FormRow>
        </SettingsSection>
      </fieldset>
    </SettingsForm>
  );
}
