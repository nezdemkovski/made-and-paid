import { useForm } from "@inertiajs/react";
import { useTranslation } from "react-i18next";

import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { FieldError } from "@/components/ui/field";
import { decimalString } from "@/lib/amount";
import { useAccess } from "@/features/navigation/lib/shell-props";
import { Section } from "@/types/shared";
import type { VatPeriodSummary } from "@/types/vat";

export function TravellerRefunds({ period: p }: { period: VatPeriodSummary }) {
  const { t } = useTranslation("vat");
  const access = useAccess();
  const form = useForm({ month: p.month, amount: p.traveller_refunds });
  if (!p.can_record_refunds || !access.writes(Section.Reports)) return null;
  const id = `refunds-${p.code}`;
  return (
    <details className="mt-3 px-2 text-sm">
      <summary className="cursor-pointer font-medium">{t("refunds.edit")}</summary>
      <form
        className="mt-2 flex flex-wrap items-center gap-2"
        onSubmit={(event) => {
          event.preventDefault();
          form.transform((data) => ({ ...data, amount: decimalString(data.amount, "") }));
          form.put(`/vat-statements/${p.year}/traveller-refunds`, { preserveScroll: true });
        }}
      >
        <p className="w-full text-muted-foreground" id={`${id}-hint`}>
          {t("refunds.hint")}
        </p>
        <label htmlFor={id}>{t("refunds.amount")}</label>
        <Input
          id={id}
          aria-describedby={`${id}-hint`}
          required
          inputMode="decimal"
          className="w-36 text-right"
          value={form.data.amount}
          aria-invalid={!!form.errors.amount}
          onChange={(e) => form.setData("amount", e.target.value)}
        />
        <Button type="submit" size="sm" disabled={form.processing}>
          {t("refunds.save")}
        </Button>
        {form.recentlySuccessful && <span role="status">{t("refunds.saved")}</span>}
        {(form.errors.amount || form.errors.month) && (
          <FieldError>{form.errors.amount || form.errors.month}</FieldError>
        )}
      </form>
    </details>
  );
}
