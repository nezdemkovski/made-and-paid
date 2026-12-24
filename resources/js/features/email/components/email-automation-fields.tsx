import { useTranslation } from "react-i18next";

import { FormRow } from "@/components/common/form-row";
import { Alert, AlertDescription } from "@/components/ui/alert";
import { Switch } from "@/components/ui/switch";
import { FieldError } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { NativeSelect, NativeSelectOption } from "@/components/ui/native-select";
import { RadioGroup, RadioGroupItem } from "@/components/ui/radio-group";
import type {
  AutomationMode,
  EmailSettings,
  EmailTrigger,
  PdfAttachmentMode,
} from "@/types/emails";

export type EmailSettingsValues = Pick<
  EmailSettings,
  | "ozg_re_address"
  | "sender_name"
  | "reply_to"
  | "invoice_pdf_attachments"
  | "estimate_pdf_attachments"
  | "scheduled_emails_enabled"
  | "send_emails_since"
  | "send_emails_until"
  | "due_date_reminders"
  | "due_date_reminder_days"
  | "overdue_reminders"
  | "overdue_reminder_days"
  | "repeated_reminders"
  | "invoice_from_proforma_email"
  | "thank_you_email"
>;

type SetValues = (patch: Partial<EmailSettingsValues>) => void;
type Errors = Partial<Record<keyof EmailSettingsValues, string>>;

interface FieldsProps {
  v: EmailSettingsValues;
  set: SetValues;
  errors?: Errors;
}

const clock = (h: string) => h.replace(/^0/, "");

function Error({ message }: { message?: string }) {
  return message ? <FieldError className="w-full">{message}</FieldError> : null;
}

function Choices<T extends string>({
  label,
  value,
  options,
  onChange,
}: {
  label: string;
  value: T;
  options: { value: T; label: string; description?: string }[];
  onChange: (value: T) => void;
}) {
  const description = options.find((option) => option.value === value)?.description;
  return (
    <div className="flex flex-col gap-2">
      <RadioGroup
        aria-label={label}
        value={value}
        onValueChange={(v) => onChange(v as T)}
        className="flex flex-wrap gap-x-6 gap-y-2"
      >
        {options.map((o) => (
          <Label key={o.value}>
            <RadioGroupItem value={o.value} />
            {o.label}
          </Label>
        ))}
      </RadioGroup>
      {description && (
        <p aria-live="polite" className="text-sm text-muted-foreground">
          {description}
        </p>
      )}
    </div>
  );
}

export function SendingWindowFields({
  v,
  set,
  errors = {},
  sendingTimes,
}: FieldsProps & { sendingTimes: string[] }) {
  const { t } = useTranslation("email");
  return (
    <>
      <FormRow
        label={t("automation.windowToggle")}
        htmlFor="windowToggle"
        hint={t("automation.windowHint")}
      >
        <Switch
          id="windowToggle"
          checked={v.scheduled_emails_enabled}
          onCheckedChange={(scheduled_emails_enabled) => set({ scheduled_emails_enabled })}
        />
      </FormRow>
      {v.scheduled_emails_enabled && (
        <FormRow label={t("automation.range")}>
          <NativeSelect
            aria-label={t("automation.since")}
            className="w-28"
            value={v.send_emails_since}
            onChange={(e) => set({ send_emails_since: e.target.value })}
          >
            {sendingTimes.slice(0, -1).map((h) => (
              <NativeSelectOption key={h} value={h}>
                {clock(h)}
              </NativeSelectOption>
            ))}
          </NativeSelect>
          –
          <NativeSelect
            aria-label={t("automation.until")}
            className="w-28"
            value={v.send_emails_until}
            onChange={(e) => set({ send_emails_until: e.target.value })}
          >
            {sendingTimes.slice(1).map((h) => (
              <NativeSelectOption key={h} value={h}>
                {clock(h)}
              </NativeSelectOption>
            ))}
          </NativeSelect>
          <Error message={errors.send_emails_since ?? errors.send_emails_until} />
        </FormRow>
      )}
    </>
  );
}

export function AttachmentFields({
  v,
  set,
  errors = {},
  modes,
  linksWork,
}: FieldsProps & { modes: PdfAttachmentMode[]; linksWork: boolean }) {
  const { t } = useTranslation("email");
  const options = modes.map((value) => ({
    value,
    label: t(`settings.pdfMode.${value}`),
    description: t(`settings.pdfModeText.${value}`),
  }));
  return (
    <>
      {!linksWork && (
        <FormRow label="">
          <Alert>
            <AlertDescription>{t("settings.pdfAlways")}</AlertDescription>
          </Alert>
        </FormRow>
      )}
      <FormRow label={t("settings.invoicePdf")}>
        <Choices
          label={t("settings.invoicePdf")}
          value={v.invoice_pdf_attachments}
          options={options}
          onChange={(invoice_pdf_attachments) => set({ invoice_pdf_attachments })}
        />
        <Error message={errors.invoice_pdf_attachments} />
      </FormRow>
      <FormRow label={t("settings.estimatePdf")} hint={t("settings.attachmentsHint")}>
        <Choices
          label={t("settings.estimatePdf")}
          value={v.estimate_pdf_attachments}
          options={options}
          onChange={(estimate_pdf_attachments) => set({ estimate_pdf_attachments })}
        />
        <Error message={errors.estimate_pdf_attachments} />
      </FormRow>
    </>
  );
}

export function EmailAutomationFields({
  v,
  set,
  errors = {},
  modes,
  triggers,
}: FieldsProps & { modes: AutomationMode[]; triggers: EmailTrigger[] }) {
  const { t } = useTranslation("email");
  const modeOptions = (kind: "dueDate" | "overdue") =>
    modes.map((value) => ({
      value,
      label: t(`automation.mode.${value}`),
      description: t(`automation.modeText.${kind}.${value}`),
    }));
  const triggerOptions = (kind: "proforma" | "thankYou") =>
    triggers.map((value) => ({
      value,
      label: t(`automation.trigger.${kind}.${value}`),
    }));
  return (
    <>
      <FormRow label={t("automation.dueDate")} hint={t("automation.dueDateHint")}>
        <Choices
          label={t("automation.dueDate")}
          value={v.due_date_reminders}
          options={modeOptions("dueDate")}
          onChange={(due_date_reminders) => set({ due_date_reminders })}
        />
      </FormRow>
      <FormRow
        label={t("automation.dueDateDays")}
        htmlFor="dueDays"
        hint={t("automation.dueDateWarning", { count: v.due_date_reminder_days })}
      >
        <Input
          id="dueDays"
          type="number"
          min={0}
          className="w-20"
          aria-invalid={!!errors.due_date_reminder_days}
          value={v.due_date_reminder_days}
          onChange={(e) => set({ due_date_reminder_days: Number(e.target.value) || 0 })}
        />
        <Error message={errors.due_date_reminder_days} />
      </FormRow>
      <FormRow label={t("automation.overdue")}>
        <Choices
          label={t("automation.overdue")}
          value={v.overdue_reminders}
          options={modeOptions("overdue")}
          onChange={(overdue_reminders) => set({ overdue_reminders })}
        />
      </FormRow>
      <FormRow label={t("automation.overdueDays")} htmlFor="overdueDays">
        <Input
          id="overdueDays"
          type="number"
          min={0}
          className="w-20"
          aria-invalid={!!errors.overdue_reminder_days}
          value={v.overdue_reminder_days}
          onChange={(e) => set({ overdue_reminder_days: Number(e.target.value) || 0 })}
        />
        <Error message={errors.overdue_reminder_days} />
      </FormRow>
      <FormRow
        label={t("automation.repeated")}
        htmlFor="repeated"
        hint={t("automation.repeatedHint")}
      >
        <Switch
          id="repeated"
          checked={v.repeated_reminders}
          onCheckedChange={(repeated_reminders) => set({ repeated_reminders })}
        />
      </FormRow>
      <FormRow label={t("automation.proforma")} hint={t("automation.proformaHint")}>
        <Choices
          label={t("automation.proforma")}
          value={v.invoice_from_proforma_email}
          options={triggerOptions("proforma")}
          onChange={(invoice_from_proforma_email) => set({ invoice_from_proforma_email })}
        />
      </FormRow>
      <FormRow label={t("automation.thankYou")}>
        <Choices
          label={t("automation.thankYou")}
          value={v.thank_you_email}
          options={triggerOptions("thankYou")}
          onChange={(thank_you_email) => set({ thank_you_email })}
        />
      </FormRow>
    </>
  );
}
