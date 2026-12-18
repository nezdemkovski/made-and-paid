import { SettingsGroup } from "@/types/settings";
import type { FlashData } from "@/types/flash";
import { SettingsForm } from "@/features/settings/components/settings-form";
import { SettingsDetail } from "@/features/settings/components/settings-split";
import { SettingsArt } from "@/features/settings/components/settings-art";
import { useConfirm } from "@/components/common/confirm";
import type { VisitOptions } from "@inertiajs/core";
import { ArrowRightIcon } from "@/components/icons";
import { YesNo } from "@/types/lists";
import { NumberYear } from "@/features/numbering/lib/format";
import { NumberPosition } from "@/features/numbering/lib/format";
import { useState } from "react";
import { router, useForm } from "@inertiajs/react";
import { useTranslation } from "react-i18next";

import { FormRow } from "@/components/common/form-row";
import { Segmented } from "@/components/common/segmented";
import { Button } from "@/components/ui/button";
import { Checkbox } from "@/components/ui/checkbox";
import { FieldError, FieldGroup } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { NativeSelect, NativeSelectOption } from "@/components/ui/native-select";
import { buildFormat, DIGIT_OPTIONS, parseSimple } from "@/features/numbering/lib/format";
import type { SimpleFormat } from "@/features/numbering/lib/format";
import type { NumberSeriesType } from "@/types/documents";
import type { FormatPreview, SeriesView } from "@/types/numbering";
import { useLookup } from "@/lib/lookups";
import { useToday } from "@/features/navigation/lib/shell-props";

const FALLBACK: SimpleFormat = {
  year: NumberYear.Full,
  month: false,
  position: NumberPosition.End,
  digits: 4,
  separator: "-",
  prefix: "",
};

const Separator = {
  Dash: "dash",
  None: "none",
} as const;
type Separator = (typeof Separator)[keyof typeof Separator];

export function SeriesEditor({
  type,
  types,
  onSaved,
  series,
  preview: check,
  onClose,
}: {
  type: NumberSeriesType;
  types: NumberSeriesType[];
  onSaved: (flash: FlashData) => void;
  series?: SeriesView;
  preview: FormatPreview | null | undefined;
  onClose: () => void;
}) {
  const today = useToday();
  const [confirm, dialog] = useConfirm();
  const { t: tc } = useTranslation();
  const { t } = useTranslation("settings");
  const initialSimple = series ? parseSimple(series.format) : FALLBACK;
  const [nerd, setNerd] = useState(!initialSimple);
  const [simple, setSimple] = useState<SimpleFormat>(initialSimple ?? FALLBACK);
  const initialFormat = series?.format ?? buildFormat(FALLBACK);
  const [raw, setRaw] = useState(initialFormat);
  const form = useForm({ type, format: "", is_default: false });
  const makeDefault = form.data.is_default;

  const format = nerd ? raw : buildFormat(simple);
  const unchanged = series && format === series.format;
  useLookup("formatPreview", unchanged ? null : { format }, 150);
  const problem = unchanged ? null : (check?.problem ?? null);
  const set = (patch: Partial<SimpleFormat>) => setSimple((s) => ({ ...s, ...patch }));
  const day = today;
  const examples = unchanged ? [series.first, series.second, series.last] : (check?.examples ?? []);
  const formatError = (form.errors as Record<string, string | undefined>).format;

  return (
    <SettingsForm
      onDismiss={series ? undefined : onClose}
      className="min-w-0"
      form={{ ...form, isDirty: form.isDirty || format !== initialFormat }}
      allowUnchanged={!series}
      disabled={!!problem}
      onReset={() => {
        setNerd(!initialSimple);
        setSimple(initialSimple ?? FALLBACK);
        setRaw(initialFormat);
      }}
      onSave={(done) => {
        const options: VisitOptions = {
          preserveScroll: true,
          onFlash: onSaved,
          onSuccess: done,
        };
        if (series) {
          form.transform((d) => ({ format, is_default: d.is_default }));
          form.put(`/settings/number-series/${series.id}`, options);
        } else {
          form.transform((d) => ({ ...d, format }));
          form.post("/settings/number-series", options);
        }
      }}
    >
      {dialog}
      <SettingsDetail
        title={series ? t(`numbering.types.${series.type}`) : t("numbering.new")}
        icon={<SettingsArt group={SettingsGroup.Documents} />}
      >
        {!series && (
          <FormRow label={t("numbering.editor.type")} htmlFor="ns-type">
            <NativeSelect
              id="ns-type"
              value={form.data.type}
              onChange={(e) => form.setData("type", e.target.value as NumberSeriesType)}
            >
              {types.map((k) => (
                <NativeSelectOption value={k} key={k}>
                  {t(`numbering.types.${k}`)}
                </NativeSelectOption>
              ))}
            </NativeSelect>
          </FormRow>
        )}
        <div className="grid gap-2 py-3">
          <div className="flex flex-wrap items-center justify-between gap-2 text-sm text-muted-foreground">
            <span className="font-semibold">{t("numbering.editor.preview")}</span>
            <code className="text-xs wrap-anywhere">{format}</code>
          </div>
          {problem ? (
            <p role="alert" className="text-sm text-destructive">
              {t(`numbering.editor.problems.${problem}`)}
            </p>
          ) : (
            <output className="flex min-h-8 flex-wrap items-center gap-1.5 font-mono text-xs wrap-anywhere tabular-nums @xs/detail:gap-2 @xs/detail:text-sm @md/detail:text-base">
              {examples.length > 0 && (
                <>
                  <strong className="rounded-md bg-highlight px-2 py-1">{examples[0]}</strong>
                  <ArrowRightIcon className="size-4 text-muted-foreground" />
                  <span>{examples[1]}</span> … <span>{examples[2]}</span>
                </>
              )}
            </output>
          )}
        </div>
        <FieldGroup className="gap-4">
          {nerd ? (
            <FormRow
              label={t("numbering.editor.format")}
              htmlFor="ns-format"
              hint={t("numbering.editor.nerdHelp")}
            >
              <Input
                id="ns-format"
                className="max-w-64"
                value={raw}
                onChange={(e) => setRaw(e.target.value)}
              />
            </FormRow>
          ) : (
            <>
              <FormRow label={t("numbering.editor.prefix")} htmlFor="ns-prefix">
                <Input
                  id="ns-prefix"
                  className="w-32"
                  value={simple.prefix}
                  onChange={(e) => set({ prefix: e.target.value.toUpperCase() })}
                />
              </FormRow>
              <FormRow label={t("numbering.editor.year")}>
                <Segmented
                  value={simple.year}
                  onChange={(year) => set({ year })}
                  options={[
                    { value: NumberYear.Full, label: day.slice(0, 4) },
                    { value: NumberYear.Short, label: day.slice(2, 4) },
                    { value: NumberYear.None, label: t("numbering.editor.yearNone") },
                  ]}
                />
              </FormRow>
              <FormRow label={t("numbering.editor.month")}>
                <Segmented
                  value={simple.month ? YesNo.Yes : YesNo.No}
                  onChange={(v) => set({ month: v === YesNo.Yes })}
                  options={[
                    { value: YesNo.Yes, label: t("numbering.editor.yes") },
                    { value: YesNo.No, label: t("numbering.editor.no") },
                  ]}
                />
              </FormRow>
              <FormRow label={t("numbering.editor.position")}>
                <Segmented
                  value={simple.position}
                  onChange={(position) => set({ position })}
                  options={[
                    { value: NumberPosition.Start, label: t("numbering.editor.start") },
                    { value: NumberPosition.End, label: t("numbering.editor.end") },
                  ]}
                />
              </FormRow>
              <FormRow
                label={
                  simple.month
                    ? t("numbering.editor.countMonthly")
                    : t("numbering.editor.countYearly")
                }
                htmlFor="ns-digits"
              >
                <NativeSelect
                  id="ns-digits"
                  className="w-32"
                  value={simple.digits}
                  onChange={(e) => set({ digits: Number(e.target.value) })}
                >
                  {DIGIT_OPTIONS.map((d) => (
                    <NativeSelectOption key={d} value={d}>
                      {t(`numbering.editor.counts.${d}`)}
                    </NativeSelectOption>
                  ))}
                </NativeSelect>
              </FormRow>
              <FormRow label={t("numbering.editor.separator")}>
                <Segmented
                  value={simple.separator === "-" ? Separator.Dash : Separator.None}
                  onChange={(v) => set({ separator: v === Separator.Dash ? "-" : "" })}
                  options={[
                    { value: Separator.Dash, label: t("numbering.editor.dash") },
                    { value: Separator.None, label: t("numbering.editor.noSeparator") },
                  ]}
                />
              </FormRow>
            </>
          )}
          <FormRow label="">
            <Button
              type="button"
              variant="link-muted"
              size="inline"
              className="max-w-full text-left whitespace-normal"
              onClick={() => {
                if (nerd) {
                  const parsed = parseSimple(raw);
                  if (parsed) setSimple(parsed);
                } else setRaw(format);
                setNerd(!nerd);
              }}
            >
              {nerd ? t("numbering.editor.simpleLink") : t("numbering.editor.nerdLink")}
            </Button>
          </FormRow>
          {!series?.is_default && (
            <FormRow label={t("numbering.editor.makeDefault")} htmlFor="ns-default">
              <Checkbox
                id="ns-default"
                checked={makeDefault}
                onCheckedChange={(c) => form.setData("is_default", c === true)}
              />
            </FormRow>
          )}
          {formatError && <FieldError>{formatError}</FieldError>}
        </FieldGroup>
        {series && !series.is_default && (
          <div className="flex justify-end pt-4">
            <Button
              variant="link-destructive"
              size="inline"
              type="button"
              disabled={form.processing}
              onClick={() =>
                confirm({
                  title: t("numbering.deleteTitle", { format: series.format }),
                  description: t("numbering.deleteDescription"),
                  confirm: tc("actions.delete"),
                  destructive: true,
                  onConfirm: () =>
                    router.delete(`/settings/number-series/${series.id}`, { preserveScroll: true }),
                })
              }
            >
              {tc("actions.delete")}
            </Button>
          </div>
        )}
      </SettingsDetail>
    </SettingsForm>
  );
}
