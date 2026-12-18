import type { ReportBasis, ReportPeriod, ReportVat } from "@/types/reports";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import { ChevronLeftIcon, ChevronRightIcon } from "@/components/icons";

import { NativeSelect, NativeSelectOption } from "@/components/ui/native-select";
import { Segmented } from "@/components/common/segmented";
import { Button } from "@/components/ui/button";
import { ButtonGroup } from "@/components/ui/button-group";
import { Input } from "@/components/ui/input";
import { useShellProps } from "@/features/navigation/lib/shell-props";
import type { ReportFilters } from "@/types/reports";

function YearField({ year, onChange }: { year: number; onChange: (year: number) => void }) {
  const { t } = useTranslation("reports");
  const { minYear, maxYear } = useShellProps();
  const [value, setValue] = useState(String(year));
  const submit = () => {
    const y = Number(value);
    if (Number.isInteger(y) && y >= minYear && y <= maxYear && y !== year) onChange(y);
    else setValue(String(year));
  };
  return (
    <Input
      aria-label={t("detail.year")}
      size="sm"
      className="w-20 text-center"
      inputMode="numeric"
      value={value}
      onChange={(e) => setValue(e.target.value)}
      onBlur={submit}
      onKeyDown={(e) => e.key === "Enter" && e.currentTarget.blur()}
    />
  );
}

export function YearPager({ year, onChange }: { year: number; onChange: (year: number) => void }) {
  const { t } = useTranslation("reports");
  const { minYear, maxYear } = useShellProps();
  return (
    <ButtonGroup>
      <Button
        variant="outline"
        size="icon-sm"
        aria-label={t("prevYear")}
        disabled={year <= minYear}
        onClick={() => onChange(year - 1)}
      >
        <ChevronLeftIcon />
      </Button>
      <YearField key={year} year={year} onChange={onChange} />
      <Button
        variant="outline"
        size="icon-sm"
        aria-label={t("nextYear")}
        disabled={year >= maxYear}
        onClick={() => onChange(year + 1)}
      >
        <ChevronRightIcon />
      </Button>
    </ButtonGroup>
  );
}

export function BasisSwitch({
  value,
  onChange,
  bases,
}: {
  value: ReportBasis;
  onChange: (basis: ReportBasis) => void;
  bases: readonly ReportBasis[];
}) {
  const { t } = useTranslation("reports");
  return (
    <NativeSelect
      aria-label={t("basis.label")}
      value={value}
      onChange={(e) => onChange(e.target.value as ReportBasis)}
    >
      {bases.map((option) => (
        <NativeSelectOption key={option} value={option}>
          {t(`basisTitle.${option}`)}
        </NativeSelectOption>
      ))}
    </NativeSelect>
  );
}

export function VatSwitch({
  value,
  onChange,
  options,
}: {
  value: ReportVat;
  onChange: (vat: ReportVat) => void;
  options: readonly ReportVat[];
}) {
  const { t } = useTranslation("reports");
  return (
    <NativeSelect
      aria-label={t("vatColumn.label")}
      value={value}
      onChange={(e) => onChange(e.target.value as ReportVat)}
    >
      {options.map((option) => (
        <NativeSelectOption key={option} value={option}>
          {t(`vatColumn.${option}`)}
        </NativeSelectOption>
      ))}
    </NativeSelect>
  );
}

export function ReportToolbar({
  filters,
  periods,
  bases,
  showPeriod = true,
  showYear = true,
  onChange,
}: {
  filters: ReportFilters;
  periods: readonly ReportPeriod[];
  bases: readonly ReportBasis[];
  showPeriod?: boolean;
  showYear?: boolean;
  onChange: (patch: Partial<ReportFilters>) => void;
}) {
  const { t } = useTranslation("reports");
  return (
    <div className="flex flex-wrap items-center justify-between gap-3">
      <div className="flex flex-wrap items-center gap-3">
        {showYear && <YearPager year={filters.year} onChange={(y) => onChange({ year: y })} />}
        {showPeriod && (
          <Segmented
            aria-label={t("period.label")}
            value={filters.period}
            onChange={(period) => onChange({ period })}
            options={periods.map((p) => ({ value: p, label: t(`period.${p}`) }))}
          />
        )}
      </div>
      <div className="flex flex-wrap items-center gap-4">
        <BasisSwitch
          value={filters.basis}
          bases={bases}
          onChange={(basis) => onChange({ basis })}
        />
      </div>
    </div>
  );
}
