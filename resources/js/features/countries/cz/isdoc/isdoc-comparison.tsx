import { useTranslation } from "react-i18next";

import { Alert, AlertDescription } from "@/components/ui/alert";
import { money } from "@/lib/format";
import type { ExpensePreview, IsdocTotals } from "@/types/expenses";

export function IsdocComparison({
  isdoc,
  totals,
  currency,
}: {
  isdoc: IsdocTotals;
  totals: ExpensePreview;
  currency: string;
}) {
  const { t } = useTranslation("expenses");
  return (
    <Alert variant={totals.isdoc_mismatch ? "destructive" : "default"}>
      <AlertDescription>
        {totals.isdoc_mismatch ? (
          <>
            <p>{t("inbox.mismatch")}</p>
            {isdoc.total !== null && (
              <div>
                {t("inbox.checkTotal", {
                  source: money(isdoc.total, isdoc.currency),
                  calculated: money(totals.total, currency),
                })}
              </div>
            )}
            {isdoc.vat_total !== null && (
              <div>
                {t("inbox.checkVat", {
                  source: money(isdoc.vat_total, isdoc.currency),
                  calculated: money(totals.vat_total, currency),
                })}
              </div>
            )}
          </>
        ) : (
          t("inbox.prefilled")
        )}
      </AlertDescription>
    </Alert>
  );
}
