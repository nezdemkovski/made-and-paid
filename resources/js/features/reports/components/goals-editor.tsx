import { isZero } from "@/lib/amount";
import { useState } from "react";
import { useForm } from "@inertiajs/react";
import { useTranslation } from "react-i18next";

import { FormRow } from "@/components/common/form-row";
import { inner } from "@/components/layout/page";
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { FieldError, FieldGroup } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { NativeSelect, NativeSelectOption } from "@/components/ui/native-select";
import { Spinner } from "@/components/ui/spinner";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { monthName } from "@/lib/format";
import { useReload } from "@/lib/lookups";
import { cn } from "cn";
import type { GoalBasis, GoalPlan, Goals } from "@/types/reports";

type Row = { month: number; incomes: string; expenses: string; note: string };
type Values = { basis: GoalBasis; months: Row[] };

const field = (amount: string) => (isZero(amount) ? "" : amount);

export function GoalsEditor({ goals, bases }: { goals: Goals; bases: GoalBasis[] }) {
  const { t } = useTranslation("reports");
  const form = useForm<Values>({
    basis: goals.basis,
    months: goals.months.map((m) => ({
      month: m.month,
      incomes: field(m.incomes),
      expenses: field(m.expenses),
      note: m.note ?? "",
    })),
  });
  const rows = form.data.months;
  const [incomePct, setIncomePct] = useState("5");
  const [expensePct, setExpensePct] = useState("-5");
  const { reloading: prefilling, reload } = useReload();
  const [prefillFailed, setPrefillFailed] = useState(false);
  const set = (month: number, patch: Partial<Row>) =>
    form.setData(
      "months",
      rows.map((r) => (r.month === month ? { ...r, ...patch } : r)),
    );

  const wholePercentages = [incomePct, expensePct].every(
    (value) => value === "" || /^-?\d+$/.test(value),
  );
  const prefill = () => {
    setPrefillFailed(false);
    reload(
      "plans",
      {
        basis: form.data.basis,
        income_pct: incomePct || "0",
        expense_pct: expensePct || "0",
      },
      {
        onError: () => setPrefillFailed(true),
        onSuccess: (page) => {
          const plans = (page.props as { plans?: GoalPlan[] }).plans;
          if (!plans) return setPrefillFailed(true);
          form.setData(
            "months",
            rows.map((r) => {
              const p = plans.find((m) => m.month === r.month);
              return p ? { ...r, incomes: p.incomes, expenses: p.expenses } : r;
            }),
          );
        },
      },
    );
  };

  return (
    <form
      className={cn(inner, "py-8")}
      onSubmit={(e) => {
        e.preventDefault();
        form.transform((v) => ({
          basis: v.basis,
          months: v.months.map((r) => ({
            month: r.month,
            incomes: r.incomes || "0",
            expenses: r.expenses || "0",
            note: r.note.trim() || null,
          })),
        }));
        form.put(`/reports/goals/${goals.year}`);
      }}
    >
      <FieldGroup className="mx-auto max-w-3xl gap-4">
        <FormRow label={t("goals.basis")} htmlFor="goal-basis" hint={t("goals.basisHint")}>
          <NativeSelect
            id="goal-basis"
            value={form.data.basis}
            onChange={(e) => form.setData("basis", e.target.value as GoalBasis)}
          >
            {bases.map((b) => (
              <NativeSelectOption key={b} value={b}>
                {t(`basis.${b}`)}
              </NativeSelectOption>
            ))}
          </NativeSelect>
          {form.errors.basis && <FieldError className="w-full">{form.errors.basis}</FieldError>}
        </FormRow>
        <Alert>
          <AlertTitle>{t("goals.prefillTitle")}</AlertTitle>
          <AlertDescription>
            <div className="flex flex-wrap items-end gap-3">
              <Label className="flex flex-col">
                {t("goals.incomePct")}
                <Input
                  type="number"
                  step="1"
                  className="w-24"
                  value={incomePct}
                  onChange={(e) => setIncomePct(e.target.value)}
                />
              </Label>
              <Label className="flex flex-col">
                {t("goals.expensePct")}
                <Input
                  type="number"
                  step="1"
                  className="w-24"
                  value={expensePct}
                  onChange={(e) => setExpensePct(e.target.value)}
                />
              </Label>
              <Button
                type="button"
                variant="outline"
                onClick={prefill}
                disabled={prefilling || !wholePercentages}
              >
                {prefilling && <Spinner data-icon="inline-start" />}
                {t("goals.prefill")}
              </Button>
              {prefillFailed && (
                <p className="w-full text-destructive">{t("goals.prefillFailed")}</p>
              )}
            </div>
          </AlertDescription>
        </Alert>
      </FieldGroup>

      <Table className="mx-auto mt-6 max-w-4xl">
        <TableHeader>
          <TableRow>
            <TableHead />
            <TableHead>{t("goals.incomes")}</TableHead>
            <TableHead>{t("goals.expenses")}</TableHead>
            <TableHead>{t("goals.note")}</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          {rows.map((r) => (
            <TableRow key={r.month}>
              <TableCell>{`${monthName(r.month)} ${goals.year}`}</TableCell>
              <TableCell>
                <Input
                  type="number"
                  min={0}
                  step="any"
                  aria-label={t("goals.incomesFor", { month: monthName(r.month) })}
                  value={r.incomes}
                  onChange={(e) => set(r.month, { incomes: e.target.value })}
                />
              </TableCell>
              <TableCell>
                <Input
                  type="number"
                  min={0}
                  step="any"
                  aria-label={t("goals.expensesFor", { month: monthName(r.month) })}
                  value={r.expenses}
                  onChange={(e) => set(r.month, { expenses: e.target.value })}
                />
              </TableCell>
              <TableCell>
                <Input
                  aria-label={t("goals.noteFor", { month: monthName(r.month), year: goals.year })}
                  value={r.note}
                  onChange={(e) => set(r.month, { note: e.target.value })}
                />
              </TableCell>
            </TableRow>
          ))}
        </TableBody>
      </Table>
      <div className="mt-6 flex justify-center">
        <Button type="submit" variant="secondary" size="lg" disabled={form.processing}>
          {form.processing && <Spinner data-icon="inline-start" />}
          {t("goals.save")}
        </Button>
      </div>
    </form>
  );
}
