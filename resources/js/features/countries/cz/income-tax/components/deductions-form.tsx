import {
  LiveSettingsEditor,
  SettingsForm,
  SettingsSection,
} from "@/features/settings/components/settings-form";
import { useForm } from "@inertiajs/react";
import { HandCoinsIcon, PiggyBankIcon, PlusIcon, UsersIcon, XIcon } from "@/components/icons";
import { useTranslation } from "react-i18next";

import { FormRow } from "@/components/common/form-row";
import { Alert, AlertDescription } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Checkbox } from "@/components/ui/checkbox";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { NativeSelect, NativeSelectOption } from "@/components/ui/native-select";
import { Switch } from "@/components/ui/switch";
import { useLocalCurrency } from "@/features/navigation/lib/shell-props";
import { money } from "@/lib/format";
import { taxYearDetails } from "@/features/countries/cz/income-tax/lib/taxes";
import type { TaxChild, TaxYear } from "@/types/taxes";

const SIMPLE = ["gifts", "pension", "life_insurance", "long_term_care", "investment"] as const;
type Simple = (typeof SIMPLE)[number];
type Mortgage = { amount: string; months: number; acquired_after_2021: boolean };

const I18N_KEY = {
  gifts: "gifts",
  pension: "pension",
  life_insurance: "lifeInsurance",
  long_term_care: "longTermCare",
  investment: "investment",
} as const satisfies Record<Simple, string>;

const amounts = (list: string[]) => list.filter((v) => Number(v) > 0);

const MONTHS = Array.from({ length: 13 }, (_, i) => i);

function AmountList({
  id,
  label,
  hint,
  values,
  onChange,
}: {
  id: string;
  label: string;
  hint?: string;
  values: string[];
  onChange: (values: string[]) => void;
}) {
  const { t } = useTranslation("taxes");
  const { t: tc } = useTranslation();
  const list = values.length ? values : [""];
  return (
    <FormRow label={label} hint={hint}>
      <div className="flex flex-col gap-2">
        {list.map((v, i) => (
          <div key={i} className="flex items-center gap-2">
            <Input
              type="number"
              min={0}
              step="any"
              className="w-40"
              aria-label={`${label} ${i + 1}`}
              value={v}
              onChange={(e) => onChange(list.map((x, j) => (j === i ? e.target.value : x)))}
            />
            <span className="text-sm text-muted-foreground">Kč</span>
            {list.length > 1 && (
              <Button
                type="button"
                variant="ghost"
                size="icon-sm"
                aria-label={tc("actions.remove")}
                onClick={() => onChange(list.filter((_, j) => j !== i))}
              >
                <XIcon />
              </Button>
            )}
          </div>
        ))}
        <Button
          type="button"
          variant="link"
          size="inline"
          className="self-start"
          id={`${id}-add`}
          onClick={() => onChange([...list, ""])}
        >
          <PlusIcon data-icon="inline-start" />
          {t("deductions.add")}
        </Button>
      </div>
    </FormRow>
  );
}

function initialValues(data: TaxYear) {
  return {
    simple: {
      gifts: data.deductions.gifts,
      pension: data.deductions.pension,
      life_insurance: data.deductions.life_insurance,
      long_term_care: data.deductions.long_term_care,
      investment: data.deductions.investment,
    } as Record<Simple, string[]>,
    mortgages: (data.deductions.mortgages.length
      ? data.deductions.mortgages
      : [{ amount: "", months: 12, acquired_after_2021: false }]) as Mortgage[],
    basic: data.apply_basic_discount,
    spouseMonths: data.spouse_months,
    spouseHandicapped: data.spouse_handicapped_months,
    children: data.children as TaxChild[],
  };
}

export function DeductionsForm({ data }: { data: TaxYear }) {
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
  const { t: tc } = useTranslation();
  const c = taxYearDetails(data).constants;
  const form = useForm(values);
  type Data = typeof form.data;
  const setter =
    <K extends keyof Data>(key: K) =>
    (value: Data[K] | ((previous: Data[K]) => Data[K])) =>
      form.setData((d) => ({
        ...d,
        [key]: typeof value === "function" ? (value as (p: Data[K]) => Data[K])(d[key]) : value,
      }));
  const { simple, mortgages, basic, spouseMonths, spouseHandicapped, children } = form.data;
  const setSimple = setter("simple");
  const setMortgages = setter("mortgages");
  const setBasic = setter("basic");
  const setSpouseMonths = setter("spouseMonths");
  const setSpouseHandicapped = setter("spouseHandicapped");
  const setChildren = setter("children");
  form.transform((d) => ({
    deductions: {
      gifts: amounts(d.simple.gifts),
      pension: amounts(d.simple.pension),
      life_insurance: amounts(d.simple.life_insurance),
      long_term_care: amounts(d.simple.long_term_care),
      investment: amounts(d.simple.investment),
      mortgages: d.mortgages.filter((m) => Number(m.amount) > 0),
    },
    apply_basic_discount: d.basic,
    spouse_months: d.spouseMonths,
    spouse_handicapped_months: d.spouseHandicapped,
    children: d.children.map(({ months, handicapped }) => ({ months, handicapped })),
  }));
  const monthSelect = (
    value: number,
    onChange: (v: number) => void,
    label: string,
    id?: string,
    usedMonths = 0,
  ) => (
    <NativeSelect
      id={id}
      aria-label={label}
      value={String(value)}
      onChange={(e) => onChange(Number(e.target.value))}
    >
      {MONTHS.map((m) => (
        <NativeSelectOption key={m} value={m} disabled={m + usedMonths > 12}>
          {t("deductions.months", { count: m })}
        </NativeSelectOption>
      ))}
    </NativeSelect>
  );

  return (
    <SettingsForm
      form={form}
      onSave={(done) => {
        form.put(`/settings/taxes/${data.year}/deductions`, {
          preserveScroll: true,
          onSuccess: done,
        });
      }}
    >
      <SettingsSection title={t("deductions.deductible")} icon={HandCoinsIcon}>
        <Alert>
          <AlertDescription>{t("deductions.intro")}</AlertDescription>
        </Alert>
        <AmountList
          id="gifts"
          label={t("deductions.gifts")}
          hint={t("deductions.giftsHint")}
          values={simple.gifts}
          onChange={(gifts) => setSimple((s) => ({ ...s, gifts }))}
        />
        <FormRow
          label={t("deductions.mortgages")}
          hint={t("deductions.mortgagesHint", {
            cap: money(c.mortgage_cap, localCurrency),
            capAfter: money(c.mortgage_cap_after_2021, localCurrency),
          })}
        >
          <div className="flex flex-col gap-2">
            {mortgages.map((m, i) => (
              <div key={i} className="flex flex-wrap items-center gap-2">
                <Input
                  type="number"
                  min={0}
                  step="any"
                  className="w-40"
                  aria-label={`${t("deductions.mortgages")} ${i + 1}`}
                  value={m.amount}
                  onChange={(e) =>
                    setMortgages((l) =>
                      l.map((x, j) => (j === i ? { ...x, amount: e.target.value } : x)),
                    )
                  }
                />
                <span className="text-sm text-muted-foreground">{t("deductions.paidFor")}</span>
                {monthSelect(
                  m.months,
                  (months) =>
                    setMortgages((l) => l.map((x, j) => (j === i ? { ...x, months } : x))),
                  t("deductions.mortgageMonths", { n: i + 1 }),
                )}
                <div className="flex items-center gap-1.5">
                  <Checkbox
                    id={`mortgage-after-${i}`}
                    checked={m.acquired_after_2021}
                    onCheckedChange={(acquired_after_2021) =>
                      setMortgages((l) =>
                        l.map((x, j) => (j === i ? { ...x, acquired_after_2021 } : x)),
                      )
                    }
                  />
                  <Label htmlFor={`mortgage-after-${i}`}>{t("deductions.after2021")}</Label>
                </div>
                {mortgages.length > 1 && (
                  <Button
                    type="button"
                    variant="ghost"
                    size="icon-sm"
                    aria-label={tc("actions.remove")}
                    onClick={() => setMortgages((l) => l.filter((_, j) => j !== i))}
                  >
                    <XIcon />
                  </Button>
                )}
              </div>
            ))}
            <Button
              type="button"
              variant="link"
              size="inline"
              className="self-start"
              onClick={() =>
                setMortgages((l) => [...l, { amount: "", months: 12, acquired_after_2021: false }])
              }
            >
              <PlusIcon data-icon="inline-start" />
              {t("deductions.add")}
            </Button>
          </div>
        </FormRow>
      </SettingsSection>
      <SettingsSection title={t("deductions.savings")} icon={PiggyBankIcon}>
        <p className="text-sm text-muted-foreground">
          {t("deductions.savingsHint", {
            cap: money(c.savings_cap, localCurrency),
            threshold: money(c.pension_threshold, localCurrency),
          })}
        </p>
        {SIMPLE.filter((k) => k !== "gifts").map((k) => (
          <AmountList
            key={k}
            id={k}
            label={t(`deductions.${I18N_KEY[k]}`)}
            values={simple[k]}
            onChange={(amountsForField) => setSimple((s) => ({ ...s, [k]: amountsForField }))}
          />
        ))}
      </SettingsSection>
      <SettingsSection title={t("deductions.discounts")} icon={UsersIcon}>
        <FormRow
          label={t("deductions.basic")}
          htmlFor="basic"
          hint={t("deductions.basicHint", { amount: money(c.basic_discount, localCurrency) })}
        >
          <Switch id="basic" checked={basic} onCheckedChange={setBasic} />
        </FormRow>
        <FormRow
          label={t("deductions.spouse")}
          htmlFor="spouse"
          hint={t("deductions.spouseHint", {
            amount: money(c.spouse_discount, localCurrency),
            limit: money(c.spouse_income_limit, localCurrency),
          })}
        >
          {monthSelect(
            spouseMonths,
            setSpouseMonths,
            t("deductions.spouse"),
            "spouse",
            spouseHandicapped,
          )}
        </FormRow>
        <FormRow label={t("deductions.spouseHandicapped")} htmlFor="spouse-ztp">
          {monthSelect(
            spouseHandicapped,
            setSpouseHandicapped,
            t("deductions.spouseHandicapped"),
            "spouse-ztp",
            spouseMonths,
          )}
        </FormRow>
        <FormRow
          label={t("deductions.children")}
          hint={t("deductions.childrenHint", {
            first: money(c.child_benefits[0] ?? "0", localCurrency),
            second: money(c.child_benefits[1] ?? "0", localCurrency),
            third: money(c.child_benefits[2] ?? "0", localCurrency),
            bonusIncome: money(c.child_bonus_income, localCurrency),
          })}
        >
          <div className="flex flex-col gap-2">
            {children.map((child, i) => (
              <div key={i} className="flex flex-wrap items-center gap-2">
                <span className="w-16 text-sm">{t("deductions.child", { n: i + 1 })}</span>
                {monthSelect(
                  child.months,
                  (months) => setChildren((l) => l.map((x, j) => (j === i ? { ...x, months } : x))),
                  t("deductions.childMonths", { n: i + 1 }),
                )}
                <div className="flex items-center gap-1.5">
                  <Checkbox
                    id={`child-ztp-${i}`}
                    checked={child.handicapped}
                    onCheckedChange={(handicapped) =>
                      setChildren((l) => l.map((x, j) => (j === i ? { ...x, handicapped } : x)))
                    }
                  />
                  <Label htmlFor={`child-ztp-${i}`}>ZTP/P</Label>
                </div>
                <Button
                  type="button"
                  variant="ghost"
                  size="icon-sm"
                  aria-label={tc("actions.remove")}
                  onClick={() => setChildren((l) => l.filter((_, j) => j !== i))}
                >
                  <XIcon />
                </Button>
              </div>
            ))}
            <Button
              type="button"
              variant="link"
              size="inline"
              className="self-start"
              onClick={() => setChildren((l) => [...l, { months: 12, handicapped: false }])}
            >
              <PlusIcon data-icon="inline-start" />
              {t("deductions.addChild")}
            </Button>
          </div>
        </FormRow>
      </SettingsSection>
    </SettingsForm>
  );
}
