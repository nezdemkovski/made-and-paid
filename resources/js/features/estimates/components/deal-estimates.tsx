import { Link } from "@inertiajs/react";
import { useTranslation } from "react-i18next";

import { date, money } from "@/lib/format";
import type { DealEstimate } from "@/types/deals";

export function DealEstimates({ estimates }: { estimates: DealEstimate[] }) {
  const { t } = useTranslation("estimates");
  if (!estimates.length) {
    return <p className="text-sm text-muted-foreground">{t("deal.empty")}</p>;
  }
  return (
    <ul className="-mx-2 border-y md:-mx-8 lg:-mx-16">
      {estimates.map((e) => (
        <li
          key={e.id}
          className="flex items-center gap-4 border-b px-2 py-2.5 last:border-b-0 md:px-8 lg:px-16"
        >
          <Link href={`/estimates/${e.id}`} className="w-32 flex-none">
            {e.number ?? t("status.draft")}
          </Link>
          <span className="hidden w-28 flex-none text-muted-foreground md:block">
            {date(e.issued_on)}
          </span>
          <span className="flex-1">{t(`status.${e.status}`, { defaultValue: e.status })}</span>
          <span className="text-right tabular-nums">{money(e.subtotal, e.currency)}</span>
        </li>
      ))}
    </ul>
  );
}
