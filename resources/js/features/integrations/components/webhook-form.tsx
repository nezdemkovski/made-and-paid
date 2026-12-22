import type { ReactNode } from "react";
import { useState } from "react";
import { router, useForm } from "@inertiajs/react";
import { CopyIcon, EyeIcon, EyeOffIcon, KeyRoundIcon, Trash2Icon } from "@/components/icons";
import { useTranslation } from "react-i18next";

import { useConfirm } from "@/components/common/confirm";
import { PasswordInput } from "@/components/common/password-input";
import { Button } from "@/components/ui/button";
import { Field, FieldDescription, FieldError, FieldLabel } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { Switch } from "@/components/ui/switch";
import { EventMatrix } from "@/features/integrations/components/event-matrix";
import { defaultEvents } from "@/features/integrations/lib/events";
import { SettingsForm } from "@/features/settings/components/settings-form";
import { SettingsDetail } from "@/features/settings/components/settings-split";
import { notify, notifyWarning } from "@/lib/notify";
import { copyText } from "@/lib/copy-text";
import type { Webhook, WebhookEventsOfGroup } from "@/types/webhooks";

type WebhookValues = Pick<Webhook, "url" | "active" | "auth_header" | "events">;

interface Props {
  hook?: Webhook;
  secret?: string;
  groups: WebhookEventsOfGroup[];
  onDismiss?: () => void;
  onCreated?: () => void;
  children?: ReactNode;
}

export function WebhookForm({ hook, secret, groups, onDismiss, onCreated, children }: Props) {
  const { t } = useTranslation("integrations");
  const [confirm, dialog] = useConfirm();
  const form = useForm<WebhookValues>({
    url: hook?.url ?? "",
    active: hook?.active ?? true,
    auth_header: hook?.auth_header ?? null,
    events: hook?.events ?? defaultEvents(groups),
  });
  const errors = form.errors;
  const eventsError = Object.entries(errors).find(([key]) => key.startsWith("events"))?.[1];
  const state = t(form.data.active ? "webhooks.active" : "webhooks.inactive");

  return (
    <SettingsDetail
      title={t(hook ? "webhooks.edit" : "webhooks.new")}
      icon={
        <div className="flex items-center gap-2 text-sm font-medium">
          <label htmlFor="webhook-active">{state}</label>
          <Switch
            id="webhook-active"
            checked={form.data.active}
            onCheckedChange={(on) => form.setData("active", on)}
          />
        </div>
      }
    >
      <SettingsForm
        form={form}
        onDismiss={onDismiss}
        className="flex min-w-0 flex-col gap-5"
        onSave={(done) => {
          if (hook) {
            form.put(`/settings/webhooks/${hook.id}`, { preserveScroll: true, onSuccess: done });
          } else {
            form.post("/settings/webhooks", {
              onSuccess: () => {
                onCreated?.();
                done();
              },
            });
          }
        }}
      >
        <Field data-invalid={!!errors.url}>
          <FieldLabel htmlFor="webhook-url">{t("webhooks.url")}</FieldLabel>
          <Input
            id="webhook-url"
            type="url"
            required
            placeholder="https://"
            aria-invalid={!!errors.url}
            value={form.data.url}
            onChange={(e) => form.setData("url", e.target.value)}
          />
          {errors.url ? (
            <FieldError>{errors.url}</FieldError>
          ) : (
            <FieldDescription>{t("webhooks.urlHint")}</FieldDescription>
          )}
        </Field>
        <Field data-invalid={!!errors.auth_header}>
          <FieldLabel htmlFor="webhook-auth">{t("webhooks.auth")}</FieldLabel>
          <PasswordInput
            id="webhook-auth"
            visibilityLabels={{ show: t("webhooks.showHeader"), hide: t("webhooks.hideHeader") }}
            autoComplete="off"
            placeholder={t("webhooks.optional")}
            aria-invalid={!!errors.auth_header}
            value={form.data.auth_header ?? ""}
            onChange={(e) => form.setData("auth_header", e.target.value || null)}
          />
          {errors.auth_header ? (
            <FieldError>{errors.auth_header}</FieldError>
          ) : (
            <FieldDescription>{t("webhooks.authHint")}</FieldDescription>
          )}
        </Field>
        {secret && <Signature secret={secret} />}
        {children}
        <section aria-labelledby="webhook-events" className="pt-4">
          <div className="flex flex-wrap items-baseline justify-between gap-2">
            <h3 id="webhook-events" className="text-xl font-bold">
              {t("webhooks.events")}
            </h3>
            <span className="text-sm font-semibold tabular-nums">
              {t("webhooks.eventsCount", { count: form.data.events.length })}
            </span>
          </div>
          <p className="mt-1 mb-4 text-sm text-muted-foreground">{t("webhooks.eventsHint")}</p>
          {eventsError && <FieldError>{eventsError}</FieldError>}
          <EventMatrix
            groups={groups}
            value={form.data.events}
            onChange={(selected) => form.setData("events", selected)}
          />
        </section>
      </SettingsForm>
      {hook && (
        <div className="pt-4">
          {dialog}
          <Button
            type="button"
            variant="destructive"
            disabled={form.processing}
            onClick={() =>
              confirm({
                title: t("webhooks.deleteTitle"),
                description: t("webhooks.deleteText", { url: hook.url }),
                confirm: t("webhooks.delete"),
                destructive: true,
                onConfirm: () => router.delete(`/settings/webhooks/${hook.id}`),
              })
            }
          >
            <Trash2Icon />
            {t("webhooks.delete")}
          </Button>
        </div>
      )}
    </SettingsDetail>
  );
}

function Signature({ secret }: { secret: string }) {
  const { t } = useTranslation("integrations");
  const [revealed, setRevealed] = useState(false);
  const copy = async () => {
    try {
      await copyText(secret);
      notify(t("webhooks.copied"));
    } catch {
      setRevealed(true);
      notifyWarning(t("webhooks.manualCopy"));
    }
  };
  return (
    <section className="pt-4" aria-labelledby="webhook-signature">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <h3 className="flex items-center gap-2 text-sm font-semibold" id="webhook-signature">
          <KeyRoundIcon className="size-4" />
          {t("webhooks.signingKey")}
        </h3>
        <div className="flex items-center gap-1">
          <Button
            type="button"
            size="sm"
            variant="ghost"
            onClick={() => setRevealed(!revealed)}
            aria-expanded={revealed}
          >
            {revealed ? <EyeOffIcon /> : <EyeIcon />}
            {t(revealed ? "webhooks.hide" : "webhooks.show")}
          </Button>
          <Button type="button" size="sm" variant="outline" onClick={copy}>
            <CopyIcon />
            {t("webhooks.copy")}
          </Button>
        </div>
      </div>
      {revealed && (
        <div className="mt-3 flex flex-col gap-2">
          <code className="rounded-lg border bg-card p-3 font-mono text-sm break-all select-all">
            {secret}
          </code>
          <p className="text-sm wrap-anywhere text-muted-foreground">{t("webhooks.secret")}</p>
        </div>
      )}
    </section>
  );
}
