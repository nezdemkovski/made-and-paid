import { Link } from "@inertiajs/react";
import { useTranslation } from "react-i18next";
import { cn } from "cn";
import { ArrowRightIcon, FilePenLineIcon, FileTextIcon, NotebookPenIcon } from "@/components/icons";
import { useCompanyClock } from "@/features/navigation/lib/use-company-clock";
import { DraftKind, type RecentDraft } from "@/types/drafts";
import { draftPath } from "@/features/drafts/lib/drafts";
import { WidgetSize } from "@/types/dashboard";

import { WidgetEmpty } from "./widget-frame";

function DraftArt() {
  return (
    <svg
      aria-hidden
      className="w-40 shrink-0 text-ink @3xl/slot:w-32"
      viewBox="0 0 174 130"
      fill="none"
      stroke="currentColor"
      strokeWidth="3"
      strokeLinecap="round"
      strokeLinejoin="round"
    >
      <g transform="rotate(-9 76 65)">
        <rect x="34" y="12" width="86" height="112" rx="8" fill="currentColor" />
        <rect x="30" y="8" width="86" height="112" rx="8" className="fill-paper" />
        <path d="M47 29h32m-32 14h49M47 57h35M47 71h18" />
        <path d="M45 99q16-24 13-6t16 0q1 7 11 3" strokeWidth="2" />
      </g>
      <g transform="rotate(39 115 63)">
        <path d="M104 21q0-9 10-9h5q9 0 9 9v74l-12 21-12-21Z" className="fill-vermilion" />
        <path d="M104 31h24v10h-24Z" className="fill-mint" />
        <path d="M104 95l12 21 12-21-6-4-6 4-6-4Z" className="fill-paper" />
        <path d="m111 108 5 8 5-8Z" fill="currentColor" />
        <path d="M111 42v47" className="stroke-paper" />
      </g>
      <path
        d="m16 21 3 8 7 2-7 3-3 8-3-8-7-3 7-2Z M145 84l4 10 10 3-10 4-4 10-3-10-10-4 10-3Z"
        className="fill-lilac"
      />
    </svg>
  );
}

function DraftLink({
  draft,
  featured = false,
  solo = false,
}: {
  draft: RecentDraft;
  featured?: boolean;
  solo?: boolean;
}) {
  const { t } = useTranslation("dashboard");
  const { t: invoice } = useTranslation("invoices");
  const { relativeDateTime, dateTime } = useCompanyClock();
  const saved = relativeDateTime(draft.saved_at);
  const Icon = draft.kind === DraftKind.Invoice ? FileTextIcon : FilePenLineIcon;
  const client = draft.contact_name || invoice("drafts.noClient");
  const title = draft.description || client;
  const stamp = draft.expires_at
    ? t("resume.expires", dateTime(draft.expires_at))
    : `${saved.date} · ${saved.time}`;
  return (
    <Link
      href={`/${draftPath(draft.kind)}/${draft.id}/edit`}
      className={cn(
        "group flex min-w-0 items-center gap-3 rounded-xl",
        solo &&
          "@max-3xl/slot:flex-col @max-3xl/slot:justify-center @max-3xl/slot:gap-5 @max-3xl/slot:text-center",
        featured
          ? "relative isolate flex-1 justify-between overflow-hidden border-2 border-ink bg-gold px-4 py-3 text-ink shadow-lip hover:bg-secondary hover:text-ink"
          : "px-2 py-1 text-foreground hover:bg-wash @3xl/slot:py-0.5",
      )}
    >
      {solo && <DraftArt />}
      {!featured && <Icon className="size-6 shrink-0" />}
      <div className={cn("min-w-0 flex-1", solo && "@max-3xl/slot:w-full @max-3xl/slot:flex-none")}>
        <div
          className={cn(
            "flex items-center gap-1.5 text-caption",
            solo && "@max-3xl/slot:justify-center",
            featured ? "text-ink/80" : "text-muted-foreground",
          )}
        >
          {featured && <Icon className="size-5 shrink-0" />}
          <span className="shrink-0 font-semibold">{t(`resume.${draft.kind}`)}</span>
          <span>·</span>
          <span className="truncate" title={stamp}>
            {stamp}
          </span>
        </div>
        <div
          className={cn(
            "truncate font-bold",
            featured ? "mt-1 font-heading text-xl leading-tight" : "text-body",
          )}
          title={title}
        >
          {title}
        </div>
        {draft.description && (
          <div
            className={cn(
              "truncate text-caption",
              featured ? "text-ink/80" : "hidden text-muted-foreground @max-3xl/slot:block",
            )}
          >
            {client}
          </div>
        )}
      </div>
      {featured ? (
        <span className="flex shrink-0 items-center gap-2 rounded-full bg-ink px-2.5 py-2 text-body font-bold text-paper @lg/slot:px-4">
          <span className={solo ? undefined : "sr-only @lg/slot:not-sr-only"}>
            {t("resume.continue")}
          </span>
          <ArrowRightIcon className="size-4" />
        </span>
      ) : (
        <ArrowRightIcon className="size-4 shrink-0 text-muted-foreground group-hover:text-foreground" />
      )}
    </Link>
  );
}

export function DraftsWidget({ data, size }: { data: RecentDraft[]; size: WidgetSize }) {
  const { t } = useTranslation("dashboard");
  const { t: invoice } = useTranslation("invoices");
  const [first, ...rest] = data;
  const small = size === WidgetSize.Small;
  return (
    <section
      aria-label={t("panels.drafts")}
      className={cn("flex h-full flex-col gap-3", small ? "p-inset" : "p-panel")}
    >
      <header className="flex flex-wrap items-center justify-between gap-x-3 gap-y-1">
        <h2 className="flex items-center gap-2 text-section">
          <NotebookPenIcon className="size-6" />
          {t("panels.drafts")}
        </h2>
        <div className="flex gap-3 text-body font-medium">
          {Object.values(DraftKind).map((kind) => (
            <Link
              key={kind}
              href={`/drafts/${draftPath(kind)}`}
              aria-label={invoice(`drafts.title.${kind}`)}
              className="text-muted-foreground hover:text-foreground"
            >
              {t(`resume.${kind}List`)}
            </Link>
          ))}
        </div>
      </header>
      {!first ? (
        <WidgetEmpty icon={NotebookPenIcon}>{t("resume.empty")}</WidgetEmpty>
      ) : (
        <div className="flex min-h-0 flex-1 flex-col justify-center gap-3 pb-1 @3xl/slot:flex-row">
          <DraftLink draft={first} featured solo={!small && !rest.length} />
          {!small && rest.length > 0 && (
            <div className="flex min-w-0 flex-col justify-center gap-1 @3xl/slot:w-2/5">
              {rest.map((draft) => (
                <DraftLink key={draft.kind + draft.id} draft={draft} />
              ))}
            </div>
          )}
        </div>
      )}
    </section>
  );
}

DraftsWidget.field = "recentDrafts" as const;
DraftsWidget.hideWhenEmpty = true;
DraftsWidget.icon = NotebookPenIcon;
DraftsWidget.artwork = () => (
  <>
    <rect x="34" y="30" width="100" height="41" rx="6" className="fill-gold" />
    <path d="M44 43h32m-32 13h20" strokeWidth="4" />
    <circle cx="113" cy="50" r="11" fill="currentColor" />
    <path d="M108 50h10m-4-4 4 4-4 4" className="stroke-paper" />
  </>
);
