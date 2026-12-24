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
import { money, monthName } from "@/lib/format";
import { taxYearDetails } from "@/features/countries/cz/income-tax/lib/taxes";
import { AccountingType, TaxFXMethod, type TaxChild, type TaxYear } from "@/types/taxes";

const SIMPLE = ["gifts", "pension", "life_insurance", "long_term_care", "investment"] as const;
type Simple = (typeof SIMPLE)[number];
type Mortgage = TaxYear["deductions"]["mortgages"][number];
const newMortgage = (): Mortgage => ({
  amount: "",
  months: 12,
  acquired_after_2021: false,
  paid_months: MONTHS.slice(1),
});

const I18N_KEY = {
  gifts: "gifts",
  pension: "pension",
  life_insurance: "lifeInsurance",
  long_term_care: "longTermCare",
  investment: "investment",
} as const satisfies Record<Simple, string>;

const hasAmount = (v: string) => v !== "" && !/^0+(?:\.0+)?$/.test(v);
const amounts = (list: string[]) => list.filter(hasAmount);
const initialAmount = (v: string) => (hasAmount(v) ? v : "");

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
              step="0.01"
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
    adjustment_month: data.deductions.adjustment_month,
    fx_method: data.deductions.fx_method,
    chosen_social_base: initialAmount(data.deductions.chosen_social_base),
    employment_income: initialAmount(data.deductions.employment_income),
    other_base: initialAmount(data.deductions.other_base),
    fx_income_adjustment: initialAmount(data.deductions.fx_income_adjustment),
    fx_expense_adjustment: initialAmount(data.deductions.fx_expense_adjustment),
    expense_adjustment: initialAmount(data.deductions.expense_adjustment),
    accrual_adjustment: initialAmount(data.deductions.accrual_adjustment),
    rate_shares: data.flat_rates.map((rate) => ({
      rate,
      receipts: data.deductions.rate_shares?.find((item) => item.rate === rate)?.receipts ?? "",
    })),
    student_months: data.deductions.student_months,
    preschool: data.deductions.preschool ?? [],
    registration_credit: data.deductions.registration_credit,
    simple: {
      gifts: data.deductions.gifts,
      pension: data.deductions.pension,
      life_insurance: data.deductions.life_insurance,
      long_term_care: data.deductions.long_term_care,
      investment: data.deductions.investment,
    } as Record<Simple, string[]>,
    mortgages: (data.deductions.mortgages.length
      ? data.deductions.mortgages
      : [newMortgage()]) as Mortgage[],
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
  const { constants: c, registration_credit, student_credit } = taxYearDetails(data);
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
  const needsMethod =
    hasAmount(form.data.fx_income_adjustment) || hasAmount(form.data.fx_expense_adjustment);
  const setMortgages = setter("mortgages");
  const setBasic = setter("basic");
  const setSpouseMonths = setter("spouseMonths");
  const setSpouseHandicapped = setter("spouseHandicapped");
  const setChildren = setter("children");
  form.transform((d) => ({
    deductions: {
      adjustment_month: d.adjustment_month,
      fx_method: d.fx_method,
      chosen_social_base: d.chosen_social_base || "0",
      employment_income: d.employment_income || "0",
      other_base: d.other_base || "0",
      fx_income_adjustment: d.fx_income_adjustment || "0",
      fx_expense_adjustment: d.fx_expense_adjustment || "0",
      expense_adjustment: d.expense_adjustment || "0",
      accrual_adjustment: d.accrual_adjustment || "0",
      rate_shares: d.rate_shares.filter((item) => hasAmount(item.receipts)),
      student_months: d.student_months,
      preschool: amounts(d.preschool),
      registration_credit: d.registration_credit,
      gifts: amounts(d.simple.gifts),
      pension: amounts(d.simple.pension),
      life_insurance: amounts(d.simple.life_insurance),
      long_term_care: amounts(d.simple.long_term_care),
      investment: amounts(d.simple.investment),
      mortgages: d.mortgages.filter((m) => hasAmount(m.amount)),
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
      {data.accounting_type !== AccountingType.FlatTax && (
        <SettingsSection title={t("deductions.taxableIncome")} icon={HandCoinsIcon}>
          <p className="text-sm text-muted-foreground">{t("deductions.incomeHint")}</p>
          {(data.accounting_type !== AccountingType.DoubleEntry || needsMethod) && (
            <FormRow
              label={t("deductions.fxMethod")}
              htmlFor="fx_method"
              hint={t("deductions.fxHint")}
            >
              <NativeSelect
                id="fx_method"
                required={needsMethod}
                value={form.data.fx_method}
                onChange={(e) => form.setData("fx_method", e.target.value as TaxFXMethod)}
              >
                <NativeSelectOption value={TaxFXMethod.Unspecified}>
                  {t("deductions.fxUnspecified")}
                </NativeSelectOption>
                <NativeSelectOption value={TaxFXMethod.Daily}>
                  {t("deductions.fxDaily")}
                </NativeSelectOption>
                <NativeSelectOption value={TaxFXMethod.Uniform}>
                  {t("deductions.fxUniform")}
                </NativeSelectOption>
              </NativeSelect>
            </FormRow>
          )}
          <FormRow label={t("deductions.adjustmentMonth")} htmlFor="adjustment_month">
            <NativeSelect
              id="adjustment_month"
              value={form.data.adjustment_month}
              onChange={(e) => form.setData("adjustment_month", Number(e.target.value))}
            >
              {MONTHS.map((m) => (
                <NativeSelectOption key={m} value={m}>
                  {m === 0 ? t("deductions.immediately") : monthName(m)}
                </NativeSelectOption>
              ))}
            </NativeSelect>
          </FormRow>
          {(
            [
              "chosen_social_base",
              "employment_income",
              "other_base",
              ...(data.accounting_type === AccountingType.DoubleEntry
                ? (["accrual_adjustment", "expense_adjustment"] as const)
                : data.accounting_type === AccountingType.SingleEntry
                  ? (["fx_income_adjustment", "fx_expense_adjustment"] as const)
                  : (["fx_income_adjustment"] as const)),
            ] as const
          ).map((field) => (
            <FormRow key={field} label={t(`deductions.${field}`)} htmlFor={field}>
              <Input
                id={field}
                type="number"
                step={field === "chosen_social_base" ? "1" : "0.01"}
                min={field.endsWith("_adjustment") ? undefined : 0}
                className="w-40"
                value={form.data[field]}
                onChange={(event) => form.setData(field, event.target.value)}
              />
            </FormRow>
          ))}
          {data.accounting_type === AccountingType.FlatRate && (
            <FormRow label={t("deductions.shares")} hint={t("deductions.shareHint")}>
              <div className="flex flex-wrap gap-3">
                {form.data.rate_shares.map(({ rate, receipts }) => (
                  <Label key={rate} className="flex flex-col">
                    {t("deductions.rate", { rate })}
                    <Input
                      className="w-24"
                      type="number"
                      min={0}
                      step="0.01"
                      value={receipts}
                      onChange={(e) =>
                        form.setData(
                          "rate_shares",
                          form.data.rate_shares.map((item) =>
                            item.rate === rate ? { rate, receipts: e.target.value } : item,
                          ),
                        )
                      }
                    />
                  </Label>
                ))}
              </div>
            </FormRow>
          )}
        </SettingsSection>
      )}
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
                  step="0.01"
                  className="w-40"
                  aria-label={`${t("deductions.mortgages")} ${i + 1}`}
                  value={m.amount}
                  onChange={(e) =>
                    setMortgages((l) =>
                      l.map((x, j) => (j === i ? { ...x, amount: e.target.value } : x)),
                    )
                  }
                />
                <details className="basis-full">
                  <summary className="cursor-pointer text-sm">
                    {t("deductions.mortgageMonths", { n: i + 1 })} ·{" "}
                    {m.paid_months?.length ?? m.months}
                  </summary>
                  {!m.paid_months?.length && (
                    <p className="text-sm text-muted-foreground">{t("deductions.selectMonths")}</p>
                  )}
                  <div className="grid gap-2 py-2 sm:grid-cols-3">
                    {MONTHS.slice(1).map((month) => (
                      <Label key={month}>
                        <Checkbox
                          aria-label={t("deductions.interestMonth", {
                            n: i + 1,
                            month: monthName(month),
                          })}
                          checked={m.paid_months?.includes(month) ?? false}
                          onCheckedChange={(checked) =>
                            setMortgages((list) =>
                              list.map((x, j) => {
                                if (i !== j) return x;
                                const old = x.paid_months ?? [];
                                const paid_months = checked
                                  ? [...old, month]
                                  : old.filter((value) => value !== month);
                                return { ...x, paid_months, months: paid_months.length };
                              }),
                            )
                          }
                        />
                        {monthName(month)}
                      </Label>
                    ))}
                  </div>
                </details>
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
              onClick={() => setMortgages((l) => [...l, newMortgage()])}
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
        {registration_credit && (
          <FormRow label={t("deductions.registration")} htmlFor="registration-credit">
            <Switch
              id="registration-credit"
              checked={form.data.registration_credit}
              onCheckedChange={setter("registration_credit")}
            />
          </FormRow>
        )}
        {student_credit && (
          <>
            <FormRow label={t("deductions.student")} htmlFor="student-months">
              {monthSelect(
                form.data.student_months,
                setter("student_months"),
                t("deductions.student"),
                "student-months",
              )}
            </FormRow>
            <AmountList
              id="preschool"
              label={t("deductions.preschool")}
              hint={t("deductions.preschoolHint")}
              values={form.data.preschool}
              onChange={setter("preschool")}
            />
          </>
        )}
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
