import { useTranslation } from "react-i18next";

import { TrashList } from "@/components/common/trash-list";
import { PageHeader, Panel } from "@/components/layout/page";
import type { ExpenseView } from "@/types/expenses";
import { ListKind } from "@/types/lists";
import type { Paginator } from "@/types/shared";

interface Props {
  expenses: Paginator<ExpenseView>;
}

export default function Index({ expenses }: Props) {
  const { t } = useTranslation("expenses");
  return (
    <Panel>
      <PageHeader title={t("trash.title")} />
      <TrashList
        kind={ListKind.Expenses}
        paginator={expenses}
        item={(e) => ({
          id: e.id,
          number: e.number ?? t("draft.title"),
          party: e.supplier_name,
          total: e.total,
          currency: e.currency,
          deletedAt: e.deleted_at,
        })}
      />
    </Panel>
  );
}
