import { Link, router, useForm } from "@inertiajs/react";
import {
  CircleCheckIcon,
  CircleXIcon,
  CopyIcon,
  FilePlusIcon,
  PencilIcon,
  RotateCcwIcon,
  Trash2Icon,
} from "@/components/icons";
import { useTranslation } from "react-i18next";

import { useConfirm } from "@/components/common/confirm";
import { Panel, inner, SectionTitle } from "@/components/layout/page";
import {
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
} from "@/components/ui/dropdown-menu";
import { Separator } from "@/components/ui/separator";
import { Tooltip, TooltipContent, TooltipTrigger } from "@/components/ui/tooltip";
import {
  ActionMenu,
  ActionTile,
  ActionTileLink,
  ActionTiles,
} from "@/features/documents/components/action-tiles";
import { DocumentHeader } from "@/features/documents/components/document-header";
import { DealHistory } from "@/features/deals/components/deal-history";
import { DealNextStepPanel } from "@/features/deals/components/deal-next-step";
import { DealStageTracker } from "@/features/deals/components/deal-stage-tracker";
import type { DealDetail } from "@/types/deals";
import { DealEstimates } from "@/features/estimates/components/deal-estimates";
import { date, money } from "@/lib/format";
import { cn } from "cn";
import { DealStatus } from "@/types/deals";

interface Props {
  deal: DealDetail;
}

export default function Show({ deal: d }: Props) {
  const { t } = useTranslation("deals");
  const { t: te } = useTranslation("estimates");
  const { t: tc } = useTranslation();
  const [confirm, dialog] = useConfirm();
  const url = `/deals/${d.id}`;
  const change = useForm({});
  const options = { preserveScroll: true };
  const closeAs = (status: DealStatus) => {
    change.transform(() => ({ status }));
    change.post(`${url}/closure`, options);
  };
  const reopen = () => {
    change.transform(() => ({}));
    change.delete(`${url}/closure`, options);
  };
  const moveTo = (stageId: number) => {
    change.transform(() => ({ deal_stage_id: stageId }));
    change.put(`${url}/stage`, options);
  };

  return (
    <Panel>
      {dialog}
      <DocumentHeader
        title={d.name}
        actions={
          <ActionTiles>
            {d.actions.new_estimate && (
              <ActionTileLink
                icon={<FilePlusIcon />}
                label={
                  <>
                    <span className="sr-only">{t("detail.newEstimateSr")} </span>
                    {t("detail.newEstimate")}
                  </>
                }
                href={`/estimates/create?deal_id=${d.id}`}
              />
            )}
            {d.actions.close && (
              <>
                <ActionTile
                  icon={<CircleCheckIcon />}
                  label={t("detail.won")}
                  disabled={change.processing}
                  onClick={() => closeAs(DealStatus.Won)}
                />
                <ActionTile
                  icon={<CircleXIcon />}
                  label={t("detail.lost")}
                  disabled={change.processing}
                  onClick={() => closeAs(DealStatus.Lost)}
                />
              </>
            )}
            {d.actions.reopen && (
              <ActionTile
                icon={<RotateCcwIcon />}
                label={t("detail.reopen")}
                disabled={change.processing}
                onClick={reopen}
              />
            )}
            {d.actions.edit && (
              <ActionTileLink
                icon={<PencilIcon />}
                label={tc("actions.edit")}
                href={`${url}/edit`}
              />
            )}
            <ActionMenu label={tc("actions.more")} aria-label={t("detail.moreActions")}>
              <DropdownMenuContent align="end">
                <DropdownMenuGroup>
                  <DropdownMenuItem render={<Link href={`/deals/create?from=${d.id}`} />}>
                    <CopyIcon />
                    {tc("actions.duplicate")}
                  </DropdownMenuItem>
                  <DropdownMenuItem
                    variant="destructive"
                    onClick={() =>
                      confirm({
                        title: t("detail.deleteTitle"),
                        description: t("detail.deleteDescription"),
                        confirm: tc("actions.delete"),
                        destructive: true,
                        onConfirm: () => router.delete(url),
                      })
                    }
                  >
                    <Trash2Icon />
                    {tc("actions.delete")}
                  </DropdownMenuItem>
                </DropdownMenuGroup>
              </DropdownMenuContent>
            </ActionMenu>
          </ActionTiles>
        }
      >
        <div className="mt-2 flex flex-wrap items-baseline gap-x-3 gap-y-1 text-sm">
          {d.status !== DealStatus.Open && (
            <span
              className={cn(
                "rounded-sm px-2 text-xs uppercase",
                d.status === DealStatus.Won
                  ? "bg-primary text-primary-foreground"
                  : "bg-destructive text-destructive-foreground",
              )}
            >
              {t(`status.${d.status}`)} {date(d.closed_on)}
            </span>
          )}
          {d.amount !== null && (
            <span className="text-muted-foreground">
              <span className="sr-only">{t("detail.value")} </span>
              {d.currency !== d.local_currency && d.amount_local !== null ? (
                <Tooltip>
                  <TooltipTrigger render={<span className="tabular-nums" />}>
                    {money(d.amount, d.currency)}
                  </TooltipTrigger>
                  <TooltipContent>{money(d.amount_local, d.local_currency)}</TooltipContent>
                </Tooltip>
              ) : (
                <span className="tabular-nums">{money(d.amount, d.currency)}</span>
              )}
            </span>
          )}
          <span>
            {d.owner_name && (
              <>
                <span className="sr-only">{t("detail.owner")} </span>
                <span>{d.owner_name}</span>{" "}
                <span className="text-muted-foreground">&amp;</span>{" "}
              </>
            )}
            <Link href={`/contacts/${d.contact_id}`} className="text-foreground hover:link-mark">
              <span className="sr-only">{t("detail.subject")} </span>
              {d.contact_name}
            </Link>
          </span>
        </div>
      </DocumentHeader>

      <section className={cn(inner, "border-t py-6")}>
        <DealStageTracker deal={d} pending={change.processing} onPick={moveTo} />
      </section>

      <Separator />
      <SectionTitle>{t("nextStep.title")}</SectionTitle>
      <section aria-label={t("nextStep.title")} className={cn(inner, "pb-6")}>
        <DealNextStepPanel deal={d} />
      </section>

      {d.estimates.length > 0 && (
        <>
          <Separator />
          <SectionTitle>{te("deal.title")}</SectionTitle>
          <section className={cn(inner, "pb-6")}>
            <DealEstimates estimates={d.estimates} />
          </section>
        </>
      )}

      <Separator />
      <SectionTitle>{t("history.title")}</SectionTitle>
      <section aria-label={t("history.title")} className={cn(inner, "pb-6")}>
        <DealHistory deal={d} />
      </section>
    </Panel>
  );
}
