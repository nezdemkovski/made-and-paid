import { isPositive } from "@/lib/amount";
import { Fragment } from "react";
import type { CountryCapabilities } from "@/types/shared";
import { WebinvoiceHistory } from "@/types/contacts";
import { PaymentMethod } from "@/types/documents";
import { Head, Link, usePage } from "@inertiajs/react";
import { useTranslation } from "react-i18next";
import {
  FileTextIcon,
  CircleCheckIcon,
  CopyIcon,
  LandmarkIcon,
  ScissorsIcon,
  Share2Icon,
} from "@/components/icons";

import { ButtonAnchor } from "@/components/common/button-link";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Separator } from "@/components/ui/separator";
import { Skeleton } from "@/components/ui/skeleton";
import { currencyPrecision, money, number } from "@/lib/format";
import { invoiceFormatLabel, statusLabel } from "@/lib/labels";
import { PublicAttachments } from "@/features/files/components/public-attachments";
import { notify } from "@/lib/notify";
import { useQrSvg } from "@/lib/use-qr-svg";
import { copyText } from "@/lib/copy-text";
import { DocumentFrame } from "@/features/printouts/components/document-frame";
import type { Attachment } from "@/types/documents";
import type { InvoiceView } from "@/types/invoices";
import { DisplayStatus } from "@/types/invoices";
import { DocumentType } from "@/types/invoices";

interface Sibling {
  number: string | null;
  token: string;
  total: string;
  currency: string;
  display_status: DisplayStatus;
  document_type: DocumentType;
}

interface Props {
  invoice: InvoiceView;
  otherInvoices: Sibling[];
  history: WebinvoiceHistory;
  issuerCapabilities: CountryCapabilities;
  exportFormats: string[];
  paymentCode: string | null;
  attachments: Attachment[];
}

function QrPayment({ code }: { code: string }) {
  const { t } = useTranslation("webinvoice");
  const svg = useQrSvg(code);
  return (
    <Card size="sm">
      <CardHeader>
        <CardTitle className="text-center">{t("qr.title")}</CardTitle>
      </CardHeader>
      <CardContent className="flex flex-col items-center gap-3 text-center">
        {svg ? (
          <img
            src={`data:image/svg+xml;utf8,${encodeURIComponent(svg)}`}
            alt={t("qr.title")}
            className="size-40"
          />
        ) : (
          <Skeleton className="size-40" />
        )}
        <p className="text-muted-foreground">{t("qr.text")}</p>
      </CardContent>
    </Card>
  );
}

function CopyRow({ label, value }: { label: string; value: string }) {
  const { t } = useTranslation("webinvoice");
  return (
    <div className="flex items-center justify-between gap-2">
      <div className="min-w-0">
        <div className="text-xs text-muted-foreground">{label}</div>
        <div className="break-all">{value}</div>
      </div>
      <Button
        variant="ghost"
        size="icon-sm"
        aria-label={t("copyValue", { label })}
        onClick={async () => {
          await copyText(value);
          notify(t("copied"));
        }}
      >
        <CopyIcon />
      </Button>
    </div>
  );
}

export default function Show({
  invoice: inv,
  otherInvoices,
  history,
  paymentCode,
  attachments,
  issuerCapabilities,
  exportFormats,
}: Props) {
  const { t } = useTranslation("webinvoice");
  const signedIn = !!usePage().props.auth?.user;
  const path = `/public/invoices/${inv.token}`;
  const [account, bankCode] = issuerCapabilities.domesticBankLookup
    ? (inv.bank_account_number ?? "").split("/")
    : [inv.bank_account_number];
  const unpaid = isPositive(inv.remaining);
  const canShare = typeof navigator !== "undefined" && typeof navigator.share === "function";
  const share = async () => {
    await navigator.share({ title: t("title"), url: window.location.href });
  };
  const copy = async () => {
    await copyText(window.location.href);
    notify(t("linkCopied"));
  };

  return (
    <div className="min-h-screen bg-background">
      <header className="mx-auto flex max-w-6xl flex-wrap items-center gap-3 px-4 pt-4 pb-3">
        <Head title={t("title")} />
        <h1 className="text-2xl md:text-3xl">{t("title")}</h1>
        {canShare && (
          <Button variant="ghost" size="sm" onClick={share}>
            <Share2Icon data-icon="inline-start" />
            {t("share")}
          </Button>
        )}
        <Button variant="ghost" size="sm" onClick={copy}>
          <CopyIcon data-icon="inline-start" />
          {t("copyLink")}
        </Button>
        {signedIn && (
          <Link className="ml-auto flex items-center gap-1 font-bold" href={`/invoices/${inv.id}`}>
            <FileTextIcon className="size-4" />
            {inv.number}
          </Link>
        )}
      </header>
      <div className="relative mx-auto mb-8 max-w-6xl px-4">
        <div className="border-t-2 border-dashed border-muted-foreground/40" />
        <ScissorsIcon className="absolute -top-3 left-1/2 size-6 -translate-x-1/2 bg-background px-0.5 text-muted-foreground" />
      </div>
      <div className="mx-auto grid max-w-6xl gap-8 px-4 pb-16 md:grid-cols-[1fr_280px]">
        <div className="min-w-0">
          {inv.display_status === DisplayStatus.Paid && (
            <h2 className="mb-2 flex items-center justify-center gap-2 rounded-2xl bg-primary/20 px-4 py-2 text-center text-lg leading-normal">
              <CircleCheckIcon className="size-6 shrink-0 text-primary" strokeWidth={1.75} />
              {t("paidBanner")}
            </h2>
          )}
          <DocumentFrame src={`${path}/html`} title={t("invoiceFrame")} />
        </div>
        <aside className="flex flex-col gap-4">
          <ButtonAnchor
            variant="secondary"
            size="lg"
            className="w-full"
            href={`${path}/pdf`}
            target="_blank"
            rel="noreferrer"
          >
            {t("pdfPrint")}
          </ButtonAnchor>
          <a href={`${path}/pdf?download=1`} className="-mt-2 text-center text-sm text-foreground">
            {t("download")}
          </a>
          {inv.payment_method === PaymentMethod.Bank && !inv.hide_bank_account && unpaid && (
            <Card size="sm">
              <CardHeader>
                <CardTitle className="text-center">{t("bank.methods")}</CardTitle>
              </CardHeader>
              <CardContent className="flex flex-col gap-2">
                <div className="flex items-center gap-2">
                  <LandmarkIcon className="size-5 text-primary" />
                  {t("bank.title")}
                </div>
                {account && <CopyRow label={t("bank.account")} value={account} />}
                {bankCode && <CopyRow label={t("bank.code")} value={bankCode} />}
                {inv.iban && <CopyRow label={t("bank.iban")} value={inv.iban} />}
                {inv.payment_reference && (
                  <CopyRow
                    label={t(
                      issuerCapabilities.automaticPaymentReference ? "bank.vs" : "bank.reference",
                    )}
                    value={inv.payment_reference}
                  />
                )}
                <CopyRow
                  label={t("bank.amount", { currency: inv.currency })}
                  value={number(inv.remaining, currencyPrecision(inv.currency))}
                />
              </CardContent>
            </Card>
          )}
          {paymentCode && unpaid && <QrPayment code={paymentCode} />}
          <PublicAttachments files={attachments} path={path} />
          {exportFormats.length > 0 && (
            <div className="text-center text-sm">
              {t("downloadFormats")}{" "}
              {exportFormats.map((format, i) => (
                <Fragment key={format}>
                  {i > 0 && " · "}
                  <a href={`${path}/exports/${format}`}>{invoiceFormatLabel(format)}</a>
                </Fragment>
              ))}
            </div>
          )}
          {otherInvoices.length > 0 && (
            <>
              <Separator />
              <h2 className="text-center text-lg">
                {history === WebinvoiceHistory.Portal ? t("portal") : t("others")}
              </h2>
              <ul className="flex flex-col gap-3">
                {otherInvoices.map((o) => (
                  <li key={o.token} className="text-sm">
                    <div className="flex justify-between">
                      <Link href={`/public/invoices/${o.token}`}>{o.number}</Link>
                      <span>{money(o.total, o.currency)}</span>
                    </div>
                    <div className="flex justify-between text-xs text-muted-foreground">
                      <span>
                        {o.document_type === DocumentType.Proforma ? t("proforma") : t("invoice")}
                      </span>
                      <span>{statusLabel(o.display_status)}</span>
                    </div>
                  </li>
                ))}
              </ul>
            </>
          )}
        </aside>
      </div>
    </div>
  );
}
