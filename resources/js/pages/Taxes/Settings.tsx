import { BookOpenIcon, LandmarkIcon, FileTextIcon, ContactRoundIcon } from "@/components/icons";
import {
  LiveSettingsEditor,
  SettingsSection,
  SettingsForm,
} from "@/features/settings/components/settings-form";
import { FlatTaxBand } from "@/types/taxes";
import { useForm } from "@inertiajs/react";
import { useTranslation } from "react-i18next";

import { FormRow } from "@/components/common/form-row";
import { Segmented } from "@/components/common/segmented";
import { Field, FieldLabel } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { NativeSelect, NativeSelectOption } from "@/components/ui/native-select";
import { Switch } from "@/components/ui/switch";
import { TaxHeader } from "@/features/income-tax/components/tax-header";
import {
  NATIONALITIES_FIRST,
  ACCOUNTING_SOFTWARE,
  AccountingSoftware,
  TAX_OFFICES,
} from "@/features/countries/cz/income-tax/lib/taxes";
import { monthName } from "@/lib/format";
import { countryOptions } from "@/lib/labels";
import { bindFields } from "@/lib/fields";
import type { OssMode, TaxPreparer, TaxReturnDetails, TaxSettings } from "@/types/taxes";
import { AccountingType } from "@/types/taxes";

const DETAIL_FIELDS = [
  ["first_name", "firstName"],
  ["last_name", "lastName"],
  ["birth_name", "birthName"],
  ["title", "title"],
  ["street", "street"],
  ["house_number", "houseNumber"],
  ["orientation_number", "orientationNumber"],
  ["city", "city"],
  ["zip", "zip"],
  ["phone", "phone"],
  ["email", "email"],
] as const;
const PREPARER_FIELDS = [
  ["first_name", "firstName"],
  ["last_name", "lastName"],
  ["phone", "phone"],
] as const;

interface Props {
  settings: TaxSettings;
  accountingTypes: AccountingType[];
  flatRates: number[];
  flatTaxBands: FlatTaxBand[];
  ossModes: OssMode[];
}

export default function Settings(props: Props) {
  return (
    <>
      <TaxHeader />
      <LiveSettingsEditor value={props.settings}>
        <Editor {...props} />
      </LiveSettingsEditor>
    </>
  );
}

function Editor({ settings, accountingTypes, flatRates, flatTaxBands, ossModes }: Props) {
  const { t } = useTranslation("taxes");
  const { t: ts } = useTranslation("settings");
  const form = useForm<TaxSettings>(settings);
  const v = form.data;
  const set = (patch: Partial<TaxSettings>) => form.setData((p) => ({ ...p, ...patch }));
  const setDetail = (k: keyof TaxReturnDetails, value: string) =>
    set({ tax_return_details: { ...v.tax_return_details, [k]: value } });
  const setPreparer = (k: keyof TaxPreparer, value: string) =>
    set({ tax_preparer: { ...v.tax_preparer, [k]: value } });
  const { errors, error, optional: text } = bindFields(form);

  return (
    <SettingsForm
      form={form}
      onSave={(done) => {
        form.put("/settings/taxes/profile", { preserveScroll: true, onSuccess: done });
      }}
    >
      <SettingsSection title={ts("records")} icon={BookOpenIcon}>
        <FormRow label={t("settings.accountingType")}>
          <Segmented
            aria-label={t("settings.accountingType")}
            value={v.accounting_type}
            onChange={(accounting_type: AccountingType) => set({ accounting_type })}
            options={accountingTypes.map((a) => ({
              value: a,
              label: t(`accountingType.${a}`),
            }))}
          />
        </FormRow>
        {v.accounting_type === AccountingType.FlatTax && (
          <FormRow label={t("settings.flatTaxBand")}>
            <Segmented
              aria-label={t("settings.flatTaxBand")}
              value={v.flat_tax_band ?? FlatTaxBand.First}
              onChange={(flat_tax_band: FlatTaxBand) => set({ flat_tax_band })}
              options={flatTaxBands.map((b) => ({
                value: b,
                label: t(`flatTaxBand.${b}`),
              }))}
            />
          </FormRow>
        )}
        {v.accounting_type === AccountingType.FlatRate && (
          <FormRow label={t("settings.flatRate")} htmlFor="flat_rate">
            <NativeSelect
              id="flat_rate"
              aria-invalid={!!errors.flat_rate}
              value={v.flat_rate ? String(v.flat_rate) : ""}
              onChange={(e) => set({ flat_rate: e.target.value ? Number(e.target.value) : null })}
            >
              <NativeSelectOption value="">{t("settings.choose")}</NativeSelectOption>
              {flatRates.map((r) => (
                <NativeSelectOption key={r} value={r}>
                  {t(`flatRate.${r as 80 | 60 | 40 | 30}`)}
                </NativeSelectOption>
              ))}
            </NativeSelect>
            {error("flat_rate")}
          </FormRow>
        )}
        <FormRow label={t("settings.ossMode")} hint={t("settings.ossHint")}>
          <Segmented
            aria-label={t("settings.ossMode")}
            value={v.oss_mode}
            onChange={(oss_mode: OssMode) => set({ oss_mode })}
            options={ossModes.map((m) => ({ value: m, label: t(`ossMode.${m}`) }))}
          />
        </FormRow>
        <FormRow label={t("settings.software")} htmlFor="accounting_software">
          <NativeSelect
            id="accounting_software"
            value={v.accounting_software ?? ""}
            onChange={(e) => set({ accounting_software: e.target.value || null })}
          >
            <NativeSelectOption value="">{t("settings.choose")}</NativeSelectOption>
            {ACCOUNTING_SOFTWARE.map((s) => (
              <NativeSelectOption key={s} value={s}>
                {s === AccountingSoftware.Other
                  ? t("settings.softwareOther")
                  : s === AccountingSoftware.None
                    ? t("settings.softwareNone")
                    : s}
              </NativeSelectOption>
            ))}
          </NativeSelect>
        </FormRow>
        <FormRow label={t("settings.fiscalYearStart")} htmlFor="fiscal_year_start_month">
          <NativeSelect
            id="fiscal_year_start_month"
            value={String(v.fiscal_year_start_month)}
            onChange={(e) => set({ fiscal_year_start_month: Number(e.target.value) })}
          >
            {Array.from({ length: 12 }, (_, i) => (
              <NativeSelectOption key={i} value={i + 1}>
                {monthName(i + 1)}
              </NativeSelectOption>
            ))}
          </NativeSelect>
        </FormRow>
      </SettingsSection>
      <SettingsSection title={ts("filing")} icon={LandmarkIcon}>
        <FormRow label={t("settings.taxOffice")} htmlFor="tax_office">
          <Input {...text("tax_office")} list="tax-offices" className="max-w-md" />
          {error("tax_office")}
          <datalist id="tax-offices">
            {TAX_OFFICES.map((o) => (
              <option key={o} value={o} />
            ))}
          </datalist>
        </FormRow>
        <FormRow
          label={t("settings.mainActivity")}
          htmlFor="main_activity"
          hint={
            <a href="https://apl.czso.cz/irsw/" target="_blank" rel="noreferrer">
              {t("settings.verify")}
            </a>
          }
        >
          <Input {...text("main_activity")} className="max-w-md" placeholder="62010" />
          {error("main_activity")}
        </FormRow>
        <FormRow label={t("settings.dataBox")} htmlFor="data_box_number">
          <Input {...text("data_box_number")} className="w-40" maxLength={7} />
          {error("data_box_number")}
        </FormRow>
        <FormRow label={t("settings.nationality")} htmlFor="nationality">
          <NativeSelect
            id="nationality"
            value={v.nationality}
            onChange={(e) => set({ nationality: e.target.value })}
          >
            {countryOptions(NATIONALITIES_FIRST).map((c) => (
              <NativeSelectOption key={c.code} value={c.code}>
                {c.name}
              </NativeSelectOption>
            ))}
          </NativeSelect>
          {error("nationality")}
        </FormRow>
      </SettingsSection>
      <SettingsSection title={t("settings.taxReturn")} icon={FileTextIcon}>
        <FormRow toggle label={t("settings.useBillingDetails")} htmlFor="useBilling">
          <Switch
            id="useBilling"
            checked={v.tax_return_use_billing_details}
            onCheckedChange={(tax_return_use_billing_details) =>
              set({ tax_return_use_billing_details })
            }
          />
        </FormRow>
        {!v.tax_return_use_billing_details && (
          <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
            {DETAIL_FIELDS.map(([k, label]) => (
              <Field key={k}>
                <FieldLabel htmlFor={`detail-${k}`}>{t(`details.${label}`)}</FieldLabel>
                <Input
                  id={`detail-${k}`}
                  aria-invalid={!!errors[`tax_return_details.${k}`]}
                  value={v.tax_return_details[k] ?? ""}
                  onChange={(e) => setDetail(k, e.target.value)}
                />
                {error(`tax_return_details.${k}`)}
              </Field>
            ))}
          </div>
        )}
      </SettingsSection>
      <SettingsSection title={t("settings.preparer")} icon={ContactRoundIcon}>
        <div className="grid gap-4 sm:grid-cols-3">
          {PREPARER_FIELDS.map(([k, label]) => (
            <Field key={k}>
              <FieldLabel htmlFor={`preparer-${k}`}>{t(`details.${label}`)}</FieldLabel>
              <Input
                id={`preparer-${k}`}
                aria-label={`${t("settings.preparer")} – ${t(`details.${label}`)}`}
                aria-invalid={!!errors[`tax_preparer.${k}`]}
                value={v.tax_preparer[k] ?? ""}
                onChange={(e) => setPreparer(k, e.target.value)}
              />
              {error(`tax_preparer.${k}`)}
            </Field>
          ))}
        </div>
      </SettingsSection>
    </SettingsForm>
  );
}
