import { useCanLeave } from "@/features/settings/lib/pending-changes";
import { Deferred, Link, router } from "@inertiajs/react";
import { useTranslation } from "react-i18next";

import { Skeleton } from "@/components/ui/skeleton";
import { AdvancesForm } from "@/features/countries/cz/income-tax/components/advances-form";
import { DeductionsForm } from "@/features/countries/cz/income-tax/components/deductions-form";
import { TaxOverview } from "@/features/countries/cz/income-tax/components/tax-overview";
import { TaxHeader } from "@/features/countries/cz/income-tax/components/tax-header";
import { taxesHref } from "@/features/countries/cz/income-tax/lib/links";
import { NativeSelect, NativeSelectOption } from "@/components/ui/native-select";
import { TaxTab } from "@/types/taxes";
import { useLocalCurrency } from "@/features/navigation/lib/shell-props";
import type { TaxEstimate, TaxYear } from "@/types/taxes";

interface Props {
  taxYear: TaxYear | Pick<TaxYear, "year" | "years">;
  estimate?: TaxEstimate;
  tab: TaxTab;
}

export default function Index({ taxYear: data, estimate, tab }: Props) {
  const { t } = useTranslation("taxes");
  const currency = useLocalCurrency();
  const year = data.year;
  const canLeave = useCanLeave();
  if (!("constants" in data)) {
    return (
      <>
        <TaxHeader tab={tab} />
        <section className="grid gap-3">
          <h2 className="font-bold">{t("unsupportedYear", { year })}</h2>
          <p>{t("availableYears")}</p>
          <div className="flex flex-wrap gap-4">
            {data.years.map((y) => (
              <Link
                key={y}
                href={taxesHref(y, tab)}
                className="font-semibold text-primary hover:link-mark"
              >
                {y}
              </Link>
            ))}
          </div>
        </section>
      </>
    );
  }
  return (
    <>
      <TaxHeader tab={tab} />
      <div className="mb-10 grid items-start gap-4 md:grid-cols-[auto_1fr] md:gap-6">
        <label className="flex items-center gap-3 text-sm font-semibold md:flex-col md:items-start md:gap-2">
          {t("yearTabs")}
          <NativeSelect
            value={year}
            onChange={(e) => {
              const href = taxesHref(Number(e.target.value), tab);
              const change = () => router.visit(href);
              if (canLeave(change)) change();
            }}
          >
            {data.years.map((y) => (
              <NativeSelectOption key={y} value={y}>
                {y}
              </NativeSelectOption>
            ))}
          </NativeSelect>
        </label>
        <Deferred data="estimate" fallback={<Skeleton className="h-28 w-full" />}>
          {estimate ? <TaxOverview data={estimate} currency={currency} /> : null}
        </Deferred>
      </div>
      {tab === TaxTab.Deductions ? <DeductionsForm data={data} /> : <AdvancesForm data={data} />}
    </>
  );
}
