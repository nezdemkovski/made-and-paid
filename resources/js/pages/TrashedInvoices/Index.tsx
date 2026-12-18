import { useTranslation } from "react-i18next";

import { TrashList } from "@/components/common/trash-list";
import { PageHeader, Panel } from "@/components/layout/page";
import type { InvoiceListItem } from "@/types/invoices";
import { ListKind } from "@/types/lists";
import type { Paginator } from "@/types/shared";

interface Props {
  invoices: Paginator<InvoiceListItem>;
}

export default function Index({ invoices }: Props) {
  const { t } = useTranslation("invoices");
  const { t: tc } = useTranslation();
  return (
    <Panel>
      <PageHeader title={t("trash.title")} />
      <TrashList
        kind={ListKind.Invoices}
        paginator={invoices}
        item={(i) => ({
          id: i.id,
          number: i.number ?? tc("status.draft"),
          party: i.client_name,
          total: i.total,
          currency: i.currency,
          deletedAt: i.deleted_at,
          canRestore: i.actions.restore,
        })}
      />
    </Panel>
  );
}
