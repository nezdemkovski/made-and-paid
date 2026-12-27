import { useState, type ReactNode, type SubmitEvent } from "react";
import { useShellProps } from "@/features/navigation/lib/shell-props";
import { ReportEntryKind } from "@/types/reports";
import { AccountingReport, type Problem } from "@/types/shared";
import { saveAttachment } from "@/lib/save-attachment";
import { languageHeader } from "@/i18n";
import { Link, router } from "@inertiajs/react";
import { useTranslation } from "react-i18next";
import { notifyError } from "@/lib/notify";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { NativeSelect, NativeSelectOption } from "@/components/ui/native-select";
import { PageHeader, Panel } from "@/components/layout/page";
import {
  Table,
  TableHeader,
  TableHead,
  TableBody,
  TableRow,
  TableCell,
} from "@/components/ui/table";
import {
  AnnualTurnover,
  type AnnualProgress,
} from "@/features/vat-threshold/components/annual-progress";
import { date, money, monthName } from "@/lib/format";
import { useToday } from "@/features/navigation/lib/shell-props";

type Period = { year: number; month: number; months: number; cash: boolean };
type ExportYear = { year: number; form: boolean };
type Line = { box: string; tax_box?: string; base: string; tax: string };
const StatementKind = { Goods: "L", Service: "S" } as const;
const ReviewIssue = {
  Status: "review_status",
  Rate: "review_rate",
  Purchase: "review_purchase",
  Supply: "review_supply",
  Period: "review_period",
  VatId: "review_vat_id",
  Receipts: "review_receipts",
} as const;
type VAT = {
  lines: Line[];
  balance: string;
  zm: { vat_id: string; kind: (typeof StatementKind)[keyof typeof StatementKind]; base: string }[];
  sources: (Line & {
    id: number;
    number: string;
    line: number;
    lines?: number[];
    date: string;
    kind: ReportEntryKind;
  })[];
  issues: (typeof ReviewIssue)[keyof typeof ReviewIssue][];
};
const path = "/reports/accounting";
const months = Array.from({ length: 12 }, (_, i) => i + 1);
const charts = ["SKR03", "SKR04"] as const;
const sourceHref = (kind: ReportEntryKind, id: number) =>
  `/${kind === ReportEntryKind.Invoice ? "invoices" : "expenses"}/${id}`;

type ExportError = Problem & { kind?: ReportEntryKind; id?: number };

function ExportForm({
  action,
  children,
  query,
  pending,
}: {
  action: string;
  children: ReactNode;
  query?: URLSearchParams;
  pending?: boolean;
}) {
  const { t } = useTranslation("reports");
  const { t: tc } = useTranslation();
  const { account } = useShellProps();
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<ExportError>();
  async function submit(event: SubmitEvent<HTMLFormElement>) {
    event.preventDefault();
    if (busy || pending || !account) return;
    const params = new URLSearchParams(query);
    new FormData(event.currentTarget).forEach((value, key) => params.set(key, String(value)));
    setBusy(true);
    setError(undefined);
    try {
      const response = await fetch(action + "?" + params, {
        headers: {
          Accept: "application/json",
          "X-Account-ID": String(account.id),
          ...languageHeader(),
        },
        signal: AbortSignal.timeout(120000),
      });
      if (response.ok && response.headers.get("Content-Disposition")?.includes("attachment")) {
        await saveAttachment(response, query ? "UStVA.json" : "export.zip");
        return;
      }
      const problem: ExportError = await response.json();
      if (!problem.code) throw new Error();
      setError(problem);
    } catch {
      setError({ code: "generic", message: tc("errors.generic") });
    } finally {
      setBusy(false);
    }
  }
  return (
    <form
      action={action}
      onSubmit={submit}
      onChange={(event) => {
        setError(undefined);
        if (event.target instanceof HTMLInputElement) event.target.removeAttribute("aria-invalid");
      }}
      onInvalid={(event) => {
        event.preventDefault();
        const field = event.target;
        if (!(field instanceof HTMLInputElement)) return;
        field.setAttribute("aria-invalid", "true");
        if (event.currentTarget.querySelector(":invalid:not(fieldset)") !== field) return;
        field.focus();
        notifyError(
          field.name === "advisor" ? t("accounting.advisorFormat") : t("accounting.clientFormat"),
        );
      }}
    >
      <fieldset
        aria-busy={busy || pending}
        disabled={busy || pending}
        className="flex min-w-0 flex-wrap items-end gap-4 [&>label]:max-w-full"
      >
        {children}
        <Button type="submit" className="h-auto min-h-10 max-w-full whitespace-normal">
          {busy
            ? t("accounting.preparing")
            : query
              ? t("accounting.worksheet")
              : t("accounting.download")}
        </Button>
      </fieldset>
      {pending && <p role="status">{t("accounting.updating")}</p>}
      {error && (
        <p role="alert" className="w-full font-semibold text-destructive">
          {error.message}{" "}
          {error.kind && error.id && (
            <Link className="underline" href={sourceHref(error.kind, error.id)}>
              {t("accounting.openDocument")}
            </Link>
          )}
        </p>
      )}
    </form>
  );
}

function availableMonths(year: number, today: string) {
  return months.filter((m) => `${year}-${String(m).padStart(2, "0")}` <= today.slice(0, 7));
}

function Year({ years, onChange }: { years: number[]; onChange?: (year: number) => void }) {
  const { t } = useTranslation("reports");
  return (
    <label>
      {t("accounting.year")}
      <NativeSelect
        name="year"
        defaultValue={years[0]}
        onChange={(event) => onChange?.(Number(event.target.value))}
      >
        {years.map((y) => (
          <NativeSelectOption key={y}>{y}</NativeSelectOption>
        ))}
      </NativeSelect>
    </label>
  );
}

function Worksheet({
  period: p,
  vat: v,
  payer,
  years,
}: {
  period: Period;
  vat: VAT;
  payer: boolean;
  years: number[];
}) {
  const { t } = useTranslation("reports");
  const today = useToday();
  const choices = availableMonths(p.year, today);
  const [pending, setPending] = useState(false);
  const params = { year: p.year, month: p.month, months: p.months, cash: String(p.cash) };
  const query = new URLSearchParams(Object.entries(params).map(([k, val]) => [k, String(val)]));
  function refresh(changes: Record<string, string>) {
    setPending(true);
    router.get(
      path,
      { ...params, ...changes },
      {
        preserveScroll: true,
        preserveState: true,
        onFinish: () => setPending(false),
      },
    );
  }
  return (
    <Panel className="grid min-w-0 grid-cols-1 gap-5 p-5">
      <h2 className="text-xl">
        {payer ? t("accounting.worksheetTitle") : t("accounting.purchasesTitle")} · {p.year}
      </h2>
      {!payer && <p>{t("accounting.selfAssessment")}</p>}
      <ExportForm action={path + "/vat"} query={query} pending={pending}>
        <label>
          {t("accounting.year")}
          <NativeSelect
            value={p.year}
            onChange={(e) => {
              const year = Number(e.target.value);
              const last = availableMonths(year, today).at(-1) ?? 1;
              const month = p.months === 3 ? last - ((last - 1) % 3) : last;
              refresh({ year: String(year), month: String(month) });
            }}
          >
            {years.map((y) => (
              <NativeSelectOption key={y}>{y}</NativeSelectOption>
            ))}
          </NativeSelect>
        </label>
        <label>
          {t("period.label")}
          <NativeSelect
            value={`${p.month}-${p.months}`}
            onChange={(e) => {
              const [month, length] = e.target.value.split("-");
              refresh({ month, months: length });
            }}
          >
            {choices.map((m) => (
              <NativeSelectOption value={m + "-1"} key={m}>
                {monthName(m)}
              </NativeSelectOption>
            ))}
            {choices
              .filter((m) => [1, 4, 7, 10].includes(m))
              .map((m, i) => (
                <NativeSelectOption value={m + "-3"} key={m + "-3"}>
                  Q{i + 1}
                </NativeSelectOption>
              ))}
          </NativeSelect>
        </label>
        {payer && (
          <label>
            {t("basis.label")}
            <NativeSelect
              value={String(p.cash)}
              onChange={(e) => refresh({ cash: e.target.value })}
            >
              <NativeSelectOption value="false">{t("accounting.accrual")}</NativeSelectOption>
              <NativeSelectOption value="true">{t("accounting.cash")}</NativeSelectOption>
            </NativeSelect>
          </label>
        )}
      </ExportForm>
      <p>{t("accounting.draft")}</p>
      {v.issues?.map((issue) => (
        <p className="font-semibold text-destructive" key={issue}>
          {t(`accounting.${issue}`)}
        </p>
      ))}
      {!v.sources?.length && <p>{t("accounting.empty")}</p>}
      <Table>
        <TableHeader>
          <TableRow>
            <TableHead>{t("accounting.box")}</TableHead>
            <TableHead>{t("accounting.base")}</TableHead>
            <TableHead>{t("accounting.tax")}</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          {v.lines?.map((row) => (
            <TableRow key={row.box}>
              <TableCell>{row.tax_box ? row.box + " / " + row.tax_box : row.box}</TableCell>
              <TableCell>{money(row.base, "EUR")}</TableCell>
              <TableCell>{money(row.tax, "EUR")}</TableCell>
            </TableRow>
          ))}
        </TableBody>
      </Table>
      <p className="text-xl font-bold">
        {t("accounting.balance")} · {money(v.balance, "EUR")}
      </p>
      {payer && (
        <>
          <h3>{t("accounting.statement")}</h3>
          {v.zm?.length ? (
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>{t("accounting.vatId")}</TableHead>
                  <TableHead>{t("accounting.kind")}</TableHead>
                  <TableHead>{t("accounting.base")}</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {v.zm.map((row) => (
                  <TableRow key={row.vat_id + row.kind}>
                    <TableCell>{row.vat_id}</TableCell>
                    <TableCell>
                      {row.kind === StatementKind.Goods
                        ? t("accounting.goods")
                        : t("accounting.services")}
                    </TableCell>
                    <TableCell>{money(row.base, "EUR")}</TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          ) : (
            <p>{t("accounting.empty")}</p>
          )}
        </>
      )}
      <details className="min-w-0">
        <summary className="cursor-pointer font-semibold">
          {t("accounting.sources")} ({v.sources?.length ?? 0})
        </summary>
        <Table>
          <TableHeader>
            <TableRow>
              {[
                t("accounting.document"),
                t("accounting.date"),
                t("accounting.box"),
                t("accounting.base"),
                t("accounting.tax"),
              ].map((label) => (
                <TableHead key={label}>{label}</TableHead>
              ))}
            </TableRow>
          </TableHeader>
          <TableBody>
            {v.sources?.map((row, i) => (
              <TableRow key={i}>
                <TableCell>
                  <Link className="underline" href={sourceHref(row.kind, row.id)}>
                    {row.number || row.id}
                    {row.lines?.length
                      ? " · " + row.lines.join(", ")
                      : row.line > 0 && " · " + row.line}
                  </Link>
                </TableCell>
                <TableCell>{date(row.date)}</TableCell>
                <TableCell>
                  {row.tax_box ? row.box + " / " + row.tax_box : row.box || "—"}
                </TableCell>
                <TableCell>{money(row.base, "EUR")}</TableCell>
                <TableCell>{money(row.tax, "EUR")}</TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      </details>
    </Panel>
  );
}
export default function Accounting({
  vat,
  period,
  vatYears,
  exportYears,
  annualTurnover,
  payer,
}: {
  vat?: VAT;
  period?: Period;
  vatYears?: number[];
  exportYears: ExportYear[];
  annualTurnover?: AnnualProgress;
  payer: boolean;
}) {
  const { t } = useTranslation("reports");
  const today = useToday();
  const years = exportYears.map((e) => e.year);
  const [year, setYear] = useState(years[0]);
  const [eurYear, setEurYear] = useState(years[0]);
  const reports = useShellProps().account?.capabilities.accountingReports;
  return (
    <>
      <PageHeader title={t("accounting.title")} parentHref="/reports" />
      <div className="grid grid-cols-1 gap-5 wrap-anywhere">
        {annualTurnover && <AnnualTurnover progress={annualTurnover} />}
        {vat && period && vatYears && (
          <Worksheet period={period} vat={vat} payer={payer} years={vatYears} />
        )}
        {reports?.includes(AccountingReport.DATEV) && (
          <Panel className="grid min-w-0 grid-cols-1 gap-4 p-5">
            <h2 className="text-xl">{t("accounting.datevTitle")}</h2>
            <p>{t("accounting.file")}</p>
            <ExportForm action={path + "/datev"}>
              <Year years={years} onChange={setYear} />
              <label>
                {t("period.label")}
                <NativeSelect
                  name="month"
                  key={year}
                  defaultValue={availableMonths(year, today).at(-1)}
                >
                  {availableMonths(year, today).map((m) => (
                    <NativeSelectOption value={m} key={m}>
                      {monthName(m)}
                    </NativeSelectOption>
                  ))}
                </NativeSelect>
              </label>
              <label>
                {t("accounting.chart")}
                <NativeSelect name="chart">
                  {charts.map((c) => (
                    <NativeSelectOption key={c}>{c}</NativeSelectOption>
                  ))}
                </NativeSelect>
              </label>
              <label>
                {t("accounting.advisor")}
                <Input
                  name="advisor"
                  inputMode="numeric"
                  pattern="(?!1000$)[1-9][0-9]{3,6}"
                  required
                />
              </label>
              <label>
                {t("accounting.client")}
                <Input name="client" inputMode="numeric" pattern="[1-9][0-9]{0,4}" required />
              </label>
            </ExportForm>
          </Panel>
        )}
        {reports?.includes(AccountingReport.GermanCashLedger) && (
          <Panel className="grid min-w-0 grid-cols-1 gap-4 p-5">
            <h2 className="text-xl">{t("accounting.eurTitle")}</h2>
            <p>{t("accounting.eur")}</p>
            <details>
              <summary className="cursor-pointer font-semibold">{t("accounting.tags")}</summary>
              <p className="mt-2">{t("accounting.mapping")}</p>
            </details>
            <ExportForm action={path + "/eur"}>
              <Year years={years} onChange={setEurYear} />
            </ExportForm>
            {exportYears.some((e) => e.year === eurYear && !e.form) && (
              <p role="status">{t("accounting.eurPending", { year: eurYear })}</p>
            )}
          </Panel>
        )}
      </div>
    </>
  );
}
