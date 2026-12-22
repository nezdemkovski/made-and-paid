import { Head, Link, usePage } from "@inertiajs/react";
import { useTranslation } from "react-i18next";
import { FileTextIcon, CopyIcon, ScissorsIcon } from "@/components/icons";

import { ButtonAnchor } from "@/components/common/button-link";
import { Button } from "@/components/ui/button";
import { Card, CardContent } from "@/components/ui/card";
import { Separator } from "@/components/ui/separator";
import { date, money, number } from "@/lib/format";
import { PublicAttachments } from "@/features/files/components/public-attachments";
import { notify } from "@/lib/notify";
import { copyText } from "@/lib/copy-text";
import { DocumentFrame } from "@/features/printouts/components/document-frame";
import type { Attachment } from "@/types/documents";
import type { EstimateView } from "@/types/estimates";

interface Props {
  estimate: EstimateView;
  attachments: Attachment[];
}

export default function Show({ estimate: e, attachments }: Props) {
  const { t } = useTranslation("estimates");
  const signedIn = !!usePage().props.auth?.user;
  const path = `/public/estimates/${e.token}`;
  const copy = async () => {
    await copyText(window.location.href);
    notify(t("web.copied"));
  };
  return (
    <div className="min-h-screen bg-background">
      <header className="mx-auto flex max-w-6xl flex-wrap items-center gap-x-6 gap-y-2 px-4 pt-4 pb-3">
        <Head title={t("web.title", { number: e.number })} />
        <h1 className="text-2xl md:text-3xl">{t("web.title", { number: e.number })}</h1>
        {signedIn && (
          <Button variant="ghost" size="sm" onClick={copy}>
            <CopyIcon data-icon="inline-start" />
            {t("web.copyLink")}
          </Button>
        )}
        {signedIn && (
          <Link className="ml-auto flex items-center gap-1 font-bold" href={`/estimates/${e.id}`}>
            <FileTextIcon className="size-4" />
            {e.number}
          </Link>
        )}
      </header>
      <div className="relative mx-auto mb-8 max-w-6xl px-4">
        <div className="border-t-2 border-dashed border-muted-foreground/40" />
        <ScissorsIcon className="absolute -top-3 left-1/2 size-6 -translate-x-1/2 bg-background px-0.5 text-muted-foreground" />
      </div>
      <div className="mx-auto grid max-w-6xl gap-8 px-4 pb-16 md:grid-cols-[1fr_280px]">
        <main className="flex min-w-0 flex-col gap-6">
          <Card>
            <CardContent className="flex flex-col gap-4">
              <h2 className="text-xl">
                {t("detail.title")} {e.number}
              </h2>
              <dl className="grid grid-cols-2 gap-x-6 gap-y-3 text-sm md:grid-cols-4">
                <div>
                  <dt className="text-muted-foreground">{t("web.supplier")}</dt>
                  <dd>{e.supplier.name}</dd>
                </div>
                <div>
                  <dt className="text-muted-foreground">{t("web.total")}</dt>
                  <dd className="text-lg font-bold tabular-nums">{money(e.total, e.currency)}</dd>
                </div>
                <div>
                  <dt className="text-muted-foreground">{t("web.validUntil")}</dt>
                  <dd>{date(e.expires_on)}</dd>
                </div>
                <div>
                  <dt className="text-muted-foreground">{t(`status.${e.display_status}`)}</dt>
                  <dd>{date(e.status_date)}</dd>
                </div>
              </dl>
              <Separator />
              <h3 className="text-base">{t("web.lines", { count: e.lines.length })}</h3>
              <ul className="flex flex-col gap-2 text-sm">
                {e.lines.map((l, i) => {
                  const summary = e.line_summaries[i];
                  return (
                    <li key={i} className="flex flex-wrap justify-between gap-x-4">
                      <span className="flex-1 whitespace-pre-wrap">{l.name}</span>
                      <span className="tabular-nums">
                        {summary && money(summary.base, e.currency)}
                      </span>
                      <span className="w-full text-xs text-muted-foreground tabular-nums">
                        {number(l.quantity, 3)} {l.unit_name} ×{" "}
                        {summary &&
                          money(summary.net_unit_price, e.currency, { maximumFractionDigits: 5 })}
                      </span>
                    </li>
                  );
                })}
              </ul>
            </CardContent>
          </Card>
          <section>
            <h2 className="sr-only">{t("web.content")}</h2>
            <DocumentFrame src={`${path}/html`} title={t("web.content")} />
          </section>
        </main>
        <aside className="flex flex-col gap-4">
          <ButtonAnchor
            variant="secondary"
            size="lg"
            className="w-full"
            href={`${path}/pdf`}
            target="_blank"
            rel="noreferrer"
          >
            {t("web.printPdf")}
          </ButtonAnchor>
          <a href={`${path}/pdf?download=1`} className="-mt-2 text-center text-sm text-foreground">
            {t("web.downloadPdf")}
          </a>
          <PublicAttachments files={attachments} path={path} />
        </aside>
      </div>
    </div>
  );
}
