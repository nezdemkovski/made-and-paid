import { Link } from "@inertiajs/react";
import { WidgetFrame, WidgetEmpty } from "./widget-frame";
import { WidgetSize } from "@/types/dashboard";
import { ArrowUpRightIcon, ReceiptIcon, FileTextIcon } from "@/components/icons";
import { Trans, useTranslation } from "react-i18next";

import { Initials } from "@/components/common/initials";
import { DocumentStatus } from "@/features/documents/components/document-status";
import {
  AmountCell,
  InvoiceRowMenu,
  PaymentProgress,
} from "@/features/invoices/components/invoice-row";
import { useAccess } from "@/features/navigation/lib/shell-props";
import { statusLabel } from "@/lib/labels";
import { shortDate } from "@/lib/format";
import type { InvoiceListItem } from "@/types/invoices";
import { Section } from "@/types/shared";

export function LatestInvoicesWidget({
  data: invoices,
  size,
}: {
  size: WidgetSize;
  data: InvoiceListItem[];
}) {
  const { t } = useTranslation("dashboard");
  const { t: tc } = useTranslation();
  const access = useAccess();
  const small = size === WidgetSize.Small;
  return (
    <WidgetFrame
      title={t("panels.latest_invoices")}
      icon={ReceiptIcon}
      size={size}
      action={
        <Link
          href="/invoices"
          aria-label={t("recent.all")}
          className="flex shrink-0 items-center gap-1 text-body font-semibold"
        >
          <span className="hidden @sm/slot:inline">{t("recent.all")}</span>{" "}
          <ArrowUpRightIcon className="size-4" />
        </Link>
      }
    >
      {!!invoices.length && (
        <div className="flex min-h-0 flex-1 flex-col overflow-y-auto">
          {(small ? invoices.slice(0, 3) : invoices).map((i) =>
            small ? (
              <Link
                key={i.id}
                href={`/invoices/${i.id}`}
                className="flex min-h-11 flex-1 items-center justify-between gap-2 rounded-lg text-body text-foreground hover:bg-surface"
              >
                <span className="min-w-0">
                  <strong className="block truncate">{i.number ?? tc("status.draft")}</strong>
                  <span className="block truncate text-body text-muted-foreground">
                    {i.client_name}
                  </span>
                </span>
                <div className="max-w-3/5 shrink-0 font-semibold">
                  <AmountCell i={i} />
                </div>
              </Link>
            ) : (
              <div
                key={i.id}
                className="record-row relative flex items-center min-h-14 grow shrink-0 max-h-20 gap-2 rounded-lg px-2 py-1 text-body hover:bg-surface @3xl/slot:gap-4 @3xl/slot:px-3 odd:bg-surface/60"
              >
                <div className="hidden @md/slot:block">
                  <Initials name={i.client_name} />
                </div>
                <div className="min-w-0 flex-1">
                  <Link href={`/invoices/${i.id}`} className="record-link block truncate">
                    {i.number ?? tc("status.draft")}
                  </Link>
                  {size === WidgetSize.Large && (
                    <time
                      dateTime={i.issued_on}
                      className="block text-caption text-muted-foreground tabular-nums @2xl/slot:hidden"
                    >
                      {shortDate(i.issued_on)}
                    </time>
                  )}
                  {i.contact_id && access.sees(Section.Contacts) ? (
                    <Link
                      href={`/contacts/${i.contact_id}`}
                      className="block w-fit max-w-full truncate text-body text-muted-foreground"
                    >
                      {i.client_name}
                    </Link>
                  ) : (
                    <p className="truncate text-body text-muted-foreground">{i.client_name}</p>
                  )}
                </div>
                <time
                  dateTime={i.issued_on}
                  className="hidden w-22 text-caption text-muted-foreground tabular-nums @2xl/slot:block"
                >
                  {shortDate(i.issued_on)}
                </time>
                <div className="flex flex-col items-end gap-1 @2xl/slot:flex-row @2xl/slot:items-center @2xl/slot:gap-3">
                  <div className="flex items-center gap-1">
                    <PaymentProgress i={i} />
                    <DocumentStatus status={i.display_status}>
                      {statusLabel(i.display_status)}
                    </DocumentStatus>
                  </div>
                  <div className="font-semibold">
                    <AmountCell i={i} />
                  </div>
                </div>
                <InvoiceRowMenu i={i} className="ml-0" />
              </div>
            ),
          )}
        </div>
      )}
      {!invoices.length && (
        <WidgetEmpty icon={FileTextIcon}>
          {access.writes(Section.Invoices) ? (
            <Trans
              t={t}
              i18nKey="recent.empty"
              components={{ to: <Link href="/invoices/create" /> }}
            />
          ) : (
            t("emptyInvoices")
          )}
        </WidgetEmpty>
      )}
    </WidgetFrame>
  );
}

LatestInvoicesWidget.field = "latestInvoices" as const;
LatestInvoicesWidget.icon = ReceiptIcon;
