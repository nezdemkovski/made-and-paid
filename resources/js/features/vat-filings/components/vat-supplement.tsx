import { useForm } from "@inertiajs/react";
import { useTranslation } from "react-i18next";

import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { FieldError } from "@/components/ui/field";
import { useAccess } from "@/features/navigation/lib/shell-props";
import { Section } from "@/types/shared";
import type { VatPeriodSummary } from "@/types/vat";

const fields = [
  "import_standard_base",
  "import_standard_tax",
  "import_reduced_base",
  "import_reduced_tax",
  "vehicle_base",
  "vehicle_tax",
  "additional_tax",
  "customs_base",
  "customs_claim",
  "standard_base",
  "standard_claim",
  "reduced_base",
  "reduced_claim",
  "correction",
  "asset_change",
] as const;

export function VATSupplement({ period: p }: { period: VatPeriodSummary }) {
  const { t } = useTranslation("vat");
  const access = useAccess();
  const form = useForm({
    period: p.code,
    clear: false,
    ...(p.supplement ?? {
      import_standard_base: "0",
      import_standard_tax: "0",
      import_reduced_base: "0",
      import_reduced_tax: "0",
      vehicle_base: "0",
      vehicle_tax: "0",
      additional_tax: "0",
      customs_base: "0",
      customs_claim: "0",
      standard_base: "0",
      standard_claim: "0",
      reduced_base: "0",
      reduced_claim: "0",
      correction: "0",
      asset_change: "0",
    }),
  });
  if (!p.can_supplement || !access.writes(Section.Reports)) return null;
  function save(clear: boolean) {
    form.transform((data) => (clear ? { ...data, ...p.supplement, clear } : data));
    form.put(`/vat-statements/${p.year}/supplement`, { preserveScroll: true });
  }
  return (
    <details className="mt-3 px-2 text-sm">
      <summary className="cursor-pointer font-medium">{t("supplement.label")}</summary>
      <form
        className="mt-2 grid gap-2"
        onSubmit={(event) => {
          event.preventDefault();
          save(false);
        }}
      >
        <p className="text-muted-foreground">{t("supplement.hint")}</p>
        {fields.map((name) => (
          <label key={name} className="flex flex-wrap items-center justify-between gap-2">
            {t(`supplement.${name}`)}
            <Input
              id={`supplement-${p.code}-${name}`}
              required
              inputMode="numeric"
              pattern="-?[0-9]{1,14}"
              className="w-36 text-right"
              value={form.data[name]}
              aria-invalid={!!form.errors[name]}
              onChange={(event) => form.setData(name, event.target.value)}
            />
          </label>
        ))}
        <div className="flex gap-2">
          <Button type="submit" size="sm" disabled={form.processing}>
            {t("supplement.save")}
          </Button>
          {p.supplement && (
            <Button
              type="button"
              size="sm"
              variant="secondary"
              disabled={form.processing}
              onClick={() => save(true)}
            >
              {t("supplement.clear")}
            </Button>
          )}
        </div>
        {Object.values(form.errors).map((error, i) => (
          <FieldError key={i}>{error}</FieldError>
        ))}
      </form>
    </details>
  );
}
