import { Link, router } from "@inertiajs/react";
import { useTranslation } from "react-i18next";
import { ButtonAnchor } from "@/components/common/button-link";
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
import { money, monthName } from "@/lib/format";
import { useToday } from "@/features/navigation/lib/shell-props";

type Period = { year: number; month: number; months: number; cash: boolean };
type Line = { box: string; tax_box?: string; base: string; tax: string };
type VAT = {
  lines: Line[];
  balance: string;
  zm: { vat_id: string; kind: string; base: string }[];
  sources: (Line & {
    id: number;
    number: string;
    line: number;
    lines?: number[];
    date: string;
    kind: "invoice" | "expense";
  })[];
  issues: (
    | "review_purchase"
    | "review_supply"
    | "review_period"
    | "review_vat_id"
    | "review_receipts"
  )[];
};
const path = "/reports/accounting";
const months = Array.from({ length: 12 }, (_, i) => i + 1);
const charts = ["SKR03", "SKR04"] as const;
function Year() {
  const { t } = useTranslation("reports");
  return (
    <label>
      {t("accounting.year")}
      <NativeSelect name="year" defaultValue="2026">
        {[2026, 2025].map((y) => (
          <NativeSelectOption key={y}>{y}</NativeSelectOption>
        ))}
      </NativeSelect>
    </label>
  );
}

function Worksheet({ period: p, vat: v }: { period: Period; vat: VAT }) {
  const { t } = useTranslation("reports");
  const today = useToday();
  const choices = months.filter(
    (m) => `${p.year}-${String(m).padStart(2, "0")}` <= today.slice(0, 7),
  );
  const params = { year: p.year, month: p.month, months: p.months, cash: String(p.cash) };
  const query = new URLSearchParams(Object.entries(params).map(([k, val]) => [k, String(val)]));
  return (
    <Panel className="grid gap-5 p-5">
      <h2 className="text-xl">UStVA · ZM · {p.year}</h2>
      <div className="flex flex-wrap items-end gap-3">
        <label>
          {t("period.label")}
          <NativeSelect
            value={`${p.month}-${p.months}`}
            onChange={(e) => {
              const [month, length] = e.target.value.split("-");
              router.get(path, { ...params, month, months: length }, { preserveScroll: true });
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
        <label>
          {t("basis.label")}
          <NativeSelect
            value={String(p.cash)}
            onChange={(e) =>
              router.get(path, { ...params, cash: e.target.value }, { preserveScroll: true })
            }
          >
            <NativeSelectOption value="false">Sollversteuerung</NativeSelectOption>
            <NativeSelectOption value="true">Istversteuerung</NativeSelectOption>
          </NativeSelect>
        </label>
        <ButtonAnchor href={path + "/vat?" + query.toString()}>
          {" "}
          {t("accounting.worksheet")}
        </ButtonAnchor>
      </div>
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
            <TableHead>Kennzahl</TableHead>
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
      <h3>Zusammenfassende Meldung</h3>
      {v.zm?.length ? (
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>USt-IdNr.</TableHead>
              <TableHead>{t("accounting.kind")}</TableHead>
              <TableHead>{t("accounting.base")}</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {v.zm.map((row) => (
              <TableRow key={row.vat_id + row.kind}>
                <TableCell>{row.vat_id}</TableCell>
                <TableCell>{row.kind}</TableCell>
                <TableCell>{money(row.base, "EUR")}</TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      ) : (
        <p>{t("accounting.empty")}</p>
      )}
      <details>
        <summary className="cursor-pointer font-semibold">
          {t("accounting.sources")} ({v.sources?.length ?? 0})
        </summary>
        <Table>
          <TableHeader>
            <TableRow>
              {[
                t("accounting.document"),
                t("accounting.date"),
                "Kennzahl",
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
                  <Link
                    className="underline"
                    href={`/${row.kind === "invoice" ? "invoices" : "expenses"}/${row.id}`}
                  >
                    {row.number || row.id}
                    {row.lines?.length
                      ? " · " + row.lines.join(", ")
                      : row.line > 0 && " · " + row.line}
                  </Link>
                </TableCell>
                <TableCell>{row.date}</TableCell>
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
  annualTurnover,
}: {
  vat?: VAT;
  period?: Period;
  annualTurnover?: AnnualProgress;
}) {
  const { t } = useTranslation("reports");
  const today = useToday();
  return (
    <>
      <PageHeader title={t("accounting.title")} parentHref="/reports" />
      <div className="grid gap-5">
        {annualTurnover && <AnnualTurnover progress={annualTurnover} />}
        {vat && period && <Worksheet period={period} vat={vat} />}
        <Panel className="grid gap-4 p-5">
          <h2 className="text-xl">DATEV · EXTF</h2>
          <p>{t("accounting.file")}</p>
          <form action={path + "/datev"} className="flex flex-wrap items-end gap-4">
            <Year />
            <label>
              {t("period.label")}
              <NativeSelect name="month" defaultValue={Number(today.slice(5, 7))}>
                {months.map((m) => (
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
              Beraternummer
              <Input
                name="advisor"
                inputMode="numeric"
                pattern="(?!1000$)[1-9][0-9]{3,6}"
                required
              />
            </label>
            <label>
              Mandantennummer
              <Input name="client" inputMode="numeric" pattern="[1-9][0-9]{0,4}" required />
            </label>
            <Button type="submit">{t("accounting.download")}</Button>
          </form>
        </Panel>
        <Panel className="grid gap-4 p-5">
          <h2 className="text-xl">Anlage EÜR</h2>
          <p>{t("accounting.eur")}</p>
          <details>
            <summary className="cursor-pointer font-semibold">{t("accounting.tags")}</summary>
            <p className="mt-2">{t("accounting.mapping")}</p>
          </details>
          <form action={path + "/eur"} className="flex flex-wrap items-end gap-4">
            <Year />
            <Button type="submit">{t("accounting.download")}</Button>
          </form>
        </Panel>
      </div>
    </>
  );
}
