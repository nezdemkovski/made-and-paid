import { useState } from "react";
import { Link, router } from "@inertiajs/react";
import { Trans, useTranslation } from "react-i18next";

import { ButtonAnchor, ButtonLink } from "@/components/common/button-link";
import { inner, PageHeader, Panel } from "@/components/layout/page";
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Dialog, DialogContent, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { FilingProfileForm } from "@/features/vat-filings/components/filing-profile-form";
import { YearPager } from "@/features/reports/components/report-toolbar";
import { Section } from "@/types/shared";
import { useAccess, useLocalCurrency } from "@/features/navigation/lib/shell-props";
import { money, monthName } from "@/lib/format";
import { VatDocumentKind } from "@/types/vat";
import type {
  TaxpayerType,
  VatFileKind,
  VatFilingProfile,
  VatPeriodIssue,
  VatPeriodSummary,
  VatYear,
} from "@/types/vat";

interface Props {
  vatYear: VatYear;
  profile: VatFilingProfile;
  taxpayerTypes: TaxpayerType[];
}

const Report = {
  VatReturn: "vatReturn",
  ControlStatement: "controlStatement",
  Recapitulative: "recapitulative",
  Oss: "oss",
  Overview: "overview",
} as const;
type Report = (typeof Report)[keyof typeof Report];

const FILE_OF: Record<Exclude<Report, "oss">, VatFileKind | "overview"> = {
  [Report.VatReturn]: "vat-return",
  [Report.ControlStatement]: "control-statement",
  [Report.Recapitulative]: "recapitulative-statement",
  [Report.Overview]: "overview",
};

const visitYear = (year: number) => router.get("/vat-statements", { year }, { replace: true });

const fileUrl = (year: number, kind: string, code: string) =>
  `/vat-statements/${year}/${kind}?period=${encodeURIComponent(code)}`;

export default function Index({ vatYear: data, profile, taxpayerTypes }: Props) {
  const { t } = useTranslation("vat");
  const year = data.year;
  const canEdit = useAccess().writes(Section.Settings);
  const [editing, setEditing] = useState(false);
  const missing = !data.has_vat_no
    ? t("profile.missingVat")
    : !profile.tax_office
      ? t("profile.missing")
      : null;
  const edit = canEdit && (
    <Button variant="outline" size="sm" onClick={() => setEditing(true)}>
      {t("profile.edit")}
    </Button>
  );
  const requirement = missing && (
    <div className="flex flex-wrap items-center justify-center gap-2 text-sm">
      <span>{missing}</span>
      {canEdit &&
        (!data.has_vat_no ? (
          <ButtonLink variant="outline" size="sm" href="/settings/company">
            {t("profile.billing")}
          </ButtonLink>
        ) : (
          edit
        ))}
    </div>
  );

  return (
    <Panel>
      <PageHeader title={t("title", { year })} />
      <div className={inner}>
        <div className="mb-4 grid gap-4 rounded-md bg-surface p-4 md:mt-4 md:p-6 lg:grid-cols-2 lg:gap-8">
          <section>
            <h2 className="mb-2 text-lg font-bold">{t("howTitle")}</h2>
            <p>{t("howText")}</p>
          </section>
          <section>
            <h2 className="mb-2 text-lg font-bold text-destructive">{t("warningTitle")}</h2>
            <p>
              <Trans t={t} i18nKey="warningText" components={{ strong: <strong /> }} />
            </p>
          </section>
        </div>
        <div className="mb-4 flex flex-wrap items-center gap-3 text-sm md:mb-6">
          <ProfileSummary profile={profile} />
          {edit}
          {missing && <span className="w-full text-warning">{missing}</span>}
        </div>
        <Dialog open={editing} onOpenChange={setEditing}>
          <DialogContent className="sm:max-w-2xl">
            <DialogHeader>
              <DialogTitle>{t("profile.title")}</DialogTitle>
            </DialogHeader>
            <FilingProfileForm
              profile={profile}
              taxpayerTypes={taxpayerTypes}
              onSaved={() => setEditing(false)}
            />
          </DialogContent>
        </Dialog>
        <div className="mb-4 flex justify-center md:mb-6 md:justify-start">
          <YearPager year={year} onChange={visitYear} />
        </div>
        {[1, 2, 3, 4].map((q) => (
          <section key={q} className="mb-4 md:mb-6" aria-labelledby={`q-${q}`}>
            <h2 id={`q-${q}`} className="mb-2 text-center text-2xl md:pl-2 md:text-left">
              {t("quarter", { quarter: q, year })}
            </h2>
            <div className="mb-6">
              {data.periods
                .filter((p) => (p.quarter ?? Math.ceil((p.month ?? 1) / 3)) === q)
                .map((p) => (
                  <PeriodRow key={p.code} year={year} period={p} requirement={requirement} />
                ))}
            </div>
          </section>
        ))}
      </div>
    </Panel>
  );
}

interface PeriodProps {
  year: number;
  period: VatPeriodSummary;
  requirement: React.ReactNode;
}

function PeriodRow({ year, period: p, requirement }: PeriodProps) {
  const { t } = useTranslation("vat");
  const [open, setOpen] = useState<Report | null>(null);
  const label = p.month ? monthName(p.month) : t("wholeQuarter");
  const reports = Object.values(Report).filter((r) => r !== Report.Oss || p.quarter);
  return (
    <div className="border-b last:border-b-0">
      <div className="items-baseline justify-between md:flex">
        <h3 className="pt-2 text-center text-lg md:w-24 md:pt-0 md:pl-2 md:text-left lg:w-auto">
          {label}
        </h3>
        <nav
          aria-label={t("filesLabel", { period: `${label} ${year}` })}
          className="my-2 flex flex-wrap justify-center gap-1 md:justify-end"
        >
          {reports.map((r) => (
            <Button
              key={r}
              variant="outline"
              size="sm"
              aria-expanded={open === r}
              aria-controls={`report-area-${p.code}`}
              onClick={() => setOpen(r)}
            >
              {t(`files.${r}`)}
            </Button>
          ))}
        </nav>
      </div>
      {p.issues.map((issue) => (
        <FilingIssue key={issue.code} issue={issue} />
      ))}
      {open && (
        <div
          id={`report-area-${p.code}`}
          role="region"
          aria-label={`${t(`files.${open}`)} – ${label} ${year}`}
          className="border-t bg-surface py-3 md:p-3"
        >
          <ReportArea report={open} year={year} period={p} requirement={requirement} />
        </div>
      )}
    </div>
  );
}

const DOCUMENT_PATH: Record<VatDocumentKind, string> = {
  [VatDocumentKind.Issued]: "/invoices",
  [VatDocumentKind.Received]: "/expenses",
};

function FilingIssue({ issue }: { issue: VatPeriodIssue }) {
  const { t } = useTranslation("vat");
  const message = t(`issues.${issue.code}`, { count: issue.count });
  if (!issue.documents.length) return <p className="px-2 pb-2 text-sm text-warning">{message}</p>;
  return (
    <details className="px-2 pb-2 text-sm">
      <summary className="cursor-pointer text-warning">{message}</summary>
      <ul className="mt-2 flex max-h-40 flex-wrap gap-3 overflow-auto">
        {issue.documents.map((document) => (
          <li key={`${document.kind}-${document.id}`}>
            <Link
              href={`${DOCUMENT_PATH[document.kind]}/${document.id}`}
              className="font-semibold break-all hover:link-mark"
            >
              {document.number || `#${document.id}`}
            </Link>
          </li>
        ))}
      </ul>
    </details>
  );
}

function ReportArea({ report, year, period: p, requirement }: PeriodProps & { report: Report }) {
  const { t } = useTranslation("vat");
  if (report === Report.Oss)
    return (
      <Alert>
        <AlertTitle>{t("ossUnavailable")}</AlertTitle>
        <AlertDescription>{t("ossCoverage")}</AlertDescription>
      </Alert>
    );
  if (report === Report.Recapitulative && !p.has_recapitulative)
    return <p className="px-2 text-center">{t("noRecapitulative")}</p>;
  return (
    <>
      <div className="px-2 text-center">
        {requirement && report !== Report.Overview ? (
          requirement
        ) : (
          <ButtonAnchor
            variant="secondary"
            className="w-full md:w-auto"
            href={fileUrl(year, FILE_OF[report], p.code)}
            download
          >
            {t(`download.${report}`)}
          </ButtonAnchor>
        )}
      </div>
      {report === Report.VatReturn && <ReturnSummary period={p} />}
    </>
  );
}

function ReturnSummary({ period: p }: { period: VatPeriodSummary }) {
  const localCurrency = useLocalCurrency();
  const { t } = useTranslation("vat");
  const rows = [
    { line: 62, label: t("summary.outputVat"), amount: p.output_vat },
    { line: 63, label: t("summary.deduction"), amount: p.deduction },
    { line: 64, label: t("summary.ownTax"), amount: p.own_tax },
    { line: 65, label: t("summary.excess"), amount: p.excess_deduction },
  ];
  return (
    <table className="mt-3 w-full text-sm [&_tr:nth-child(odd)]:bg-muted/50">
      <tbody>
        <tr>
          <th className="px-2 py-1 text-left font-normal">
            {t("summary.eu")}{" "}
            {!p.has_recapitulative && (
              <span className="inline-block text-xs text-muted-foreground md:text-sm">
                {t("summary.euNoRecapitulative")}
              </span>
            )}
          </th>
          <td className="px-2 py-1 text-right whitespace-nowrap" data-row={21}>
            {money(p.eu_services, localCurrency)}
          </td>
        </tr>
        {rows.map((r) => (
          <tr key={r.line}>
            <th className="px-2 py-1 text-left font-normal">{r.label}</th>
            <td className="px-2 py-1 text-right whitespace-nowrap" data-row={r.line}>
              {money(r.amount, localCurrency)}
            </td>
          </tr>
        ))}
      </tbody>
    </table>
  );
}

function ProfileSummary({ profile }: { profile: VatFilingProfile }) {
  const { t } = useTranslation("vat");
  const empty = t("profile.empty");
  return (
    <>
      <span className="font-bold">{t("profile.title")}:</span>
      <span>
        {t("profile.summary", {
          office: profile.tax_office ?? empty,
          branch: profile.tax_office_branch ?? empty,
          nace: profile.activity_code ?? empty,
          type: t(`profile.${profile.effective_taxpayer_type}`),
        })}
      </span>
    </>
  );
}
