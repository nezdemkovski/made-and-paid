import { useWorkspacePage } from "@/lib/workspace";
import { useState, type ReactNode } from "react";
import { router } from "@inertiajs/react";
import { useTranslation } from "react-i18next";
import type { TFunction } from "i18next";
import {
  CopyIcon,
  FilePlusIcon,
  PauseIcon,
  PencilIcon,
  PlayIcon,
  ReceiptIcon,
  Trash2Icon,
} from "@/components/icons";

import { useConfirm } from "@/components/common/confirm";
import { ResumeDialog } from "@/components/common/resume-dialog";
import { Panel, inner } from "@/components/layout/page";
import { Alert, AlertDescription } from "@/components/ui/alert";
import { Badge } from "@/components/ui/badge";
import {
  ActionTile,
  ActionTileLink,
  ActionTiles,
} from "@/features/documents/components/action-tiles";
import { DocumentHeader } from "@/features/documents/components/document-header";
import { HeaderDivider } from "@/features/documents/lib/header-divider";
import { TaxNumberDue } from "@/features/settings/components/tax-number-due";
import { useTaxNumberDueIssue } from "@/features/settings/lib/tax-number-due";
import { PeriodPreset, presetOf } from "@/features/templates/lib/generator-values";
import { date, money, number } from "@/lib/format";
import { dueLabel, paymentMethodLabel } from "@/lib/labels";
import { cn } from "cn";
import type { GeneratorView } from "@/types/generators";
import { RecurrenceUnit } from "@/types/generators";
import { PaymentMethod } from "@/types/documents";
import { DocumentType } from "@/types/invoices";
import { GeneratorState } from "@/types/generators";

interface Props {
  generator: GeneratorView;
  resumeOn: string | null;
}

const periodText = (g: GeneratorView, t: TFunction<"templates">) => {
  const preset = presetOf(g.period_count, g.period_unit);
  const base =
    preset !== PeriodPreset.Custom
      ? t(`editor.periods.${preset}`)
      : g.period_unit === RecurrenceUnit.Day
        ? t("detail.everyDays", { count: g.period_count })
        : t("detail.everyMonths", { count: g.period_count });
  return g.last_day_in_month ? `${base}, ${t("detail.lastDay")}` : base;
};

export default function Show({ generator: g, resumeOn }: Props) {
  const { t } = useTranslation("templates");
  const { t: tc } = useTranslation();
  const errors = Object.values(useWorkspacePage().props.errors ?? {});
  const [confirm, dialog] = useConfirm();
  const path = `/generators/${g.id}`;
  const options = { preserveScroll: true };
  const [resuming, setResuming] = useState(false);
  const numberWarning = useTaxNumberDueIssue();
  const issueWarning = g.document_type === DocumentType.Proforma ? null : numberWarning;
  const rows: [string, ReactNode][] = [
    [t("detail.client"), g.contact_name ?? "—"],
    ...(g.recurring
      ? ([
          [t("detail.start"), date(g.start_on)],
          [t("detail.period"), periodText(g, t)],
          [t("detail.end"), g.end_on ? date(g.end_on) : t("detail.noEnd")],
          ["", g.send_email ? t("detail.emailOn") : t("detail.emailOff")],
        ] as [string, ReactNode][])
      : []),
    [t("detail.due"), dueLabel(g.due)],
    [
      t("detail.payment"),
      g.payment_method === PaymentMethod.Custom
        ? (g.custom_payment_method ?? "")
        : paymentMethodLabel(g.payment_method),
    ],
    ...(g.document_type === DocumentType.Proforma
      ? ([["", t("detail.proforma")]] as [string, ReactNode][])
      : []),
  ];

  return (
    <Panel>
      {dialog}
      {resuming && resumeOn && (
        <ResumeDialog
          action={`${path}/pause`}
          resumeOn={resumeOn}
          onClose={() => setResuming(false)}
        />
      )}
      <DocumentHeader
        title={
          g.recurring
            ? t("detail.recurringTitle", { name: g.name })
            : t("detail.templateTitle", { name: g.name })
        }
        divider={HeaderDivider.Always}
        actions={
          <ActionTiles>
            {!g.recurring && (
              <ActionTileLink
                icon={<ReceiptIcon />}
                label={t("detail.use")}
                href={`/invoices/create?generator_id=${g.id}`}
              />
            )}
            <ActionTile
              icon={<FilePlusIcon />}
              label={t("detail.issue")}
              onClick={() =>
                confirm({
                  title: t("detail.issueTitle", { name: g.name }),
                  description: [t("detail.issueText"), issueWarning].filter(Boolean).join(" "),
                  confirm: t("detail.issue"),
                  onConfirm: () => router.post(`${path}/invoices`),
                })
              }
            />
            <ActionTileLink
              icon={<PencilIcon />}
              label={tc("actions.edit")}
              href={`${path}/edit`}
            />
            {g.state === GeneratorState.Active && (
              <ActionTile
                icon={<PauseIcon />}
                label={t("detail.pause")}
                onClick={() => router.post(`${path}/pause`, {}, options)}
              />
            )}
            {g.state === GeneratorState.Paused && (
              <ActionTile
                icon={<PlayIcon />}
                label={t("detail.resume")}
                onClick={() => setResuming(true)}
              />
            )}
            <ActionTile
              icon={<CopyIcon />}
              label={t("detail.duplicate")}
              onClick={() => router.post(`${path}/duplicates`)}
            />
            <ActionTile
              icon={<Trash2Icon />}
              label={tc("actions.delete")}
              onClick={() =>
                confirm({
                  title: t("editor.deleteTitle", { name: g.name }),
                  description: t("editor.deleteText"),
                  confirm: tc("actions.delete"),
                  destructive: true,
                  onConfirm: () => router.delete(path),
                })
              }
            />
          </ActionTiles>
        }
      >
        {g.state && (
          <div className="mt-2 flex items-center gap-2 text-sm">
            <Badge variant={g.state === GeneratorState.Active ? "secondary" : "outline"}>
              {t(`detail.state.${g.state}`)}
            </Badge>
            {g.state === GeneratorState.Active && g.next_occurrence_on && (
              <span>{t("detail.nextIssue", { date: date(g.next_occurrence_on) })}</span>
            )}
          </div>
        )}
      </DocumentHeader>
      {g.recurring && g.document_type !== DocumentType.Proforma && (
        <TaxNumberDue className={cn(inner, "pt-6")} />
      )}
      {errors.length > 0 && (
        <div className={cn(inner, "pt-6")}>
          <Alert variant="destructive">
            <AlertDescription>
              {errors.map((message) => (
                <p key={message}>{message}</p>
              ))}
            </AlertDescription>
          </Alert>
        </div>
      )}
      <div className={cn(inner, "grid gap-8 py-8 md:grid-cols-2")}>
        <dl className="flex flex-col gap-1">
          {rows.map(([k, v], i) => (
            <div key={i} className="flex">
              <dt className="w-44 flex-none text-muted-foreground">{k}</dt>
              <dd>{v}</dd>
            </div>
          ))}
        </dl>
        <div>
          <ul className="border-y">
            {g.lines.map((l, i) => (
              <li key={i} className="flex gap-4 border-b py-2 last:border-b-0">
                <span className="w-20 text-muted-foreground">
                  {number(l.quantity, 3)} {l.unit_name}
                </span>
                <span className="flex-1 whitespace-pre-wrap">{l.name}</span>
                <span className="tabular-nums">{money(g.line_amounts[i] ?? "0", g.currency)}</span>
              </li>
            ))}
          </ul>
          <div className="mt-3 text-right text-xl font-bold tabular-nums">
            {money(g.total, g.currency)}
          </div>
        </div>
      </div>
      {g.state === GeneratorState.Active && g.next_occurrence_on && (
        <p className={cn(inner, "border-t py-4 text-sm text-muted-foreground")}>
          {t("detail.firstIssue", { date: date(g.next_occurrence_on) })}
        </p>
      )}
    </Panel>
  );
}
