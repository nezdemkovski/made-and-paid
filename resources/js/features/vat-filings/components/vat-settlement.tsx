import { useForm } from "@inertiajs/react";
import { useTranslation } from "react-i18next";

import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { FieldError } from "@/components/ui/field";
import { useAccess } from "@/features/navigation/lib/shell-props";
import { Section } from "@/types/shared";
import type { VatPeriodSummary } from "@/types/vat";

const fields = ["coefficient", "previous_base", "previous_claim", "adjustment"] as const;

export function VATSettlement({ period: p }: { period: VatPeriodSummary }) {
  const { t } = useTranslation("vat");
  const access = useAccess();
  const form = useForm({
    period: p.code,
    clear: false,
    ...(p.settlement ?? {
      coefficient: "",
      previous_base: "",
      previous_claim: "",
      adjustment: "0",
    }),
  });
  if (!p.can_settle || !access.writes(Section.Reports)) return null;
  function save(clear: boolean) {
    form.transform((data) => (clear ? { ...data, ...p.settlement, clear } : data));
    form.put(`/vat-statements/${p.year}/settlement`, { preserveScroll: true });
  }
  return (
    <details className="mt-3 px-2 text-sm">
      <summary className="cursor-pointer font-medium">{t("settlement.label")}</summary>
      <form
        className="mt-2 grid gap-2"
        onSubmit={(event) => {
          event.preventDefault();
          save(false);
        }}
      >
        <p className="text-muted-foreground">{t("settlement.hint")}</p>
        {fields.map((name) => (
          <label key={name} className="flex flex-wrap items-center justify-between gap-2">
            {t(`settlement.${name}`)}
            <Input
              id={`settlement-${p.code}-${name}`}
              required
              className="w-36 text-right"
              value={form.data[name]}
              aria-invalid={!!form.errors[name]}
              onChange={(event) => form.setData(name, event.target.value)}
            />
          </label>
        ))}
        <div className="flex gap-2">
          <Button type="submit" size="sm" disabled={form.processing}>
            {t("settlement.save")}
          </Button>
          {p.settlement && (
            <Button
              type="button"
              size="sm"
              variant="secondary"
              disabled={form.processing}
              onClick={() => save(true)}
            >
              {t("settlement.clear")}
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
