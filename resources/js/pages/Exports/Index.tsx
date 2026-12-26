import { Section } from "@/types/shared";
import { CountryFeature } from "@/types/shared";
import { useCompanyClock } from "@/features/navigation/lib/use-company-clock";
import { ExportKind, ExportStatus } from "@/types/exports";
import { Link } from "@inertiajs/react";
import {
  ArrowDownToLineIcon,
  ArrowUpRightIcon,
  BoxIcon,
  ClipboardCheckIcon,
  ContactRoundIcon,
  FileTextIcon,
  LandmarkIcon,
  ReceiptIcon,
  RepeatIcon,
  Repeat2Icon,
  UserIcon,
} from "@/components/icons";
import { Trans, useTranslation } from "react-i18next";

import { EmptyNotice } from "@/components/common/empty-notice";
import { Cat } from "@/components/layout/cats";
import { inner, PageHeader, Panel } from "@/components/layout/page";
import { Badge } from "@/components/ui/badge";
import { Tooltip, TooltipContent, TooltipTrigger } from "@/components/ui/tooltip";
import { exportDownloadUrl } from "@/features/exports/lib/exports";
import { useAccess, useShellProps } from "@/features/navigation/lib/shell-props";
import { fileSize } from "@/lib/format";
import { useCatchUp } from "@/lib/live";
import { cn } from "cn";
import type { ExportView } from "@/types/exports";

interface Props {
  exports: ExportView[];
  invoiceBundles?: boolean;
}

export default function Index({ exports, invoiceBundles = false }: Props) {
  const { t } = useTranslation("exports");
  const { relativeDateTime } = useCompanyClock();
  const { account } = useShellProps();
  const { owner, supports, sees } = useAccess();
  const vatFilings = supports(CountryFeature.VatFilings);
  const accounting =
    supports(CountryFeature.AccountingReports) && sees(Section.Invoices) && sees(Section.Expenses);
  const options = [
    ...(account && owner && supports(CountryFeature.DocumentArchive)
      ? [
          {
            label: t("hub.documentArchive"),
            href: `/settings/document-archive?account_id=${account.id}`,
            icon: ArrowDownToLineIcon,
            download: true,
          },
        ]
      : []),
    ...(accounting
      ? [
          {
            label: t("hub.accounting"),
            href: "/reports/accounting",
            icon: LandmarkIcon,
            download: false,
          },
        ]
      : []),
    { label: t("form.title.invoices"), href: "/exports/create?kind=invoices", icon: FileTextIcon },
    { label: t("form.title.expenses"), href: "/exports/create?kind=expenses", icon: ReceiptIcon },
    {
      label: t("hub.contacts"),
      href: "/contact-exports/csv",
      icon: ContactRoundIcon,
      download: true,
    },
    { label: t("form.title.recurring"), href: "/exports/create?kind=recurring", icon: RepeatIcon },
    {
      label: t("hub.recurringExpenses"),
      href: "/expense-generators/export",
      icon: Repeat2Icon,
      download: true,
    },
    {
      label: t("hub.stocktake"),
      href: "/inventory-imports/create?view=stocktake",
      icon: ClipboardCheckIcon,
    },
    { label: t("hub.inventory"), href: "/inventory-export", icon: BoxIcon, download: true },
  ];
  useCatchUp(
    exports.some((entry) => entry.status === ExportStatus.Pending),
    ["exports"],
  );
  return (
    <>
      {!invoiceBundles && (
        <div
          className={cn(
            "mb-5 grid items-start gap-5",
            vatFilings && "lg:grid-cols-[minmax(0,2fr)_minmax(0,1fr)]",
          )}
        >
          <Panel>
            <div
              className={cn(
                inner,
                "flex flex-wrap items-center justify-between gap-2 border-b py-4",
              )}
            >
              <h2 className="text-xl">{t("hub.choose")}</h2>
              <p className="text-sm text-muted-foreground">
                <Trans t={t} i18nKey="hub.past" components={{ history: <a href="#history" /> }} />
              </p>
            </div>
            <ul className="grid gap-x-6 px-3 py-2 sm:grid-cols-2 md:px-4">
              {options.map(({ label, href, icon: Icon, download }) => {
                const content = (
                  <>
                    <Icon className="size-5 shrink-0 text-muted-foreground" />
                    <span className="min-w-0 flex-1">{label}</span>
                    {download ? (
                      <ArrowDownToLineIcon className="size-4 shrink-0 text-primary" />
                    ) : (
                      <ArrowUpRightIcon className="size-4 shrink-0 text-muted-foreground" />
                    )}
                  </>
                );
                const link =
                  "flex items-center gap-3 rounded-xl px-3 py-4 text-sm font-semibold text-foreground transition-colors hover:bg-surface hover:text-primary";
                return (
                  <li key={href}>
                    {download ? (
                      <a className={link} href={href} download>
                        {content}
                      </a>
                    ) : (
                      <Link className={link} href={href}>
                        {content}
                      </Link>
                    )}
                  </li>
                );
              })}
            </ul>
          </Panel>
          {vatFilings && (
            <div className="mx-3 flex flex-col items-start gap-4 rounded-2xl bg-lilac p-6 text-ink md:mx-0">
              <LandmarkIcon className="size-8" />
              <h2 className="text-2xl">{t("government")}</h2>
              <p className="text-sm">{t("vat.text")}</p>
              <Link
                href="/vat-statements"
                className="flex items-center gap-2 rounded-full bg-ink px-4 py-2 text-sm font-semibold text-paper hover:bg-ink/80"
              >
                {t("vat.title")}
                <ArrowUpRightIcon className="size-4" />
              </Link>
            </div>
          )}
        </div>
      )}
      <Panel>
        <div id="history">
          <PageHeader
            inline={!invoiceBundles}
            title={t(invoiceBundles ? "printHistory" : "history")}
            subtitle={
              <span className="hidden text-muted-foreground md:inline">{t("historyHint")}</span>
            }
            className="md:bg-card"
          />
          {exports.length === 0 ? (
            <EmptyNotice cat={Cat.Archive} title={t("historyEmpty")} />
          ) : (
            <ul>
              {exports.map((x) => {
                const at = relativeDateTime(x.created_at);
                return (
                  <li
                    key={x.id}
                    className={cn(
                      inner,
                      "flex items-center justify-between gap-3 border-b py-2 last:border-b-0 hover:bg-surface",
                    )}
                  >
                    <div className="min-w-0 flex-1 md:flex md:items-start">
                      <time className="mt-1 block flex-none text-muted-foreground md:w-36">
                        {at.date}
                        <span className="ml-1 text-xs">{at.time}</span>
                      </time>
                      <div className="min-w-0 flex-1 font-medium">
                        <span className="sr-only">{t(`kind.${x.kind}`)}: </span>
                        {x.status === ExportStatus.Ready ? (
                          <>
                            <a
                              href={
                                invoiceBundles
                                  ? `/invoice-bundles/${x.id}`
                                  : exportDownloadUrl(x.id)
                              }
                              target="_blank"
                              rel="noopener"
                            >
                              {x.file_name}
                            </a>{" "}
                            <span className="text-sm text-muted-foreground">
                              ({fileSize(x.size)})
                            </span>
                          </>
                        ) : (
                          <span>{x.file_name}</span>
                        )}{" "}
                        <Badge variant="secondary" className="my-1">
                          {t(`kind.${x.kind}`)}
                        </Badge>
                        <div className="mt-1 text-sm text-muted-foreground">
                          {x.status === ExportStatus.Ready
                            ? t("documents", { count: x.count })
                            : t(`generation.${x.status}`)}
                          {x.locked && ` · ${t("locked")}`}
                          {x.omitted_count > 0 &&
                            ` · ${t(
                              x.kind === ExportKind.Expenses
                                ? "withoutReceipts"
                                : "withoutEInvoice",
                              { count: x.omitted_count },
                            )}`}
                        </div>
                      </div>
                    </div>
                    {x.author && (
                      <Tooltip>
                        <TooltipTrigger
                          render={
                            <span
                              role="img"
                              aria-label={x.author}
                              className="mx-2 flex-none text-muted-foreground"
                            />
                          }
                        >
                          <UserIcon />
                        </TooltipTrigger>
                        <TooltipContent>{x.author}</TooltipContent>
                      </Tooltip>
                    )}
                  </li>
                );
              })}
            </ul>
          )}
        </div>
      </Panel>
    </>
  );
}
