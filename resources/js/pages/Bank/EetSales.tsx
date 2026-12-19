import { useTranslation } from "react-i18next";

import { Pagination } from "@/components/common/pagination";
import { EmptyNotice } from "@/components/common/empty-notice";
import { Cat } from "@/components/layout/cats";
import { inner, PageHeader, Panel } from "@/components/layout/page";
import { EetSalesTable } from "@/features/fiscalization/eet/components/eet-sales-table";
import { cn } from "cn";
import { useCatchUp } from "@/lib/live";
import { EetSaleStatus, type EetSaleView } from "@/types/eet";
import type { Paginator } from "@/types/shared";

interface Props {
  sales: Paginator<EetSaleView>;
}

export default function Sales({ sales }: Props) {
  const { t } = useTranslation("eet");
  useCatchUp(
    sales.data.some((item) => item.status === EetSaleStatus.Pending),
    ["sales"],
  );
  return (
    <Panel>
      <PageHeader title={t("sales.title")} />
      <div className={cn(inner, "py-8")}>
        {sales.data.length === 0 ? (
          <EmptyNotice cat={Cat.Counting} title={t("overview.noSales")} />
        ) : (
          <EetSalesTable sales={sales.data} />
        )}
      </div>
      <Pagination links={sales.links} />
    </Panel>
  );
}
