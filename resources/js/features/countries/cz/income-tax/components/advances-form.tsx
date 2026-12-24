import { LiveSettingsEditor, SettingsForm } from "@/features/settings/components/settings-form";
import { FlatTaxBand } from "@/types/taxes";
import { useState } from "react";
import { useCanLeave } from "@/features/settings/lib/pending-changes";
import { router, Link, useForm } from "@inertiajs/react";
import { useTranslation } from "react-i18next";

import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Checkbox } from "@/components/ui/checkbox";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { NativeSelect, NativeSelectOption } from "@/components/ui/native-select";
import { useLocalCurrency } from "@/features/navigation/lib/shell-props";
import { money, monthName } from "@/lib/format";
import { taxYearDetails } from "@/features/countries/cz/income-tax/lib/taxes";
import type { TaxYear } from "@/types/taxes";
import { AccountingType } from "@/types/taxes";

type Row = {
  month: number;
  social: string;
  health: string;
  income_tax: string;
  side_activity: boolean;
  inactive: boolean;
  insured_leave: boolean;
  health_minimum: boolean;
  health_advance_waived: boolean;
  pension_discount: boolean;
  outside_flat_tax: boolean;
};

type Values = {
  reduced_social_insurance: boolean;
  voluntary_social_insurance: boolean;
  employment_social_base: string;
  eet_off: boolean;
  advances: Row[];
};

const initialAmount = (amount: string) => (/^0+(?:\.0+)?$/.test(amount) ? "" : amount);

const flags = [
  { field: "side_activity", label: "side" },
  { field: "inactive", label: "inactive" },
  { field: "insured_leave", label: "insuredLeave" },
] as const;

function initialValues(data: TaxYear): Values {
  return {
    reduced_social_insurance: data.reduced_social_insurance,
    voluntary_social_insurance: data.voluntary_social_insurance,
    employment_social_base: initialAmount(data.employment_social_base),
    eet_off: data.eet_off,
    advances: data.advances.map((a) => ({
      month: a.month,
      social: initialAmount(a.social),
      health: initialAmount(a.health),
      income_tax: initialAmount(a.income_tax),
      side_activity: a.side_activity,
      inactive: a.inactive ?? false,
      insured_leave: a.insured_leave ?? false,
      health_minimum: a.health_minimum ?? true,
      health_advance_waived: a.health_advance_waived ?? false,
      pension_discount: a.pension_discount ?? false,
      outside_flat_tax: a.outside_flat_tax ?? false,
    })),
  };
}

export function AdvancesForm({ data }: { data: TaxYear }) {
  const values = initialValues(data);
  return (
    <LiveSettingsEditor key={data.year} value={values}>
      <Editor data={data} values={values} />
    </LiveSettingsEditor>
  );
}

function Editor({ data, values }: { data: TaxYear; values: ReturnType<typeof initialValues> }) {
  const localCurrency = useLocalCurrency();
  const { t } = useTranslation("taxes");
  const { constants: c, social_prefill, health_prefill, eet_off_bands } = taxYearDetails(data);
  const canLeave = useCanLeave();
  const form = useForm(values);
  const flat = data.accounting_type === AccountingType.FlatTax;
  const reduced = form.data.reduced_social_insurance;
  const rows = form.data.advances;
  const [socialOverride, setSocialOverride] = useState<string | null>(null);
  const [prefillHealth, setPrefillHealth] = useState(health_prefill.with_minimum);
  const healthPrefill = (r: Row) =>
    r.health_minimum ? health_prefill.with_minimum : health_prefill.without_minimum;
  const [from, setFrom] = useState("1");
  const socialPrefill = (month: number) => {
    const prefill = social_prefill[month - 1]!;
    return reduced ? prefill.reduced : prefill.normal;
  };
  const set = (month: number, patch: Partial<Row>) =>
    form.setData(
      "advances",
      rows.map((r) => (r.month === month ? { ...r, ...patch } : r)),
    );

  return (
    <SettingsForm
      form={form}
      className="min-w-0"
      label={t("advances.save")}
      onReset={() => {
        setSocialOverride(null);
        setPrefillHealth(c.min_health);
        setFrom("1");
      }}
      onSave={(done) => {
        form.transform((v) => ({
          ...v,
          employment_social_base: v.employment_social_base || "0",
          advances: v.advances.map((r) => ({
            ...r,
            social: r.social || "0",
            health: r.health || "0",
            income_tax: r.income_tax || "0",
          })),
        }));
        form.put(`/settings/taxes/${data.year}/advances`, {
          preserveScroll: true,
          onSuccess: done,
        });
      }}
    >
      <div className="mx-auto flex max-w-4xl flex-col gap-4">
        {data.accounting_type === AccountingType.FlatRate && !data.flat_rate && (
          <p className="text-sm">
            {t("advances.flatRateMissing")}{" "}
            <Link
              href="/settings/taxes/profile"
              onBefore={() => canLeave(() => router.visit("/settings/taxes/profile"))}
            >
              {t("advances.change")}
            </Link>
          </p>
        )}
        {!flat && c.min_reduced_social !== null && (
          <div className="flex items-start gap-2">
            <Checkbox
              id="reduced"
              checked={reduced}
              onCheckedChange={(on) => {
                form.setData("reduced_social_insurance", on);
                setSocialOverride(null);
              }}
            />
            <div className="flex flex-col gap-1">
              <Label htmlFor="reduced">{t("advances.reduced")}</Label>
              <details className="text-sm">
                <summary className="cursor-pointer font-medium text-primary">
                  {t("advances.eligibility")}
                </summary>
                <p className="mt-2 max-w-prose leading-relaxed text-muted-foreground">
                  {t("advances.reducedHint", {
                    year: data.year,
                    base: money(c.min_reduced_social_base ?? "0", localCurrency),
                    advance: money(c.min_reduced_social ?? "0", localCurrency),
                  })}
                </p>
              </details>
            </div>
          </div>
        )}
        {data.accounting_type !== AccountingType.FlatTax ? (
          <div className="flex flex-wrap items-end gap-4">
            <Label>
              <Checkbox
                checked={form.data.voluntary_social_insurance}
                onCheckedChange={(on) => form.setData("voluntary_social_insurance", on)}
              />
              {t("advances.voluntarySocial")}
            </Label>
            <Label className="flex flex-col">
              {t("advances.employmentBase")}
              <Input
                type="number"
                min={0}
                step="0.01"
                value={form.data.employment_social_base}
                onChange={(e) => form.setData("employment_social_base", e.target.value)}
              />
            </Label>
          </div>
        ) : eet_off_bands.includes(data.flat_tax_band ?? FlatTaxBand.First) ? (
          <Label>
            <Checkbox
              checked={form.data.eet_off}
              onCheckedChange={(on) => form.setData("eet_off", on)}
            />
            {t("advances.eetOff")}
          </Label>
        ) : null}
        {!flat && (
          <Alert>
            <AlertTitle>{t("advances.prefillTitle")}</AlertTitle>
            <AlertDescription>
              <div className="flex flex-wrap items-end gap-3">
                <Label className="flex flex-col">
                  {t("advances.social")}
                  <Input
                    type="number"
                    min={0}
                    className="w-32"
                    value={socialOverride ?? socialPrefill(Number(from))}
                    onChange={(e) => setSocialOverride(e.target.value)}
                  />
                </Label>
                <Label className="flex flex-col">
                  {t("advances.health")}
                  <Input
                    type="number"
                    min={0}
                    className="w-32"
                    value={prefillHealth}
                    onChange={(e) => setPrefillHealth(e.target.value)}
                  />
                </Label>
                <Label className="flex flex-col">
                  {t("advances.validFrom")}
                  <NativeSelect value={from} onChange={(e) => setFrom(e.target.value)}>
                    {Array.from({ length: 12 }, (_, i) => (
                      <NativeSelectOption key={i} value={i + 1}>
                        {monthName(i + 1)}
                      </NativeSelectOption>
                    ))}
                  </NativeSelect>
                </Label>
                <Button
                  type="button"
                  variant="outline"
                  onClick={() =>
                    form.setData(
                      "advances",
                      rows.map((r) =>
                        r.month >= Number(from) && !r.inactive
                          ? {
                              ...r,
                              social: r.insured_leave
                                ? r.social
                                : (socialOverride ?? socialPrefill(r.month)),
                              health:
                                r.health_advance_waived || healthPrefill(r) === null
                                  ? r.health
                                  : prefillHealth,
                            }
                          : r,
                      ),
                    )
                  }
                >
                  {t("advances.prefill")}
                </Button>
                <p className="w-full text-muted-foreground">
                  {t("advances.minimums", {
                    social: money(socialPrefill(Number(from)), localCurrency),
                    health: money(c.min_health, localCurrency),
                  })}
                </p>
              </div>
            </AlertDescription>
          </Alert>
        )}

        {!flat && <p className="text-sm text-muted-foreground">{t("advances.exceptions")}</p>}
        <div className="@container">
          <div
            aria-hidden
            className="sticky top-0 z-10 hidden items-end gap-3 border-b bg-surface px-2 py-3 text-sm font-bold @3xl:grid @3xl:grid-cols-[6rem_repeat(3,minmax(0,1fr))_5rem_5rem_8rem]"
          >
            <span />
            <span>{t("advances.social")}</span>
            <span>{t("advances.health")}</span>
            <span>{t("advances.incomeTax")}</span>
            {flat ? (
              <span className="col-span-3">{t("advances.outsideFlat")}</span>
            ) : (
              <>
                {" "}
                <span className="text-center">{t("advances.side")}</span>
                <span className="text-center">{t("advances.inactive")}</span>
                <span className="text-center">{t("advances.insuredLeave")}</span>
              </>
            )}
          </div>
          {rows.map((r) => {
            const month = monthName(r.month);
            return (
              <fieldset
                key={r.month}
                className="grid min-w-0 grid-cols-2 items-center gap-3 border-b px-1 py-4 last:border-b-0 focus-within:bg-highlight/40 @md:grid-cols-3 @3xl:grid-cols-[6rem_repeat(3,minmax(0,1fr))_5rem_5rem_8rem] @3xl:px-2 @3xl:py-2"
              >
                <legend className="sr-only">{month}</legend>
                <span className="col-span-full font-bold @3xl:col-span-1">{month}</span>
                {(["social", "health", "income_tax"] as const).map((field) => {
                  const label = field === "income_tax" ? "incomeTax" : field;
                  if (field === "income_tax" && !data.income_tax_months.includes(r.month))
                    return <span key={field} className="hidden @3xl:block" />;
                  return (
                    <label key={field} className="grid min-w-0 gap-1 text-sm">
                      <span className="@3xl:sr-only">{t(`advances.${label}`)}</span>
                      <Input
                        type="number"
                        min={0}
                        step="0.01"
                        aria-label={t(`advances.${label}For`, { month })}
                        value={r[field]}
                        onChange={(event) => set(r.month, { [field]: event.target.value })}
                      />
                    </label>
                  );
                })}
                {flat ? (
                  <Label className="col-span-full @3xl:col-span-3">
                    <Checkbox
                      checked={r.outside_flat_tax}
                      aria-label={t("advances.outsideFlatFor", { month })}
                      onCheckedChange={(checked) => set(r.month, { outside_flat_tax: checked })}
                    />
                    <span className="@3xl:sr-only">{t("advances.outsideFlat")}</span>
                  </Label>
                ) : (
                  flags.map(({ field, label }) => (
                    <Label
                      key={field}
                      className="col-span-full @3xl:col-span-1 @3xl:justify-center"
                    >
                      <Checkbox
                        aria-label={t(`advances.${label}For`, { month })}
                        checked={r[field]}
                        disabled={field !== "inactive" && r.inactive}
                        onCheckedChange={(checked) => set(r.month, { [field]: checked })}
                      />
                      <span className="@3xl:sr-only">{t(`advances.${label}`)}</span>
                    </Label>
                  ))
                )}
                {!flat && !r.inactive && (
                  <div className="col-span-full flex flex-wrap gap-3 @3xl:col-start-2">
                    <Label>
                      <Checkbox
                        checked={r.health_minimum}
                        aria-label={t("advances.healthMinimumFor", { month })}
                        onCheckedChange={(checked) => set(r.month, { health_minimum: checked })}
                      />
                      {t("advances.healthMinimum")}
                    </Label>
                    {healthPrefill(r) !== null && (
                      <Label>
                        <Checkbox
                          checked={r.health_advance_waived}
                          aria-label={t("advances.healthWaiverFor", { month })}
                          onCheckedChange={(checked) =>
                            set(r.month, { health_advance_waived: checked })
                          }
                        />
                        {t("advances.healthWaiver")}
                      </Label>
                    )}
                    <Label>
                      <Checkbox
                        checked={r.pension_discount}
                        aria-label={t("advances.pensionClaimFor", { month })}
                        onCheckedChange={(checked) => set(r.month, { pension_discount: checked })}
                      />
                      {t("advances.pensionClaim")}
                    </Label>
                  </div>
                )}
              </fieldset>
            );
          })}
        </div>
      </div>
    </SettingsForm>
  );
}
