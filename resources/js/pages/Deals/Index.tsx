import { useTranslation } from "react-i18next";

import { EmptyNotice } from "@/components/common/empty-notice";
import { Cat } from "@/components/layout/cats";
import { Panel } from "@/components/layout/page";
import { ClosedDealList, DealTable } from "@/features/deals/components/deal-table";
import type { DealListItem } from "@/types/deals";
import { DealStatus } from "@/types/deals";

interface Props {
  deals: DealListItem[];
  status: DealStatus;
}

export default function Index({ deals, status }: Props) {
  const { t } = useTranslation("deals");
  return (
    <Panel>
      {deals.length === 0 ? (
        <EmptyNotice
          cat={status === DealStatus.Lost ? Cat.Resting : Cat.Goals}
          title={t(`closed.${status}Empty`)}
        />
      ) : status === DealStatus.Open ? (
        <DealTable deals={deals} showStage />
      ) : (
        <ClosedDealList deals={deals} showStage={status === DealStatus.Lost} />
      )}
    </Panel>
  );
}
