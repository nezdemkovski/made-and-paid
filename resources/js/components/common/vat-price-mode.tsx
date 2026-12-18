import { useTranslation } from "react-i18next";

import { Segmented } from "@/components/common/segmented";
import type { VatPriceMode } from "@/types/documents";

const LABELS = {
  without_vat: "vat.fromBase",
  from_total_with_vat: "vat.fromTotal",
} as const satisfies Record<VatPriceMode, string>;

export function VatPriceModeSwitch({
  value,
  modes,
  onChange,
}: {
  value: VatPriceMode;
  modes: VatPriceMode[];
  onChange: (mode: VatPriceMode) => void;
}) {
  const { t } = useTranslation();
  return (
    <div className="flex flex-wrap items-center gap-2 text-sm" title={t("vat.priceModeHint")}>
      <span className="text-muted-foreground">{t("vat.priceMode")}</span>
      <Segmented
        size="sm"
        aria-label={t("vat.priceMode")}
        value={value}
        onChange={onChange}
        options={modes.map((mode) => ({ value: mode, label: t(LABELS[mode]) }))}
      />
    </div>
  );
}
