import { useTranslation } from "react-i18next";

import { EmptyNotice } from "@/components/common/empty-notice";
import { Pagination } from "@/components/common/pagination";
import { Cat } from "@/components/layout/cats";
import { PageHeader, Panel } from "@/components/layout/page";
import { InvoiceRow } from "@/features/invoices/components/invoice-row";
import { reportHref } from "@/features/reports/lib/search";
import { useLocalCurrency } from "@/features/navigation/lib/shell-props";
import { money } from "@/lib/format";
import type { VatThresholdInvoices } from "@/types/reports";
import { VatThresholdList } from "@/types/reports";

interface Props {
  threshold: VatThresholdInvoices;
}

export default function VatThreshold({ threshold: data }: Props) {
  const localCurrency = useLocalCurrency();
  const { t } = useTranslation("reports");
  const year = data.year;
  const title =
    data.list === VatThresholdList.TotalInvoices ? t("vat.listTotal") : t("vat.listCounted");
  return (
    <Panel>
      <PageHeader parentHref={reportHref("/reports", { year })} title={title} />
      {data.invoices.data.length ? (
        <div role="list" aria-label={title} className="border-y">
          {data.invoices.data.map((i) => (
            <div role="listitem" key={i.id}>
              <InvoiceRow i={i} />
            </div>
          ))}
          <div className="flex items-center justify-end gap-6 border-t px-2 py-3 font-bold md:px-8 lg:px-16">
            <span>{t("vat.listSum")}</span>
            <span className="tabular-nums md:w-32 md:text-right">
              {money(data.total, localCurrency)}
            </span>
            <span className="hidden w-8 md:block" />
          </div>
        </div>
      ) : (
        <EmptyNotice cat={Cat.Counting} title={t("vat.listEmpty", { year })} />
      )}
      <Pagination links={data.invoices.links} />
    </Panel>
  );
}
