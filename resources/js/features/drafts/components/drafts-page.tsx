import { useCompanyClock } from "@/features/navigation/lib/use-company-clock";
import { Link, router } from "@inertiajs/react";
import { Trash2Icon } from "@/components/icons";
import { useTranslation } from "react-i18next";

import { EmptyNotice } from "@/components/common/empty-notice";
import { Cat } from "@/components/layout/cats";
import { inner, PageHeader, Panel, SectionTitle } from "@/components/layout/page";
import { Button } from "@/components/ui/button";
import { draftPath } from "@/features/drafts/lib/drafts";
import { cn } from "cn";
import type { DraftKind, DraftRow, Drafts } from "@/types/drafts";

export function DraftsPage({ kind, drafts }: { kind: DraftKind; drafts: Drafts }) {
  const { t } = useTranslation("invoices");
  const empty = drafts.manual.length === 0 && drafts.autosaved.length === 0;
  return (
    <Panel>
      <PageHeader title={t(`drafts.title.${kind}`)} />
      {empty ? (
        <EmptyNotice cat={Cat.Writing} title={t("drafts.emptyTitle")}>
          {t("drafts.emptyText")}
        </EmptyNotice>
      ) : (
        <>
          <SectionTitle>{t("drafts.manual")}</SectionTitle>
          <DraftList kind={kind} drafts={drafts.manual} empty={t("drafts.manualEmpty")} />
          <SectionTitle>
            {t("drafts.auto")}{" "}
            <span className="text-xs text-muted-foreground normal-case">
              {t("drafts.autoHint")}
            </span>
          </SectionTitle>
          <DraftList kind={kind} drafts={drafts.autosaved} empty={t("drafts.autoEmpty")} />
          <div className="h-6" />
        </>
      )}
    </Panel>
  );
}

function DraftList({
  kind,
  drafts,
  empty,
}: {
  kind: DraftKind;
  drafts: DraftRow[];
  empty: string;
}) {
  const { t } = useTranslation("invoices");
  const { dateTime } = useCompanyClock();
  if (drafts.length === 0) {
    return <p className={cn(inner, "pb-4 text-sm text-muted-foreground")}>{empty}</p>;
  }
  const path = draftPath(kind);
  return (
    <ul className="border-y">
      {drafts.map((d) => {
        const at = dateTime(d.saved_at);
        return (
          <li
            key={d.id}
            className={cn(
              inner,
              "flex flex-col gap-2 border-b py-3 last:border-b-0 md:flex-row md:items-center",
            )}
          >
            <div className="min-w-0 flex-1">
              <div>
                {d.contact_id !== null && d.contact_name ? (
                  <Link href={`/contacts/${d.contact_id}`}>{d.contact_name}</Link>
                ) : (
                  (d.contact_name ?? t("drafts.noClient"))
                )}
              </div>
              <div className="truncate text-sm text-muted-foreground">
                {t("drafts.savedAt", { at: `${at.date} ${at.time}` })}
                {d.description && ` · ${d.description}`}
              </div>
            </div>
            <div className="flex items-center gap-2">
              {d.autosaved && (
                <Button
                  variant="outline"
                  size="sm"
                  onClick={() =>
                    router.put(`/drafts/${path}/${d.id}`, {}, { preserveScroll: true })
                  }
                >
                  {t("drafts.keep")}
                </Button>
              )}
              <Link href={`/${path}/${d.id}/edit`}>{t("drafts.continue")}</Link>
              <Button
                variant="ghost"
                size="icon-sm"
                aria-label={t("drafts.delete")}
                onClick={() => router.delete(`/drafts/${path}/${d.id}`, { preserveScroll: true })}
              >
                <Trash2Icon />
              </Button>
            </div>
          </li>
        );
      })}
    </ul>
  );
}
