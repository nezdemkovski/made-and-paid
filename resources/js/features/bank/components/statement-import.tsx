import { usePaymentReference } from "@/features/payments/lib/use-payment-reference";
import { useRef, useState } from "react";
import { Link, useForm } from "@inertiajs/react";
import { FileUpIcon } from "@/components/icons";
import { useTranslation } from "react-i18next";

import { FormRow } from "@/components/common/form-row";
import { inner } from "@/components/layout/page";
import { Alert, AlertDescription } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { FieldGroup } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { NativeSelect, NativeSelectOption } from "@/components/ui/native-select";
import { Spinner } from "@/components/ui/spinner";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { date, money } from "@/lib/format";
import { notifyError } from "@/lib/notify";
import { cn } from "cn";
import type { LedgerAccount, StatementColumns, StatementPreview } from "@/types/bank";
import { StatementFormat } from "@/types/bank";

const FIELDS = {
  date: "date_column",
  amount: "amount_column",
  credit: "credit_column",
  debit: "debit_column",
  paymentReference: "payment_reference_column",
  counterparty: "counterparty_column",
  counterpartyAccount: "counterparty_account_column",
  note: "note_column",
  externalId: "external_id_column",
} as const satisfies Record<string, keyof StatementColumns>;

interface StatementResult {
  imported: number;
  duplicates: number;
  paired: number;
  unpaired: number;
}

const columnsOf = (mapping: StatementColumns) =>
  Object.fromEntries(Object.entries(mapping).filter(([, v]) => v != null));

const firstError = (errors: Record<string, string>) => Object.values(errors)[0];

export function StatementImport({
  account,
  onClose,
}: {
  account: Pick<LedgerAccount, "id" | "name" | "currency">;
  onClose: () => void;
}) {
  const reference = usePaymentReference();
  const { t } = useTranslation("bank");
  const { t: tc } = useTranslation();
  const input = useRef<HTMLInputElement>(null);
  const [file, setFile] = useState<File | null>(null);
  const [previewMissing, setPreviewMissing] = useState(false);
  const [preview, setPreview] = useState<StatementPreview | null>(null);
  const [mapping, setMapping] = useState<StatementColumns>({});
  const [result, setResult] = useState<StatementResult | null>(null);
  const reading = useForm({});
  const importing = useForm({});
  const path = `/bank/accounts/${account.id}`;
  const csv = preview?.format === StatementFormat.Csv;
  const fail = (errors: Record<string, string>) =>
    notifyError(firstError(errors) ?? tc("errors.generic"));

  const pick = (f: File) => {
    setPreviewMissing(false);
    setFile(f);
    setResult(null);
    setPreview(null);
    reading.transform(() => ({ file: f }));
    reading.post(`${path}/statement-previews`, {
      forceFormData: true,
      preserveState: true,
      preserveScroll: true,
      onSuccess: (page) => {
        const p = page.flash.statementPreview;
        if (!p) {
          setPreviewMissing(true);
          return;
        }
        setPreview(p);
        setMapping(p.columns);
      },
      onError: fail,
    });
  };

  const submit = () => {
    if (!file) return;
    importing.transform(() => ({ file, ...(csv ? columnsOf(mapping) : {}) }));
    importing.post(`${path}/statements`, {
      forceFormData: true,
      preserveState: true,
      preserveScroll: true,
      onSuccess: (page) => {
        const params = page.flash.toast?.params;
        if (params) setResult(params as unknown as StatementResult);
      },
      onError: fail,
    });
  };

  const ready =
    !!preview &&
    (!csv ||
      (mapping.date_column != null &&
        (mapping.amount_column != null || mapping.credit_column != null)));
  return (
    <section aria-labelledby="statement-import" className="border-t">
      <div className={cn(inner, "py-6")}>
        <h2 id="statement-import" className="mb-2 text-xl">
          {t("import.title", { account: account.name })}
        </h2>
        <p className="mb-4 max-w-3xl text-muted-foreground">
          {t(reference.automatic ? "import.intro" : "reference.pairing")}
        </p>
        <FieldGroup className="max-w-3xl gap-4">
          <FormRow label={t("import.file")} htmlFor="statement">
            <Input
              ref={input}
              id="statement"
              type="file"
              accept=".gpc,.abo,.csv,.txt,.xml,.camt,.sta,.mt940,.940"
              hidden
              disabled={reading.processing || importing.processing}
              aria-label={t("import.file")}
              onChange={(e) => {
                const f = e.target.files?.[0];
                e.target.value = "";
                if (f) pick(f);
              }}
            />
            <Button
              variant="outline"
              disabled={reading.processing || importing.processing}
              onClick={() => input.current?.click()}
            >
              {reading.processing ? (
                <Spinner data-icon="inline-start" />
              ) : (
                <FileUpIcon data-icon="inline-start" />
              )}
              {t("import.choose")}
            </Button>
            {file && (
              <span className="max-w-full truncate text-sm font-semibold" title={file.name}>
                {file.name}
              </span>
            )}
          </FormRow>
          {file && previewMissing && (
            <Alert>
              <AlertDescription>{t("import.previewMissing")}</AlertDescription>
              <Button variant="outline" size="sm" onClick={() => pick(file)}>
                {tc("actions.retry")}
              </Button>
            </Alert>
          )}
          {preview && (
            <FormRow label="">
              <span className="text-sm text-muted-foreground">
                {t("import.detected", {
                  format:
                    preview.format === StatementFormat.Gpc
                      ? "ABO/GPC"
                      : preview.format.toUpperCase(),
                })}
                {" · "}
                {t("import.lineCount", { count: preview.line_count })}
              </span>
            </FormRow>
          )}
        </FieldGroup>
      </div>

      {csv && preview && (
        <section className={cn(inner, "border-t py-6")}>
          <h3 className="text-lg">{t("import.mapping")}</h3>
          <p className="mb-4 text-sm text-muted-foreground">{t("import.mappingHint")}</p>
          <FieldGroup className="max-w-3xl gap-3">
            {Object.entries(FIELDS).map(([field, column]) => (
              <FormRow
                key={field}
                label={
                  field === "paymentReference"
                    ? reference.label
                    : t(`import.fields.${field as keyof typeof FIELDS}`)
                }
                htmlFor={`map-${field}`}
              >
                <NativeSelect
                  id={`map-${field}`}
                  className="w-64"
                  value={mapping[column] ?? ""}
                  onChange={(e) =>
                    setMapping((m) => ({
                      ...m,
                      [column]: e.target.value === "" ? undefined : Number(e.target.value),
                    }))
                  }
                >
                  <NativeSelectOption value="">{t("import.none")}</NativeSelectOption>
                  {preview.headers.map((h, i) => (
                    <NativeSelectOption key={i} value={i}>
                      {h || `#${i + 1}`}
                    </NativeSelectOption>
                  ))}
                </NativeSelect>
              </FormRow>
            ))}
          </FieldGroup>
          <h3 className="mt-6 mb-2 text-sm tracking-wide uppercase">{t("import.preview")}</h3>
          <div className="overflow-x-auto">
            <Table>
              <TableHeader>
                <TableRow>
                  {preview.headers.map((h, i) => (
                    <TableHead key={i}>{h}</TableHead>
                  ))}
                </TableRow>
              </TableHeader>
              <TableBody>
                {preview.rows.slice(0, 5).map((row, i) => (
                  <TableRow key={i}>
                    {row.map((cell, j) => (
                      <TableCell key={j} className="whitespace-nowrap">
                        {cell}
                      </TableCell>
                    ))}
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          </div>
        </section>
      )}

      {preview && !csv && (
        <section className={cn(inner, "border-t py-6")}>
          <h3 className="mb-2 text-sm tracking-wide uppercase">{t("import.preview")}</h3>
          <Table>
            <TableBody>
              {preview.lines.map((l, i) => (
                <TableRow key={i}>
                  <TableCell>{date(l.paid_on)}</TableCell>
                  <TableCell className="text-right">{money(l.amount, account.currency)}</TableCell>
                  <TableCell>{l.payment_reference}</TableCell>
                  <TableCell>{l.counterparty}</TableCell>
                  <TableCell>{l.counterparty_account}</TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        </section>
      )}

      <div className={cn(inner, "flex flex-col items-start gap-4 border-t py-6")}>
        {result && (
          <Alert>
            <AlertDescription>
              {t("import.result", { ...result })}
              {result.unpaired > 0 && (
                <>
                  {" "}
                  <Link href="/bank/unpaired">{t("import.showUnpaired")}</Link>
                </>
              )}
            </AlertDescription>
          </Alert>
        )}
        <div className="flex gap-3">
          <Button
            variant="secondary"
            size="lg"
            disabled={!ready || !file || importing.processing}
            onClick={submit}
          >
            {importing.processing && <Spinner data-icon="inline-start" />}
            {t("import.submit")}
          </Button>
          <Button variant="outline" size="lg" onClick={onClose}>
            {t("import.cancel")}
          </Button>
        </div>
      </div>
    </section>
  );
}
