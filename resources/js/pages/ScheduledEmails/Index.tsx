import { useCompanyClock } from "@/features/navigation/lib/use-company-clock";
import { Link, useForm } from "@inertiajs/react";
import { ClockIcon } from "@/components/icons";
import { Trans, useTranslation } from "react-i18next";

import { CatSpot } from "@/components/common/cat-spot";
import { Cat } from "@/components/layout/cats";
import { inner, PageHeader, Panel } from "@/components/layout/page";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { cn } from "cn";
import type { ScheduledEmail } from "@/types/emails";

interface Props {
  emails: ScheduledEmail[];
}

export default function Index({ emails }: Props) {
  const { t } = useTranslation("email");
  const { t: tc } = useTranslation();
  const { dateTime } = useCompanyClock();
  const form = useForm({});
  return (
    <Panel className="mt-4 pb-3 md:pb-4">
      <PageHeader title={t("scheduled.title")} className="border-b-0 md:bg-card" />
      {emails.length === 0 ? (
        <div
          className={cn(
            inner,
            "mx-auto flex max-w-3xl flex-col items-center gap-5 py-9 md:flex-row md:gap-9",
          )}
        >
          <div className="shrink-0">
            <CatSpot src={Cat.Schedule} />
          </div>
          <div className="text-center text-sm leading-relaxed md:text-left">
            <h2 className="mb-3 text-xl">{t("scheduled.empty")}</h2>
            <p className="mb-3">
              <Trans t={t} i18nKey="scheduled.emptyNow" />
            </p>
            <p>
              <Trans
                t={t}
                i18nKey="scheduled.emptyWindow"
                components={{ settings: <Link href="/settings/emails/edit" /> }}
              />
            </p>
          </div>
        </div>
      ) : (
        <ul className="border-b">
          {emails.map((m) => {
            const at = !m.ozg_re_unconfirmed && m.scheduled_for ? dateTime(m.scheduled_for) : null;
            return (
              <li
                key={m.id}
                className={cn(
                  inner,
                  "flex flex-col gap-2 border-t py-3 md:flex-row md:items-center",
                )}
              >
                <ClockIcon className="hidden size-5 text-muted-foreground md:block" />
                <div className="min-w-0 flex-1">
                  <div className="truncate">
                    {m.subject}
                    {m.automatic && (
                      <Badge variant="outline" className="ml-2">
                        {t("scheduled.automatic")}
                      </Badge>
                    )}
                  </div>
                  <div className="text-sm text-muted-foreground">
                    {t("scheduled.to", { to: m.to })}
                    {m.invoice_id && (
                      <>
                        {" · "}
                        <Link href={`/invoices/${m.invoice_id}`}>{m.invoice_number}</Link>
                      </>
                    )}
                    {m.estimate_id && (
                      <>
                        {" · "}
                        <Link href={`/estimates/${m.estimate_id}`}>{m.estimate_number}</Link>
                      </>
                    )}
                    {at && ` · ${t("scheduled.sendAt", { at: `${at.date} ${at.time}` })}`}
                  </div>
                </div>
                {m.ozg_re_unconfirmed ? (
                  <p role="status" className="max-w-sm text-sm font-semibold">
                    {tc("errors.OZG_RE_UNCONFIRMED")}
                  </p>
                ) : (
                  <div className="flex gap-2">
                    <Button
                      variant="outline"
                      size="sm"
                      disabled={form.processing}
                      onClick={() =>
                        form.post(`/scheduled-emails/${m.id}/delivery`, { preserveScroll: true })
                      }
                    >
                      {t("scheduled.sendNow")}
                    </Button>
                    <Button
                      variant="link-muted"
                      size="sm"
                      disabled={form.processing}
                      onClick={() =>
                        form.delete(`/scheduled-emails/${m.id}`, { preserveScroll: true })
                      }
                    >
                      {t("scheduled.cancel")}
                    </Button>
                  </div>
                )}
              </li>
            );
          })}
        </ul>
      )}
    </Panel>
  );
}
