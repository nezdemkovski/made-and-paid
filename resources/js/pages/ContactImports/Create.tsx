import { useState } from "react";
import { useForm } from "@inertiajs/react";
import { UploadIcon } from "@/components/icons";
import { useTranslation } from "react-i18next";

import { FormRow } from "@/components/common/form-row";
import { Segmented } from "@/components/common/segmented";
import { inner, PageHeader, Panel } from "@/components/layout/page";
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { FieldError, FieldGroup } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { Spinner } from "@/components/ui/spinner";
import { cn } from "cn";
import type { ImportError } from "@/types/imports";
import { CsvSeparator } from "@/types/imports";

interface Props {
  columns: string[];
  separators: CsvSeparator[];
}

function ErrorLine({ e }: { e: ImportError }) {
  const { t } = useTranslation("subjects");
  const message = t(`import.codes.${e.code}` as "import.codes.invalid", {
    defaultValue: t("import.codes.invalid"),
  });
  return <li>{t("import.errorLine", { row: e.row, field: e.field, message })}</li>;
}

export default function Create({ columns, separators }: Props) {
  const { t } = useTranslation("subjects");
  const [importErrors, setImportErrors] = useState<ImportError[]>([]);
  const form = useForm<{ file: File | null; separator: CsvSeparator }>({
    file: null,
    separator: separators[0] ?? CsvSeparator.Comma,
  });
  const sampleCsv = `data:text/csv;charset=utf-8,${encodeURIComponent(`${columns.join(",")}\n`)}`;

  return (
    <Panel>
      <PageHeader title={t("import.title")} />
      <div className={cn(inner, "flex flex-col gap-8 py-8 md:flex-row")}>
        <form
          className="min-w-0 flex-1"
          onSubmit={(e) => {
            e.preventDefault();
            setImportErrors([]);
            form.post("/contact-imports", {
              forceFormData: true,
              preserveScroll: true,
              onFlash: (flash) => setImportErrors(flash.importErrors ?? []),
            });
          }}
        >
          <FieldGroup className="max-w-3xl gap-4">
            {importErrors.length > 0 && (
              <Alert variant="destructive">
                <AlertTitle>{t("import.failed")}</AlertTitle>
                <AlertDescription>
                  <ul className="list-disc pl-5">
                    {importErrors.slice(0, 50).map((e) => (
                      <ErrorLine key={`${e.row}-${e.field}-${e.code}`} e={e} />
                    ))}
                  </ul>
                  <p className="mt-2">{t("import.fixAndRetry")}</p>
                </AlertDescription>
              </Alert>
            )}
            <FormRow label={t("import.file")} htmlFor="import-file" hint={t("import.encoding")}>
              <Input
                id="import-file"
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
                onChange={(separator) => form.setData("separator", separator)}
                aria-label={t("import.separator")}
                options={separators.map((s) => ({ value: s, label: t(`import.${s}`) }))}
              />
            </FormRow>
            <div className="mt-4 flex justify-center md:justify-start">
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
        <aside
          aria-label={t("import.sideTitle")}
          className="rounded-lg border bg-surface p-4 text-sm md:w-80 md:flex-none"
        >
          <h2 className="mb-2 font-medium">{t("import.sideTitle")}</h2>
          <p className="text-muted-foreground">{t("import.sideText")}</p>
          <p className="mt-3">
            <a href={sampleCsv} download="kontakty.csv">
              {t("import.sample")}
            </a>
          </p>
          <p className="mt-3 text-muted-foreground">{t("import.hint")}</p>
          <code className="mt-2 block text-xs break-all text-muted-foreground">
            {columns.join(",")}
          </code>
        </aside>
      </div>
    </Panel>
  );
}
