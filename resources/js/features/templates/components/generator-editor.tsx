import { useState } from "react";
import type { ReactNode } from "react";
import { router } from "@inertiajs/react";
import type { InertiaFormProps } from "@inertiajs/react";
import { useTranslation } from "react-i18next";

import { useConfirm } from "@/components/common/confirm";
import { DateInput } from "@/components/common/date-input";
import { FormRow } from "@/components/common/form-row";
import { inner } from "@/components/layout/page";
import { Button } from "@/components/ui/button";
import { FieldError, FieldGroup } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { NativeSelect, NativeSelectOption } from "@/components/ui/native-select";
import { Switch } from "@/components/ui/switch";
import { InvoiceForm } from "@/features/invoices/components/invoice-form";
import { InvoiceFormActions } from "@/features/invoices/components/invoice-form-actions";
import {
  generatorFormOptions,
  PERIOD_PRESETS,
  PeriodPreset,
  presetOf,
  SCHEDULE_FIELDS,
  toGeneratorInput,
} from "@/features/templates/lib/generator-values";
import { cn } from "cn";
import type {
  GeneratorFormProps,
  GeneratorValues,
  GeneratorView,
  RecurrenceUnit,
} from "@/types/generators";
import { DocumentType } from "@/types/invoices";

export function GeneratorEditor({
  form,
  options,
  generator,
  header,
}: {
  form: InertiaFormProps<GeneratorValues>;
  options: GeneratorFormProps;
  generator?: GeneratorView;
  header: (title: string) => ReactNode;
}) {
  const { t } = useTranslation("templates");
  const { t: tc } = useTranslation();
  const [confirm, dialog] = useConfirm();
  const v = form.data;
  const errors = form.errors as Record<string, string>;
  const formOptions = generatorFormOptions(options);
  const [wantEnd, setWantEnd] = useState(!!v.end_on);
  const [custom, setCustom] = useState(
    presetOf(v.period_count, v.period_unit) === PeriodPreset.Custom,
  );
  const set = (patch: Partial<GeneratorValues>) => form.setData((prev) => ({ ...prev, ...patch }));
  const fieldError = (key: string) =>
    errors[key] && <FieldError className="w-full">{errors[key]}</FieldError>;

  const save = () => {
    form.transform((data) => toGeneratorInput(data, wantEnd, t("editor.defaultName")));
    if (generator) form.put(`/generators/${generator.id}`);
    else form.post("/generators");
  };

  const title = generator
    ? v.recurring
      ? t("editor.editRecurring")
      : t("editor.editTemplate")
    : v.recurring
      ? t("editor.newRecurring")
      : t("editor.newTemplate");

  return (
    <>
      {dialog}
      <InvoiceForm
        form={form}
        options={formOptions}
        vatPayer={formOptions.documentDefaults.charges_vat}
        template
        headerFields={SCHEDULE_FIELDS}
        header={
          <>
            {header(title)}
            <section className={cn(inner, "border-b py-8")}>
              <FieldGroup className="mx-auto max-w-3xl gap-4">
                <FormRow label={t("editor.name")} htmlFor="gname" required>
                  <Input
                    id="gname"
                    className="max-w-sm"
                    aria-invalid={!!errors.name}
                    value={v.name}
                    onChange={(e) => set({ name: e.target.value })}
                  />
                  {fieldError("name")}
                </FormRow>
                <FormRow label={t("editor.auto")} htmlFor="recurring">
                  <Switch
                    id="recurring"
                    checked={v.recurring}
                    onCheckedChange={(recurring) => set({ recurring })}
                  />
                  {fieldError("recurring")}
                </FormRow>
                <FormRow label={t("editor.proforma")} htmlFor="asProforma">
                  <Switch
                    id="asProforma"
                    checked={v.document_type === DocumentType.Proforma}
                    onCheckedChange={(proforma) =>
                      set({
                        document_type: proforma ? DocumentType.Proforma : DocumentType.Invoice,
                      })
                    }
                  />
                  {fieldError("document_type")}
                </FormRow>
                <FormRow
                  label={t("editor.taxDateEnd")}
                  htmlFor="taxDateEnd"
                  hint={t("editor.taxDateEndHint")}
                >
                  <Switch
                    id="taxDateEnd"
                    checked={v.tax_date_at_end_of_last_month}
                    onCheckedChange={(tax_date_at_end_of_last_month) =>
                      set({ tax_date_at_end_of_last_month })
                    }
                  />
                </FormRow>
                {v.recurring && (
                  <>
                    <FormRow
                      label={t("editor.startOn")}
                      htmlFor="startOn"
                      hint={t("editor.startHint")}
                    >
                      <DateInput
                        id="startOn"
                        className="w-44"
                        aria-invalid={!!errors.start_on}
                        value={v.start_on}
                        onChange={(e) => set({ start_on: e.target.value })}
                      />
                      {fieldError("start_on")}
                    </FormRow>
                    <FormRow toggle label={t("editor.lastDayInMonth")} htmlFor="lastDay">
                      <Switch
                        id="lastDay"
                        checked={v.last_day_in_month}
                        onCheckedChange={(last_day_in_month) => set({ last_day_in_month })}
                      />
                    </FormRow>
                    <FormRow label={t("editor.period")} htmlFor="period">
                      <NativeSelect
                        id="period"
                        className="w-44"
                        value={
                          custom ? PeriodPreset.Custom : presetOf(v.period_count, v.period_unit)
                        }
                        onChange={(e) => {
                          if (e.target.value === PeriodPreset.Custom) return setCustom(true);
                          setCustom(false);
                          const [count, unit] = e.target.value.split("_");
                          set({
                            period_count: Number(count),
                            period_unit: unit as RecurrenceUnit,
                          });
                        }}
                      >
                        {PERIOD_PRESETS.map((p) => (
                          <NativeSelectOption key={p} value={p}>
                            {t(`editor.periods.${p}`)}
                          </NativeSelectOption>
                        ))}
                        <NativeSelectOption value={PeriodPreset.Custom}>
                          {t("editor.periods.custom")}
                        </NativeSelectOption>
                      </NativeSelect>
                      {custom && (
                        <>
                          <Input
                            aria-label={t("editor.customCount")}
                            type="number"
                            min={1}
                            className="w-20"
                            value={v.period_count}
                            onChange={(e) =>
                              set({ period_count: Math.max(1, Number(e.target.value) || 1) })
                            }
                          />
                          <NativeSelect
                            aria-label={t("editor.period")}
                            className="w-32"
                            value={v.period_unit}
                            onChange={(e) => set({ period_unit: e.target.value as RecurrenceUnit })}
                          >
                            {options.periodUnits.map((u) => (
                              <NativeSelectOption key={u} value={u}>
                                {t(`editor.unit.${u}`, { count: v.period_count })}
                              </NativeSelectOption>
                            ))}
                          </NativeSelect>
                        </>
                      )}
                      {fieldError("period_count")}
                      {fieldError("period_unit")}
                    </FormRow>
                    <FormRow toggle label={t("editor.wantEnd")} htmlFor="wantEnd">
                      <Switch id="wantEnd" checked={wantEnd} onCheckedChange={setWantEnd} />
                    </FormRow>
                    {wantEnd && (
                      <FormRow label={t("editor.endOn")} htmlFor="end">
                        <DateInput
                          id="end"
                          className="w-44"
                          aria-invalid={!!errors.end_on}
                          value={v.end_on ?? ""}
                          onChange={(e) => set({ end_on: e.target.value || null })}
                        />
                        {fieldError("end_on")}
                      </FormRow>
                    )}
                    <FormRow
                      label={t("editor.sendEmail")}
                      htmlFor="sendEmail"
                      hint={t("editor.sendEmailHint")}
                    >
                      <Switch
                        id="sendEmail"
                        checked={v.send_email}
                        onCheckedChange={(send_email) => set({ send_email })}
                      />
                    </FormRow>
                  </>
                )}
                <FormRow label="">
                  <span className="text-sm text-muted-foreground">{t("editor.variables")}</span>
                </FormRow>
              </FieldGroup>
            </section>
          </>
        }
      >
        <div className="flex flex-wrap items-center justify-between gap-4">
          {generator ? (
            <Button
              variant="link-destructive"
              onClick={() =>
                confirm({
                  title: t("editor.deleteTitle", { name: generator.name }),
                  description: t("editor.deleteText"),
                  confirm: tc("actions.delete"),
                  destructive: true,
                  onConfirm: () => router.delete(`/generators/${generator.id}`),
                })
              }
            >
              {t("editor.delete")}
            </Button>
          ) : (
            <span />
          )}
          <InvoiceFormActions
            submitLabel={
              generator
                ? tc("actions.save")
                : v.recurring
                  ? t("editor.createRecurring")
                  : t("editor.createTemplate")
            }
            pending={form.processing}
            onSubmit={save}
          />
        </div>
      </InvoiceForm>
    </>
  );
}
