import {
  ExportStatus,
  ExportFormat,
  ExportKind,
  ExportDateColumn,
  ExportDocumentType,
  type ExportInvoiceStatus,
  type ExportOptions,
} from "@/types/exports";
import { SelectChoice } from "@/lib/select-choice";
import { useState } from "react";
import { useForm } from "@inertiajs/react";
import { useTranslation } from "react-i18next";

import { DateInput } from "@/components/common/date-input";
import { FormRow } from "@/components/common/form-row";
import { Segmented } from "@/components/common/segmented";
import { inner, PageHeader, Panel } from "@/components/layout/page";
import { Button } from "@/components/ui/button";
import { Checkbox } from "@/components/ui/checkbox";
import { FieldDescription, FieldError, FieldGroup } from "@/components/ui/field";
import { Label } from "@/components/ui/label";
import { NativeSelect, NativeSelectOption } from "@/components/ui/native-select";
import { RadioGroup, RadioGroupItem } from "@/components/ui/radio-group";
import { Spinner } from "@/components/ui/spinner";
import { exportDownloadUrl } from "@/features/exports/lib/exports";
import { SubjectCombobox } from "@/features/subjects/components/subject-combobox";
import { useTaxNumberDueExport } from "@/features/settings/lib/tax-number-due";
import { ButtonLink } from "@/components/common/button-link";
import { monthName } from "@/lib/format";
import { cn } from "cn";
import type { DocumentContactOption } from "@/types/documents";

interface Props {
  options: ExportOptions;
  ids: number[];
  contacts: DocumentContactOption[];
}

interface Values {
  format: ExportFormat;
  period: string;
  year: number;
  date_from: string;
  date_to: string;
  date_column: ExportDateColumn;
  contact_id: number | null;
  statuses: ExportInvoiceStatus[];
  document_type: ExportDocumentType;
  lock_exported: boolean;
}

export default function Create({ options, ids, contacts }: Props) {
  const { t } = useTranslation("exports");
  const { kind } = options;
  const recurring = kind === ExportKind.Recurring;
  const [custom, setCustom] = useState(false);
  const eInvoicesDue = useTaxNumberDueExport();
  const blocked = (f: ExportFormat) => !!eInvoicesDue && options.e_invoices.includes(f);
  const form = useForm<Values>({
    format: options.formats[0]!,
    period: options.period,
    year: options.year,
    date_from: "",
    date_to: "",
    date_column: options.date_columns[0] ?? ExportDateColumn.Issued,
    contact_id: options.contact_id,
    statuses: options.statuses,
    document_type: ExportDocumentType.All,
    lock_exported: kind === ExportKind.Expenses,
  });
  const { data, setData, errors, processing } = form;
  const lock = data.lock_exported && !recurring;
  const noStatus = kind === ExportKind.Invoices && !ids.length && !data.statuses.length;

  const submit = () => {
    if (noStatus) return;
    form.transform((d) => ({
      kind,
      format: d.format,
      ...(ids.length
        ? { ids }
        : recurring
          ? {}
          : {
              ...(custom
                ? {
                    period: SelectChoice.Custom,
                    date_from: d.date_from || undefined,
                    date_to: d.date_to || undefined,
                  }
                : { period: d.period, year: d.year }),
              date_column: d.date_column,
              ...(d.contact_id ? { contact_id: d.contact_id } : {}),
              ...(kind === ExportKind.Invoices
                ? { statuses: d.statuses, document_type: d.document_type }
                : {}),
            }),
      lock_exported: lock,
    }));
    form.post("/exports", {
      onSuccess: (page) => {
        const created = page.flash.createdExport;
        if (created?.status === ExportStatus.Ready)
          window.location.assign(exportDownloadUrl(created.id));
      },
    });
  };

  return (
    <Panel>
      <PageHeader title={t(`form.title.${kind}`)} />
      <form
        className={cn(inner, "py-8")}
        onSubmit={(e) => {
          e.preventDefault();
          submit();
        }}
      >
        <FieldGroup className="mx-auto max-w-3xl gap-4">
          <FormRow
            label={t("form.format")}
            hint={
              data.format === ExportFormat.Pdf || data.format === ExportFormat.Zip
                ? t(ids.length ? "form.selectedTiming" : "form.filterTiming")
                : undefined
            }
          >
            <RadioGroup
              aria-label={t("form.format")}
              value={data.format}
              onValueChange={(f) => setData("format", f as ExportFormat)}
              className="flex flex-col gap-2"
            >
              {options.formats.map((f) => (
                <Label key={f}>
                  <RadioGroupItem value={f} disabled={blocked(f)} />
                  {kind === ExportKind.Expenses && f === ExportFormat.Zip
                    ? t("format.zipAttachments")
                    : t(`format.${f}`)}
                </Label>
              ))}
            </RadioGroup>
            {eInvoicesDue && options.formats.some(blocked) && (
              <FieldDescription className="w-full">
                {eInvoicesDue.reason}{" "}
                {eInvoicesDue.action && (
                  <ButtonLink variant="link" size="inline" href="/settings/company">
                    {eInvoicesDue.action}
                  </ButtonLink>
                )}
              </FieldDescription>
            )}
            {errors.format && <FieldError className="w-full">{errors.format}</FieldError>}
          </FormRow>
          {ids.length > 0 ? (
            <FormRow label="">
              <span>{t("form.selected", { count: ids.length })}</span>
            </FormRow>
          ) : (
            !recurring && (
              <>
                <FormRow label={t("form.period")} htmlFor="period">
                  {custom ? (
                    <>
                      <DateInput
                        aria-label={t("form.from")}
                        className="w-44"
                        value={data.date_from}
                        onChange={(e) => setData("date_from", e.target.value)}
                      />
                      <DateInput
                        aria-label={t("form.to")}
                        className="w-44"
                        value={data.date_to}
                        onChange={(e) => setData("date_to", e.target.value)}
                      />
                    </>
                  ) : (
                    <>
                      <NativeSelect
                        id="period"
                        className="w-48"
                        value={data.period}
                        onChange={(e) => setData("period", e.target.value)}
                      >
                        <NativeSelectOption value="1y">{t("form.wholeYear")}</NativeSelectOption>
                        {[1, 2, 3, 4].map((q) => (
                          <NativeSelectOption key={q} value={`${q}q`}>
                            {t("form.quarter", { n: q })}
                          </NativeSelectOption>
                        ))}
                        {Array.from({ length: 12 }, (_, i) => (
                          <NativeSelectOption key={i} value={`${i + 1}m`}>
                            {monthName(i + 1)}
                          </NativeSelectOption>
                        ))}
                      </NativeSelect>
                      <NativeSelect
                        aria-label={t("form.year")}
                        className="w-28"
                        value={data.year}
                        onChange={(e) => setData("year", Number(e.target.value))}
                      >
                        {options.years.map((y) => (
                          <NativeSelectOption key={y} value={y}>
                            {y}
                          </NativeSelectOption>
                        ))}
                      </NativeSelect>
                    </>
                  )}
                  <Button
                    type="button"
                    variant="link"
                    size="sm"
                    onClick={() => setCustom((c) => !c)}
                  >
                    {custom ? t("form.period") : t("form.custom")}
                  </Button>
                  {(errors.period || errors.date_from || errors.date_to) && (
                    <FieldError className="w-full">
                      {errors.period ?? errors.date_from ?? errors.date_to}
                    </FieldError>
                  )}
                </FormRow>
                {options.date_columns.length > 0 && (
                  <FormRow label={t("form.dateColumn")}>
                    <Segmented
                      value={data.date_column}
                      onChange={(c) => setData("date_column", c)}
                      options={options.date_columns.map((c) => ({
                        value: c,
                        label: t(`dateColumn.${c}`),
                      }))}
                    />
                  </FormRow>
                )}
                <FormRow
                  label={kind === ExportKind.Expenses ? t("form.supplier") : t("form.client")}
                  htmlFor="exportSubject"
                >
                  <SubjectCombobox
                    id="exportSubject"
                    contacts={contacts}
                    value={data.contact_id}
                    onChange={(s) => setData("contact_id", s?.id ?? null)}
                  />
                </FormRow>
                {kind === ExportKind.Invoices && (
                  <>
                    <FormRow label={t("form.statuses")}>
                      {options.statuses.map((s) => (
                        <Label key={s} className="flex items-center">
                          <Checkbox
                            checked={data.statuses.includes(s)}
                            onCheckedChange={(c) =>
                              setData((prev) => ({
                                ...prev,
                                statuses: c
                                  ? [...prev.statuses, s]
                                  : prev.statuses.filter((x) => x !== s),
                              }))
                            }
                          />
                          {t(`status.${s}`)}
                        </Label>
                      ))}
                      {noStatus && (
                        <FieldError className="w-full">{t("form.chooseStatus")}</FieldError>
                      )}
                    </FormRow>
                    <FormRow label={t("form.documentType")}>
                      <Segmented
                        value={data.document_type}
                        onChange={(d) => setData("document_type", d)}
                        options={Object.values(ExportDocumentType).map((d) => ({
                          value: d,
                          label: t(`documentType.${d}`),
                        }))}
                      />
                    </FormRow>
                  </>
                )}
              </>
            )
          )}
          {!recurring && (
            <FormRow label={t("form.lock")} htmlFor="lockExported">
              <Checkbox
                id="lockExported"
                checked={data.lock_exported}
                onCheckedChange={(c) => setData("lock_exported", !!c)}
              />
            </FormRow>
          )}
          <div className="mt-4 flex justify-center">
            <Button type="submit" variant="secondary" size="lg" disabled={processing || noStatus}>
              {processing && <Spinner data-icon="inline-start" />}
              {lock ? t("form.submitLock") : t("form.submit")}
            </Button>
          </div>
        </FieldGroup>
      </form>
    </Panel>
  );
}
