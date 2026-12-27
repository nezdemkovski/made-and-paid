import { SettingsGroup } from "@/types/settings";
import type { FlashData } from "@/types/flash";
import { useForm, router } from "@inertiajs/react";
import { ArrowLeftRightIcon, Trash2Icon } from "@/components/icons";
import { useTranslation } from "react-i18next";

import { DateInput } from "@/components/common/date-input";
import { useConfirm } from "@/components/common/confirm";
import { PageHeader } from "@/components/layout/page";
import { Button } from "@/components/ui/button";
import { Field, FieldError, FieldLabel } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { NativeSelect, NativeSelectOption } from "@/components/ui/native-select";
import { useLocalCurrency, useShellProps } from "@/features/navigation/lib/shell-props";
import { SettingsArt } from "@/features/settings/components/settings-art";
import { SettingsForm } from "@/features/settings/components/settings-form";
import { SettingsDetail, SettingsSplit } from "@/features/settings/components/settings-split";
import { useRecordEditor } from "@/features/settings/lib/pending-changes";
import { decimalString } from "@/lib/amount";
import { date, decimalInput, number } from "@/lib/format";

interface ExchangeRate {
  id: number;
  currency: string;
  rate: string;
  valid_from: string | null;
  valid_until: string | null;
}

interface Props {
  rates: ExchangeRate[];
  available: string[];
}

export default function Index({ rates, available }: Props) {
  const { t } = useTranslation("bank");
  const localCurrency = useLocalCurrency();
  const { account } = useShellProps();
  const source = account?.capabilities.exchangeRateSource;
  const hint = source ? t("exchangeRates.hint", { source }) : t("exchangeRates.fixedHint");
  const editor = useRecordEditor(rates);
  const rate = editor.current;
  const [confirm, dialog] = useConfirm();
  const quote = (item: ExchangeRate) =>
    `1 ${item.currency} = ${number(item.rate, 6)} ${localCurrency}`;
  return (
    <>
      <PageHeader title={t("exchangeRates.title")} />
      {dialog}
      <SettingsSplit
        label={t("exchangeRates.list")}
        selected={rate?.id}
        empty={{
          art: <SettingsArt group={SettingsGroup.Payments} large />,
          title: source
            ? t(
                account?.capabilities.dailyExchangeRates
                  ? "exchangeRates.daily"
                  : "exchangeRates.monthly",
                { source },
              )
            : t("exchangeRates.manual"),
          description: available.length ? hint : t("exchangeRates.noCurrency"),
        }}
        items={rates.map((item) => ({
          id: item.id,
          title: item.valid_from
            ? `${item.currency} · ${date(item.valid_from)} – ${date(item.valid_until)}`
            : item.currency,
          detail: quote(item),
          icon: <ArrowLeftRightIcon className="size-4 shrink-0" />,
          onSelect: () => editor.pick(item.id),
        }))}
        add={
          available.length
            ? { label: t("exchangeRates.new"), active: editor.creating, onClick: editor.start }
            : undefined
        }
      >
        {rate || available.length ? (
          <SettingsDetail
            title={
              rate ? t("exchangeRates.edit", { currency: rate.currency }) : t("exchangeRates.add")
            }
            icon={<SettingsArt group={SettingsGroup.Payments} />}
            hint={hint}
          >
            <RateEditor
              key={rate?.id ?? "new"}
              available={available}
              rate={rate}
              onDismiss={rate ? undefined : editor.cancel}
              onSaved={editor.saved}
            />
            {rate && (
              <div className="flex flex-wrap items-center justify-between gap-4 pt-5">
                <p className="max-w-md text-sm text-muted-foreground">
                  {t("exchangeRates.updateHint")}
                </p>
                <Button
                  variant="destructive"
                  onClick={() =>
                    confirm({
                      title: t("exchangeRates.confirmDelete"),
                      description: quote(rate),
                      confirm: t("exchangeRates.delete", { currency: rate.currency }),
                      destructive: true,
                      onConfirm: () =>
                        router.delete(`/settings/exchange-rates/${rate.id}`, {
                          preserveScroll: true,
                        }),
                    })
                  }
                >
                  <Trash2Icon data-icon="inline-start" />
                  {t("exchangeRates.delete", { currency: rate.currency })}
                </Button>
              </div>
            )}
          </SettingsDetail>
        ) : (
          <p>{t("exchangeRates.noCurrency")}</p>
        )}
      </SettingsSplit>
    </>
  );
}

function RateEditor({
  available,
  rate,
  onDismiss,
  onSaved,
}: {
  available: string[];
  rate?: ExchangeRate;
  onDismiss?: () => void;
  onSaved: (flash: FlashData) => void;
}) {
  const { t } = useTranslation("bank");
  const localCurrency = useLocalCurrency();
  const form = useForm({
    currency: rate?.currency ?? available[0] ?? "",
    rate: rate ? decimalInput(rate.rate) : "",
    valid_from: rate?.valid_from ?? "",
    valid_until: rate?.valid_until ?? "",
  });
  const { data, errors } = form;
  return (
    <SettingsForm
      form={form}
      className="flex flex-col gap-5"
      onDismiss={onDismiss}
      label={t(rate ? "exchangeRates.update" : "exchangeRates.save")}
      onSave={(done) => {
        form.transform((values) => ({
          ...(!rate && { currency: values.currency }),
          rate: decimalString(values.rate, ""),
          valid_from: values.valid_from || null,
          valid_until: values.valid_until || null,
        }));
        if (rate)
          form.put(`/settings/exchange-rates/${rate.id}`, {
            preserveScroll: true,
            onSuccess: done,
          });
        else
          form.post("/settings/exchange-rates", {
            preserveScroll: true,
            onFlash: onSaved,
            onSuccess: done,
          });
      }}
    >
      <div className="grid items-start gap-4 py-3 @sm/detail:grid-cols-[1fr_auto_1.5fr]">
        <Field data-invalid={!!errors.currency}>
          <FieldLabel htmlFor={rate ? undefined : "rate-currency"}>
            {t("exchangeRates.currency")}
          </FieldLabel>
          {rate ? (
            <div className="flex h-10 items-center text-xl font-bold">1 {rate.currency}</div>
          ) : (
            <NativeSelect
              id="rate-currency"
              aria-invalid={!!errors.currency}
              value={data.currency}
              onChange={(e) => form.setData("currency", e.target.value)}
            >
              {available.map((c) => (
                <NativeSelectOption key={c} value={c}>
                  1 {c}
                </NativeSelectOption>
              ))}
            </NativeSelect>
          )}
          {errors.currency && <FieldError>{errors.currency}</FieldError>}
        </Field>
        <span className="hidden pt-7 text-xl font-bold @sm/detail:block">=</span>
        <Field data-invalid={!!errors.rate}>
          <FieldLabel htmlFor="rate-value">{t("exchangeRates.rate")}</FieldLabel>
          <div className="flex items-center gap-3">
            <Input
              id="rate-value"
              inputMode="decimal"
              required
              aria-invalid={!!errors.rate}
              value={data.rate}
              onChange={(e) => form.setData("rate", e.target.value)}
            />
            <span className="font-semibold">{localCurrency}</span>
          </div>
          {errors.rate && <FieldError>{errors.rate}</FieldError>}
        </Field>
      </div>
      <div className="grid gap-4 @sm/detail:grid-cols-2">
        <Field data-invalid={!!errors.valid_from}>
          <FieldLabel htmlFor="valid-from">{t("exchangeRates.validFrom")}</FieldLabel>
          <DateInput
            validate
            id="valid-from"
            value={data.valid_from}
            onChange={(e) => form.setData("valid_from", e.target.value)}
          />
          {errors.valid_from && <FieldError>{errors.valid_from}</FieldError>}
        </Field>
        <Field data-invalid={!!errors.valid_until}>
          <FieldLabel htmlFor="valid-until">{t("exchangeRates.validUntil")}</FieldLabel>
          <DateInput
            validate
            id="valid-until"
            value={data.valid_until}
            onChange={(e) => form.setData("valid_until", e.target.value)}
          />
          {errors.valid_until && <FieldError>{errors.valid_until}</FieldError>}
        </Field>
      </div>
    </SettingsForm>
  );
}
