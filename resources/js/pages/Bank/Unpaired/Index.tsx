import { Link } from "@inertiajs/react";
import { Trans, useTranslation } from "react-i18next";

import { Segmented } from "@/components/common/segmented";
import { CatSpot } from "@/components/common/cat-spot";
import { Cat } from "@/components/layout/cats";
import { inner, PageHeader, Panel } from "@/components/layout/page";
import { Empty, EmptyDescription, EmptyHeader, EmptyTitle } from "@/components/ui/empty";
import { MovementTable } from "@/features/bank/components/movement-table";
import { useListFilters } from "@/lib/list-filters";
import { cn } from "cn";
import type { Movement } from "@/types/bank";
import { PaymentDirection } from "@/types/todos";

interface Props {
  movements: Movement[];
  filters: { direction?: PaymentDirection };
}

const DirectionTab = { All: "all", ...PaymentDirection } as const;
type DirectionTab = (typeof DirectionTab)[keyof typeof DirectionTab];

export default function Index({ movements, filters }: Props) {
  const { t } = useTranslation("todos");
  const tab: DirectionTab = filters.direction ?? DirectionTab.All;
  const { visit } = useListFilters<Props["filters"] & { q?: string }>("/bank/unpaired", filters);
  return (
    <Panel>
      <PageHeader title={t("titles.unpaired_payments")} />
      <div className={cn(inner, "py-2 md:py-4")}>
        <Segmented<DirectionTab>
          size="sm"
          aria-label={t("titles.unpaired_payments")}
          value={tab}
          onChange={(direction) =>
            visit({ direction: direction === DirectionTab.All ? undefined : direction })
          }
          options={[
            { value: DirectionTab.All, label: t("tabs.all") },
            { value: DirectionTab.Incoming, label: t("tabs.incoming") },
            { value: DirectionTab.Outgoing, label: t("tabs.outgoing") },
          ]}
        />
        {movements.length === 0 ? (
          <Empty className="my-6">
            <EmptyHeader>
              <CatSpot src={Cat.Resting} />
              <EmptyTitle>{t("empty.unpaired_payments")}</EmptyTitle>
              <EmptyDescription>
                <Trans
                  t={t}
                  i18nKey="empty.unpaired_paymentsText"
                  components={{ pairing: <Link href="/bank/accounts" /> }}
                />
              </EmptyDescription>
            </EmptyHeader>
          </Empty>
        ) : (
          <MovementTable movements={movements} showAccount />
        )}
      </div>
    </Panel>
  );
}
