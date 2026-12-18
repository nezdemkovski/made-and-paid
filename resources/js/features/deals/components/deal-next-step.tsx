import { FormMethod } from "@/types/shared";
import { useState } from "react";
import { useForm } from "@inertiajs/react";
import { CheckIcon, Trash2Icon } from "@/components/icons";
import { useTranslation } from "react-i18next";

import { useConfirm } from "@/components/common/confirm";
import { DateInput } from "@/components/common/date-input";
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { FieldError } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { NativeSelect, NativeSelectOption } from "@/components/ui/native-select";
import { Spinner } from "@/components/ui/spinner";
import type { DealDetail } from "@/types/deals";
import { date } from "@/lib/format";
import { cn } from "cn";
import type { DealStep } from "@/types/deals";
import { useToday } from "@/features/navigation/lib/shell-props";

type StepDraft = { name: string; due_on: string; assignee_id: string };

function StepForm({
  deal,
  method,
  url,
  initial,
  onDone,
  onCancel,
}: {
  deal: DealDetail;
  method: FormMethod;
  url: string;
  initial: StepDraft;
  onDone?: () => void;
  onCancel?: () => void;
}) {
  const { t } = useTranslation("deals");
  const { t: tc } = useTranslation();
  const form = useForm<StepDraft>(initial);
  form.transform((v) => ({ ...v, assignee_id: v.assignee_id ? Number(v.assignee_id) : null }));
  const error = form.errors.name ?? form.errors.due_on ?? form.errors.assignee_id;
  return (
    <form
      className="flex flex-col gap-2"
      onSubmit={(e) => {
        e.preventDefault();
        if (form.data.name.trim()) {
          form.submit(method, url, { preserveScroll: true, onSuccess: onDone });
        }
      }}
    >
      <div className="flex flex-col gap-2 md:flex-row md:items-center">
        <DateInput
          aria-label={t("nextStep.due")}
          className="md:w-40"
          required
          value={form.data.due_on}
          aria-invalid={!!form.errors.due_on}
          onChange={(e) => form.setData("due_on", e.target.value)}
        />
        <NativeSelect
          aria-label={t("nextStep.user")}
          className="md:w-40"
          value={form.data.assignee_id}
          onChange={(e) => form.setData("assignee_id", e.target.value)}
        >
          {deal.assignees.map((u) => (
            <NativeSelectOption key={u.id} value={u.id}>
              {u.name}
            </NativeSelectOption>
          ))}
        </NativeSelect>
        <Input
          aria-label={t("nextStep.name")}
          className="flex-1"
          value={form.data.name}
          required
          aria-invalid={!!form.errors.name}
          placeholder={t("nextStep.placeholder")}
          onChange={(e) => form.setData("name", e.target.value)}
        />
        <Button type="submit" variant="secondary" disabled={form.processing}>
          {form.processing && <Spinner data-icon="inline-start" />}
          {tc("actions.save")}
        </Button>
        {onCancel && (
          <Button type="button" variant="link-muted" onClick={onCancel}>
            {t("nextStep.cancelEdit")}
          </Button>
        )}
      </div>
      <FieldError>{error}</FieldError>
    </form>
  );
}

function StepRow({
  deal,
  step,
  onEdit,
}: {
  deal: DealDetail;
  step: DealStep;
  onEdit?: () => void;
}) {
  const { t } = useTranslation("deals");
  const [confirm, dialog] = useConfirm();
  const request = useForm({});
  const url = `/deals/${deal.id}/next-steps/${step.id}`;
  const done = !!step.completed_on;
  const label = done ? t("nextStep.undo") : t("nextStep.markDone");
  return (
    <li className="flex items-center gap-2 py-3">
      {dialog}
      <Button
        variant="outline"
        size="icon-sm"
        aria-label={label}
        title={label}
        disabled={request.processing || (done && !!deal.next_step)}
        onClick={() =>
          done
            ? request.delete(`${url}/completion`, { preserveScroll: true })
            : request.post(`${url}/completion`, { preserveScroll: true })
        }
      >
        {done && <CheckIcon />}
      </Button>
      <div className="flex flex-1 flex-wrap items-center gap-x-2">
        <span
          className={cn(
            "rounded-sm px-2 text-xs uppercase",
            done
              ? "bg-muted text-muted-foreground"
              : step.overdue
                ? "bg-destructive text-destructive-foreground"
                : "bg-surface",
          )}
        >
          {done ? (
            <>
              <span className="sr-only">{t("nextStep.done")} </span>
              {date(step.completed_on)}
            </>
          ) : (
            <>
              <span className="sr-only">{t("nextStep.dueBy")} </span>
              {step.due_today ? t("nextSteps.today") : date(step.due_on)}
            </>
          )}
        </span>
        <span className={cn(done && "text-muted-foreground line-through")}>
          {step.assignee_name && (
            <span className="text-muted-foreground">{step.assignee_name}: </span>
          )}
          {step.name}
        </span>
      </div>
      {onEdit && (
        <>
          <Button variant="link" size="sm" onClick={onEdit}>
            {t("nextStep.edit")}
          </Button>
          <Button
            variant="ghost-muted"
            size="icon-sm"
            aria-label={t("nextStep.delete")}
            onClick={() =>
              confirm({
                title: t("nextStep.deleteConfirm"),
                confirm: t("nextStep.delete"),
                destructive: true,
                onConfirm: () => request.delete(url, { preserveScroll: true }),
              })
            }
          >
            <Trash2Icon />
          </Button>
        </>
      )}
    </li>
  );
}

export function DealNextStepPanel({ deal }: { deal: DealDetail }) {
  const today = useToday();
  const { t } = useTranslation("deals");
  const [editing, setEditing] = useState(false);
  const steps = `/deals/${deal.id}/next-steps`;
  const active = deal.next_step;
  const done = deal.next_steps.filter((s) => s.completed_on);
  const me = String(deal.default_assignee_id);

  return (
    <div className="flex flex-col">
      {!active && (
        <section aria-label={t("nextStep.add")} className="flex flex-col gap-3 py-3">
          {deal.next_steps.length === 0 && (
            <Alert>
              <AlertTitle>{t("nextStep.tipTitle")}</AlertTitle>
              <AlertDescription>{t("nextStep.tip")}</AlertDescription>
            </Alert>
          )}
          <StepForm
            key={deal.next_steps.length}
            deal={deal}
            method={FormMethod.Post}
            url={steps}
            initial={{ name: "", due_on: today, assignee_id: me }}
          />
        </section>
      )}
      <ul className="flex flex-col divide-y">
        {active &&
          (editing ? (
            <li className="py-3">
              <StepForm
                deal={deal}
                initial={{
                  name: active.name,
                  due_on: active.due_on,
                  assignee_id: active.assignee_id != null ? String(active.assignee_id) : me,
                }}
                method={FormMethod.Put}
                url={`${steps}/${active.id}`}
                onDone={() => setEditing(false)}
                onCancel={() => setEditing(false)}
              />
            </li>
          ) : (
            <StepRow deal={deal} step={active} onEdit={() => setEditing(true)} />
          ))}
        {done.map((s) => (
          <StepRow key={s.id} deal={deal} step={s} />
        ))}
      </ul>
    </div>
  );
}
