import { useTranslation } from "react-i18next";

import { TrashList } from "@/components/common/trash-list";
import { PageHeader, Panel } from "@/components/layout/page";
import type { EstimateListItem } from "@/types/estimates";
import { ListKind } from "@/types/lists";
import type { Paginator } from "@/types/shared";

interface Props {
  estimates: Paginator<EstimateListItem>;
}

export default function Index({ estimates }: Props) {
  const { t } = useTranslation("estimates");
  return (
    <Panel>
      <PageHeader title={t("trash.title")} />
      <TrashList
        kind={ListKind.Estimates}
        paginator={estimates}
        emptyText={t("trash.emptyText")}
        item={(e) => ({
          id: e.id,
          number: e.number ?? t("status.draft"),
          party: e.client_name,
          total: e.total,
          currency: e.currency,
          deletedAt: e.deleted_at,
        })}
      />
    </Panel>
  );
}
