import { SettingsForm } from "@/features/settings/components/settings-form";
import { FormMethod } from "@/types/shared";
import { useState } from "react";
import { useForm } from "@inertiajs/react";
import {
  ArrowDownIcon,
  ArrowUpIcon,
  CirclePlusIcon,
  CircleXIcon,
  InfoIcon,
} from "@/components/icons";
import { useTranslation } from "react-i18next";

import { Button } from "@/components/ui/button";
import {
  FieldError,
  FieldGroup,
  Field,
  FieldLabel,
  FieldSet,
  FieldLegend,
} from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { Tooltip, TooltipContent, TooltipTrigger } from "@/components/ui/tooltip";

export type DealFlowDraft = {
  name: string;
  stages: { id?: number; name: string; in_use?: boolean }[];
};

type Row = DealFlowDraft["stages"][number] & { key: number };
type FlowFormData = { name: string; stages: Row[] };

export function DealFlowForm({
  initial,
  method,
  url,
  onDismiss,
}: {
  initial: DealFlowDraft;
  method: FormMethod;
  url: string;
  onDismiss?: () => void;
}) {
  const { t } = useTranslation("deals");
  const form = useForm<FlowFormData>({
    name: initial.name,
    stages: initial.stages.map((s, key) => ({ ...s, key })),
  });
  const { name, stages: rows } = form.data;
  const errors = form.errors as Record<string, string | undefined>;
  const setRows = (fn: (rs: Row[]) => Row[]) =>
    form.setData((prev) => ({ ...prev, stages: fn(prev.stages) }));
  const stageError = rows.map((_, i) => errors[`stages.${i}.name`]).find(Boolean);
  const [nextKey, setNextKey] = useState(initial.stages.length);
  const update = (key: number, stage: string) =>
    setRows((rs) => rs.map((r) => (r.key === key ? { ...r, name: stage } : r)));
  const move = (i: number, to: number) =>
    setRows((rs) => {
      const next = [...rs];
      const [item] = next.splice(i, 1);
      next.splice(to, 0, item!);
      return next;
    });
  const addRow = () => {
    setRows((rs) => [...rs, { key: nextKey, name: "" }]);
    setNextKey((k) => k + 1);
    requestAnimationFrame(() => document.getElementById(`stage-${nextKey}`)?.focus());
  };

  return (
    <SettingsForm
      form={form}
      className="min-w-0"
      onDismiss={onDismiss}
      label={t("flows.save")}
      allowUnchanged={method === FormMethod.Post}
      onSave={(done) => {
        form.transform((d) => ({
          name: d.name,
          stages: d.stages.map((r) => ({ id: r.id, name: r.name })),
        }));
        form.submit(method, url, { onSuccess: done });
      }}
    >
      <FieldGroup>
        <Field data-invalid={!!errors.name}>
          <FieldLabel htmlFor="flow-name">{t("flows.name")}</FieldLabel>
          <Input
            id="flow-name"
            maxLength={255}
            required
            value={name}
            aria-invalid={!!errors.name}
            onChange={(e) => form.setData("name", e.target.value)}
          />
          {errors.name && <FieldError className="w-full">{errors.name}</FieldError>}
        </Field>
        <FieldSet>
          <FieldLegend>{t("flows.stages")}</FieldLegend>
          <div className="flex min-w-0 flex-col gap-3">
            <ol className="flex flex-col gap-2">
              {rows.map((r, i) => (
                <li key={r.key} className="flex items-center gap-1">
                  <span
                    aria-hidden="true"
                    className="mr-1 hidden size-7 shrink-0 place-items-center rounded-full border border-ink bg-gold text-sm font-bold text-ink @sm/detail:grid"
                  >
                    {i + 1}
                  </span>
                  <Input
                    id={`stage-${r.key}`}
                    aria-label={t("flows.stageName", { n: i + 1 })}
                    aria-invalid={!!errors[`stages.${i}.name`]}
                    maxLength={255}
                    required
                    value={r.name}
                    onChange={(e) => update(r.key, e.target.value)}
                  />
                  <Button
                    type="button"
                    variant="ghost"
                    size="icon"
                    aria-label={t("flows.moveUp")}
                    disabled={i === 0}
                    onClick={() => move(i, i - 1)}
                  >
                    <ArrowUpIcon />
                  </Button>
                  <Button
                    type="button"
                    variant="ghost"
                    size="icon"
                    aria-label={t("flows.moveDown")}
                    disabled={i === rows.length - 1}
                    onClick={() => move(i, i + 1)}
                  >
                    <ArrowDownIcon />
                  </Button>
                  {r.in_use ? (
                    <Tooltip>
                      <TooltipTrigger
                        render={
                          <span
                            className="inline-flex size-10 flex-none items-center justify-center text-muted-foreground"
                            aria-label={t("flows.stageInUse")}
                          />
                        }
                      >
                        <InfoIcon className="size-4" />
                      </TooltipTrigger>
                      <TooltipContent>{t("flows.stageInUse")}</TooltipContent>
                    </Tooltip>
                  ) : (
                    <Button
                      type="button"
                      variant="ghost-muted"
                      size="icon"
                      aria-label={t("flows.removeStage")}
                      disabled={rows.length === 1}
                      onClick={() => setRows((rs) => rs.filter((x) => x.key !== r.key))}
                    >
                      <CircleXIcon />
                    </Button>
                  )}
                </li>
              ))}
            </ol>
            {errors.stages && <FieldError>{errors.stages}</FieldError>}
            {stageError && <FieldError>{stageError}</FieldError>}
            <div>
              <Button type="button" variant="outline-primary" size="sm" onClick={addRow}>
                <CirclePlusIcon data-icon="inline-start" />
                {t("flows.addStage")}
              </Button>
            </div>
          </div>
        </FieldSet>
      </FieldGroup>
    </SettingsForm>
  );
}
