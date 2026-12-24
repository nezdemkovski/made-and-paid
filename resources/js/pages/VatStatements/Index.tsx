import { useState } from "react";
import { Link, router } from "@inertiajs/react";
import { Trans, useTranslation } from "react-i18next";

import { ButtonAnchor, ButtonLink } from "@/components/common/button-link";
import { inner, PageHeader, Panel } from "@/components/layout/page";
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Checkbox } from "@/components/ui/checkbox";
import { Dialog, DialogContent, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { VATSupplement } from "@/features/vat-filings/components/vat-supplement";
import { VATSettlement } from "@/features/vat-filings/components/vat-settlement";
import { TravellerRefunds } from "@/features/vat-filings/components/traveller-refunds";
import { FilingProfileForm } from "@/features/vat-filings/components/filing-profile-form";
import { YearPager } from "@/features/reports/components/report-toolbar";
import { Section } from "@/types/shared";
import { useAccess, useLocalCurrency } from "@/features/navigation/lib/shell-props";
import { money, monthName } from "@/lib/format";
import { VatDocumentKind, VatFileKind } from "@/types/vat";
import type {
  TaxpayerType,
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

const FILE_OF = {
  [Report.VatReturn]: VatFileKind.VatReturn,
  [Report.ControlStatement]: VatFileKind.ControlStatement,
  [Report.Recapitulative]: VatFileKind.RecapitulativeStatement,
  [Report.Overview]: "overview",
} as const;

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
          <ReportArea
            key={`${year}-${p.code}-${open}`}
            report={open}
            year={year}
            period={p}
            requirement={requirement}
          />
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
  const [confirmed, setConfirmed] = useState(false);
  const currency = useLocalCurrency();
  const quarterly = !!p.quarter && report !== Report.Overview;
  if (report === Report.Oss)
    return (
      <Alert>
        <AlertTitle>{t("ossUnavailable")}</AlertTitle>
        <AlertDescription>{t("ossCoverage")}</AlertDescription>
      </Alert>
    );
  if (
    report === Report.Recapitulative &&
    !p.has_recapitulative &&
    p.restrictions[FILE_OF[report]] !== "mixedTreatments"
  )
    return <p className="px-2 text-center">{t("noRecapitulative")}</p>;
  const returnRestriction = p.restrictions[FILE_OF[Report.VatReturn]];
  const mixedConflict =
    returnRestriction === "mixedCoefficients" || returnRestriction === "mixedTreatments";
  const restriction =
    report === Report.Overview
      ? mixedConflict
        ? returnRestriction
        : undefined
      : p.restrictions[FILE_OF[report]];
  return (
    <>
      <div className="px-2 text-center">
        {restriction ? (
          <p>{t(`restrictions.${restriction}`)}</p>
        ) : requirement && report !== Report.Overview ? (
          requirement
        ) : (
          <>
            {quarterly && (
              <label className="mx-auto mb-3 flex max-w-lg items-center gap-2 text-left text-sm">
                <Checkbox checked={confirmed} onCheckedChange={setConfirmed} />
                {t("quarterConfirmation", { quarter: p.quarter, year })}
              </label>
            )}
            {(!quarterly || confirmed) && (
              <ButtonAnchor
                variant="secondary"
                className="w-full md:w-auto"
                href={
                  fileUrl(year, FILE_OF[report], p.code) +
                  (quarterly ? "&quarterly_confirmed=true" : "")
                }
                download
              >
                {t(`download.${report}`)}
              </ButtonAnchor>
            )}{" "}
          </>
        )}
      </div>
      {report === Report.Recapitulative && !restriction && !!p.recap_reviews?.length && (
        <Alert>
          <AlertTitle>{t("reviewRecap")}</AlertTitle>
          <AlertDescription>
            <ul>
              {p.recap_reviews.map((r) => (
                <li key={r.row}>
                  {t("reviewRecapRow", {
                    row: r.row,
                    code: r.code,
                    supplies: r.count,
                    amount: money(r.value, currency),
                  })}
                  {r.missing_notification && <> {t("missingNotification")}</>}
                </li>
              ))}
            </ul>
          </AlertDescription>
        </Alert>
      )}
      {report === Report.VatReturn && !mixedConflict && (
        <>
          {p.review_adjustment_only && (
            <Alert>
              <AlertDescription>{t("reviewAdjustmentOnly")}</AlertDescription>
            </Alert>
          )}
          {p.review_empty_return && (
            <Alert>
              <AlertDescription>{t("reviewEmptyReturn")}</AlertDescription>
            </Alert>
          )}
          {p.review_negative_tie && (
            <Alert>
              <AlertDescription>{t("reviewNegativeTie")}</AlertDescription>
            </Alert>
          )}
          <ReturnSummary period={p} />
          <VATSupplement
            key={JSON.stringify(["supplement", p.year, p.code, p.supplement])}
            period={p}
          />
          <VATSettlement
            key={JSON.stringify(["settlement", p.year, p.code, p.settlement])}
            period={p}
          />
          <TravellerRefunds key={`${p.year}-${p.code}-${p.traveller_refunds}`} period={p} />
        </>
      )}
    </>
  );
}

function ReturnSummary({ period: p }: { period: VatPeriodSummary }) {
  const localCurrency = useLocalCurrency();
  const { t } = useTranslation("vat");
  const rows = [
    ...(p.settlement
      ? [{ line: 53, label: t("settlement.label"), amount: p.settlement_change }]
      : []),
    { line: 61, label: t("refunds.label"), amount: p.refund_line },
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
