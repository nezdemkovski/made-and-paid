import type { ImportError } from "@/types/imports";
import { InventoryView, useInventoryView } from "@/features/navigation/lib/use-current-section";
import { useState } from "react";
import { Link, useForm } from "@inertiajs/react";
import { DownloadIcon, UploadIcon } from "@/components/icons";
import { Trans, useTranslation } from "react-i18next";

import { ButtonAnchor } from "@/components/common/button-link";
import { useConfirm } from "@/components/common/confirm";
import { DateInput } from "@/components/common/date-input";
import { FormRow } from "@/components/common/form-row";
import { Segmented } from "@/components/common/segmented";
import { inner, PageHeader, Panel, SectionTitle } from "@/components/layout/page";
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { FieldError, FieldGroup } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { RadioGroup, RadioGroupItem } from "@/components/ui/radio-group";
import { Spinner } from "@/components/ui/spinner";
import { inventoryExportUrl, stocktakeUrl } from "@/features/inventory/lib/inventory";
import { InventoryExportFilter } from "@/types/inventory";
import { notify } from "@/lib/notify";
import { cn } from "cn";
import { CsvSeparator } from "@/types/imports";
import { useToday } from "@/features/navigation/lib/shell-props";

interface Props {
  columns: string[];
  separators: CsvSeparator[];
  exportFilters: InventoryExportFilter[];
}

function Stocktake() {
  const today = useToday();
  const { t } = useTranslation("inventory");
  const [date, setDate] = useState(today);
  return (
    <section id="stocktake" aria-labelledby="stocktake-title" className="border-t">
      <SectionTitle>
        <span id="stocktake-title">{t("stocktake.title")}</span>
      </SectionTitle>
      <div className={cn(inner, "pb-8")}>
        <FieldGroup className="mx-auto max-w-3xl gap-4">
          <FormRow label={t("stocktake.date")} htmlFor="stocktake-date">
            <DateInput
              id="stocktake-date"
              className="w-44"
              value={date}
              onChange={(e) => setDate(e.target.value)}
            />
            <ButtonAnchor variant="secondary" href={stocktakeUrl(date)} download>
              <DownloadIcon data-icon="inline-start" />
              {t("stocktake.export")}
            </ButtonAnchor>
          </FormRow>
          <p className="text-center text-sm text-muted-foreground">
            <Trans t={t} i18nKey="stocktake.columns" components={{ em: <em /> }} />
          </p>
        </FieldGroup>
      </div>
    </section>
  );
}

function Export({ filters }: { filters: InventoryExportFilter[] }) {
  const { t } = useTranslation("inventory");
  const [filter, setFilter] = useState<InventoryExportFilter>(
    filters[0] ?? InventoryExportFilter.All,
  );
  return (
    <section id="export" aria-labelledby="export-title" className="border-t">
      <SectionTitle>
        <span id="export-title">{t("export.title")}</span>
      </SectionTitle>
      <div className={cn(inner, "flex flex-col items-center gap-6 pb-8")}>
        <RadioGroup
          value={filter}
          onValueChange={(v) => setFilter(v as InventoryExportFilter)}
          aria-label={t("export.what")}
        >
          {filters.map((f) => (
            <div key={f} className="flex items-center gap-2">
              <RadioGroupItem value={f} id={`export-${f}`} />
              <Label htmlFor={`export-${f}`}>{t(`export.filters.${f}`)}</Label>
            </div>
          ))}
        </RadioGroup>
        <ButtonAnchor variant="secondary" href={inventoryExportUrl(filter)} download>
          <DownloadIcon data-icon="inline-start" />
          {t("export.submit")}
        </ButtonAnchor>
        <p className="text-sm text-muted-foreground">
          <Trans
            t={t}
            i18nKey="export.history"
            components={{ history: <Link href="/exports" /> }}
          />
        </p>
      </div>
    </section>
  );
}

function DeleteInventory() {
  const { t } = useTranslation("inventory");
  const { t: tc } = useTranslation();
  const [confirm, dialog] = useConfirm();
  const form = useForm({});
  const remove = (url: string) =>
    new Promise<void>((resolve) =>
      form.delete(url, {
        onFinish: () => resolve(),
        onSuccess: (page) => {
          const r = page.flash.removed;
          if (r) notify(t("clear.done", { deleted: r.deleted, archived: r.archived }));
        },
      }),
    );
  return (
    <section id="delete-inventory" aria-labelledby="delete-inventory-title" className="border-t">
      {dialog}
      <SectionTitle>
        <span id="delete-inventory-title">{t("clear.title")}</span>
      </SectionTitle>
      <div className={cn(inner, "flex flex-col items-center gap-3 pb-8 text-center")}>
        <p>
          <Trans
            t={t}
            i18nKey="clear.backup"
            components={{ export: <Link href="/inventory-imports/create?view=export" /> }}
          />
        </p>
        <p className="text-muted-foreground">{t("clear.priceListHint")}</p>
        <div className="flex flex-wrap justify-center gap-3">
          <Button
            variant="outline"
            disabled={form.processing}
            onClick={() =>
              confirm({
                title: t("clear.priceListConfirm"),
                confirm: tc("actions.delete"),
                destructive: true,
                onConfirm: () => remove("/price-list"),
              })
            }
          >
            {t("clear.priceList")}
          </Button>
          <Button
            variant="outline"
            disabled={form.processing}
            onClick={() =>
              confirm({
                title: t("clear.allConfirm"),
                confirm: tc("actions.delete"),
                destructive: true,
                onConfirm: () => remove("/inventory"),
              })
            }
          >
            {t("clear.all")}
          </Button>
        </div>
      </div>
    </section>
  );
}

export default function Create({ columns, separators, exportFilters }: Props) {
  const { t } = useTranslation("inventory");
  const view = useInventoryView();
  const [importErrors, setImportErrors] = useState<ImportError[]>([]);
  const form = useForm<{ file: File | null; separator: CsvSeparator }>({
    file: null,
    separator: separators[0] ?? CsvSeparator.Comma,
  });

  if (view) {
    return (
      <Panel>
        {view === InventoryView.Stocktake ? <Stocktake /> : <Export filters={exportFilters} />}
      </Panel>
    );
  }

  return (
    <>
      <Panel>
        <PageHeader title={t("import.title")} />
        <form
          className={cn(inner, "py-8")}
          onSubmit={(e) => {
            e.preventDefault();
            setImportErrors([]);
            form.post("/inventory-imports", {
              forceFormData: true,
              preserveScroll: true,
              onFlash: (flash) => setImportErrors(flash.importErrors ?? []),
            });
          }}
        >
          <FieldGroup className="mx-auto max-w-3xl gap-4">
            {importErrors.length > 0 && (
              <Alert variant="destructive">
                <AlertTitle>{t("import.failed")}</AlertTitle>
                <AlertDescription>
                  <ul className="list-disc pl-5">
                    {importErrors.slice(0, 50).map((e) => (
                      <li key={`${e.row}-${e.field}-${e.code}`}>
                        {t("import.errorLine", {
                          row: e.row,
                          field: e.field,
                          message: t(`import.codes.${e.code}`, {
                            defaultValue: t("import.codes.invalid"),
                          }),
                        })}
                      </li>
                    ))}
                  </ul>
                </AlertDescription>
              </Alert>
            )}
            <FormRow label={t("import.file")} htmlFor="inventory-file" hint={t("import.encoding")}>
              <Input
                id="inventory-file"
                type="file"
                accept=".csv,text/csv"
                className="max-w-sm"
                aria-invalid={!!form.errors.file}
                onChange={(e) => form.setData("file", e.target.files?.[0] ?? null)}
              />
              {form.errors.file && <FieldError className="w-full">{form.errors.file}</FieldError>}
            </FormRow>
            <FormRow label={t("import.separator")}>
              <Segmented
                value={form.data.separator}
                onChange={(s) => form.setData("separator", s)}
                aria-label={t("import.separator")}
                options={separators.map((s) => ({ value: s, label: t(`import.separators.${s}`) }))}
              />
            </FormRow>
            <FormRow label={t("import.columns")}>
              <code className="text-xs break-all text-muted-foreground">{columns.join(",")}</code>
            </FormRow>
            <p className="text-center text-sm">
              <Trans
                t={t}
                i18nKey="import.warning"
                components={{
                  export: <Link href="/inventory-imports/create?view=export" />,
                  em: <em />,
                }}
              />
            </p>
            <div className="mt-2 flex justify-center">
              <Button
                type="submit"
                variant="secondary"
                size="lg"
                disabled={!form.data.file || form.processing}
              >
                {form.processing ? (
                  <Spinner data-icon="inline-start" />
                ) : (
                  <UploadIcon data-icon="inline-start" />
                )}
                {t("import.submit")}
              </Button>
            </div>
          </FieldGroup>
        </form>
      </Panel>
      <Panel className="mt-8">
        <DeleteInventory />
      </Panel>
    </>
  );
}
