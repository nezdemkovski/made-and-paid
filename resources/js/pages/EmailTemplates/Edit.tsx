import { SettingsGroup } from "@/types/settings";
import { useRef } from "react";
import { router, useForm } from "@inertiajs/react";
import { useTranslation } from "react-i18next";

import { FormRow } from "@/components/common/form-row";
import { NativeSelect, NativeSelectOption } from "@/components/ui/native-select";
import { languageOptions } from "@/lib/labels";
import { SettingsForm } from "@/features/settings/components/settings-form";
import { useCanLeave } from "@/features/settings/lib/pending-changes";
import { TemplateWorkspace } from "@/features/email/components/template-workspace";
import { SettingsDetail } from "@/features/settings/components/settings-split";
import { SettingsArt } from "@/features/settings/components/settings-art";
import { Alert, AlertDescription } from "@/components/ui/alert";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { FieldError } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { Textarea } from "@/components/ui/textarea";

import { usePaymentReference } from "@/features/payments/lib/use-payment-reference";
import { EmailPlaceholder } from "@/types/emails";
import type { DocumentLanguage } from "@/types/documents";
import type { EmailKind, EmailTemplate, EmailTemplateSummary } from "@/types/emails";

interface Props {
  template: EmailTemplate;
  languages: DocumentLanguage[];
  placeholders: EmailPlaceholder[];
}

const pathOf = (kind: EmailKind) => `/settings/email-templates/${kind}`;

export default function Edit({
  template,
  languages,
  placeholders,
  templates,
}: Props & { templates: EmailTemplateSummary[] }) {
  const { t } = useTranslation("email");
  return (
    <TemplateWorkspace templates={templates} kind={template.kind}>
      <SettingsDetail
        title={t(`kind.${template.kind}`)}
        icon={<SettingsArt group={SettingsGroup.Mail} />}
      >
        <Editor
          key={`${template.kind}-${template.language}-${template.subject}-${template.body}`}
          languages={languages}
          template={template}
          placeholders={placeholders}
        />
      </SettingsDetail>
    </TemplateWorkspace>
  );
}

function Editor({ template: tpl, placeholders, languages }: Props) {
  const { t } = useTranslation("email");

  const reference = usePaymentReference();
  const form = useForm({ language: tpl.language, subject: tpl.subject, body: tpl.body });
  const resetting = useForm({});
  const path = pathOf(tpl.kind);
  const canLeave = useCanLeave();
  const subject = useRef<HTMLInputElement>(null);
  const body = useRef<HTMLTextAreaElement>(null);
  const target = useRef<"subject" | "body">("body");
  const insert = (key: EmailPlaceholder) => {
    const field = target.current;
    const control = field === "subject" ? subject.current : body.current;
    if (!control) return;
    const text = form.data[field];
    const start = control.selectionStart ?? text.length;
    const end = control.selectionEnd ?? start;
    const token = `#${key}#`;
    form.setData(field, text.slice(0, start) + token + text.slice(end));
    requestAnimationFrame(() => {
      control.focus();
      control.setSelectionRange(start + token.length, start + token.length);
    });
  };
  return (
    <SettingsForm
      className="min-w-0"
      form={form}
      onSave={(done) => {
        form.put(path, { preserveScroll: true, onSuccess: done });
      }}
    >
      <div className="flex flex-col gap-5">
        <FormRow label={t("templateLanguage")} htmlFor="template-language">
          <NativeSelect
            id="template-language"
            value={tpl.language}
            onChange={(event) => {
              const language = event.target.value;
              const change = () =>
                router.get(`${path}/edit`, { language }, { preserveScroll: true });
              if (canLeave(change)) change();
            }}
          >
            {languageOptions(languages).map((option) => (
              <NativeSelectOption key={option.value} value={option.value}>
                {option.label}
              </NativeSelectOption>
            ))}
          </NativeSelect>
          <Badge variant="outline">
            {tpl.custom ? t("template.custom") : t("template.default")}
          </Badge>
        </FormRow>
        <FormRow label={t("template.subject")} htmlFor="subject">
          <Input
            ref={subject}
            onFocus={() => (target.current = "subject")}
            id="subject"
            aria-invalid={!!form.errors.subject}
            value={form.data.subject}
            onChange={(e) => form.setData("subject", e.target.value)}
            className="max-w-xl"
          />
          {form.errors.subject && <FieldError className="w-full">{form.errors.subject}</FieldError>}
        </FormRow>
        <FormRow label={t("template.body")} htmlFor="body">
          <Textarea
            ref={body}
            onFocus={() => (target.current = "body")}
            id="body"
            rows={8}
            aria-invalid={!!form.errors.body}
            value={form.data.body}
            onChange={(e) => form.setData("body", e.target.value)}
            className="max-w-xl"
          />
          {form.errors.body && <FieldError className="w-full">{form.errors.body}</FieldError>}
        </FormRow>
        {!form.data.body.includes("#link#") && (
          <FormRow label="">
            <Alert>
              <AlertDescription>{t("send.linkMissing")}</AlertDescription>
            </Alert>
          </FormRow>
        )}
        <FormRow label={t("template.placeholders")} hint={t("insertHint")}>
          <ul className="flex w-full max-w-xl flex-wrap gap-2 text-sm">
            {placeholders.map((k) => (
              <li key={k}>
                <Button
                  variant="placeholder"
                  size="placeholder"
                  type="button"
                  onClick={() => insert(k)}
                >
                  <code className="text-xs font-bold">{`#${k}#`}</code>
                  <span className="text-xs font-normal">
                    {k === EmailPlaceholder.PaymentReference && !reference.automatic
                      ? reference.label
                      : t(`template.placeholder.${k}`)}
                  </span>
                </Button>
              </li>
            ))}
          </ul>
        </FormRow>
        <FormRow label={t("template.preview")}>
          <div className="w-full max-w-xl border-l-2 border-control pl-4 text-sm wrap-anywhere">
            <div className="mb-2 font-bold">{form.data.subject}</div>
            <div className="whitespace-pre-wrap">{form.data.body}</div>
          </div>
        </FormRow>
        <div className="flex justify-end">
          <Button
            type="button"
            variant="link-muted"
            disabled={resetting.processing}
            onClick={() =>
              resetting.delete(`${path}?language=${tpl.language}`, { preserveScroll: true })
            }
          >
            {t("template.reset")}
          </Button>
        </div>
      </div>
    </SettingsForm>
  );
}
