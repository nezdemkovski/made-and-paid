import { CheckIcon } from "@/components/icons";
import { useTranslation } from "react-i18next";

import { Button } from "@/components/ui/button";
import { cn } from "cn";
import type { DealDetail } from "@/types/deals";

const StageState = { Past: "past", Current: "current", Future: "future" } as const;

export function DealStageTracker({
  deal,
  pending,
  onPick,
}: {
  deal: DealDetail;
  pending: boolean;
  onPick: (stageId: number) => void;
}) {
  const { t } = useTranslation("deals");
  const current = deal.flow.stages.findIndex((s) => s.id === deal.deal_stage_id);
  return (
    <ol className="flex flex-col gap-2 md:flex-row" aria-label={t("detail.stages")}>
      {deal.flow.stages.map((s, i) => {
        const state =
          i < current ? StageState.Past : i === current ? StageState.Current : StageState.Future;
        return (
          <li key={s.id} className="flex-1">
            <Button
              variant={state === StageState.Current ? "default" : "outline"}
              disabled={pending || state === StageState.Current}
              focusableWhenDisabled={state === StageState.Current}
              aria-current={state === StageState.Current ? "step" : undefined}
              onClick={() => onPick(s.id)}
              className="h-full w-full flex-col items-start text-left whitespace-normal"
            >
              <span
                className={cn(
                  "text-xs uppercase opacity-80",
                  state === StageState.Past && "text-muted-foreground",
                )}
              >
                {t(`detail.stageState.${state}`)}
              </span>
              <span
                className={cn(
                  "flex items-center gap-1",
                  state === StageState.Past && "text-muted-foreground",
                )}
              >
                {state === StageState.Past && <CheckIcon className="size-4" />}
                {s.name}
              </span>
            </Button>
          </li>
        );
      })}
    </ol>
  );
}
