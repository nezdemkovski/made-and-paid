import { VisitMethod } from "@/types/shared";
import { useState } from "react";
import { router, useForm, usePage } from "@inertiajs/react";
import { CopyIcon } from "@/components/icons";
import { Trans, useTranslation } from "react-i18next";

import { useConfirm } from "@/components/common/confirm";
import { PasswordField } from "@/components/common/password-input";
import { SignedInUsername } from "@/components/common/signed-in-username";
import { PageHeader } from "@/components/layout/page";
import { Button } from "@/components/ui/button";
import { Field, FieldError, FieldLabel } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { Spinner } from "@/components/ui/spinner";
import { SecurityPanel } from "@/features/auth/components/security-panel";
import { notify, notifyWarning } from "@/lib/notify";
import { useQrSvg } from "@/lib/use-qr-svg";
import { copyText } from "@/lib/copy-text";

interface Enrolment {
  uri: string;
  secret: string;
}

interface Props {
  enabled: boolean;
  enrolment: Enrolment | null;
}

function Layout({ title, children }: { title: string; children: React.ReactNode }) {
  return (
    <>
      <PageHeader title={title} />
      {children}
    </>
  );
}

export default function TwoFactor({ enabled, enrolment }: Props) {
  const { t } = useTranslation("auth");
  const flashed = usePage().flash.recoveryCodes;
  const [codes, setCodes] = useState<string[] | null>(null);
  const [showCodes, setShowCodes] = useState(false);
  if (flashed && flashed !== codes) {
    setCodes(flashed);
    if (enabled) setShowCodes(true);
  }

  if (showCodes && codes) {
    return (
      <Layout title={t("twoFactorSetup.codesTitle")}>
        <Codes codes={codes} />
      </Layout>
    );
  }
  if (enabled) {
    return (
      <Layout title={t("twoFactorSetup.disableTitle")}>
        <PasswordStep enabled />
      </Layout>
    );
  }
  if (enrolment) {
    return (
      <Layout title={t("twoFactorSetup.setupTitle")}>
        <Scan enrolment={enrolment} onConfirmed={() => setShowCodes(true)} />
      </Layout>
    );
  }
  return (
    <Layout title={t("twoFactorSetup.enableTitle")}>
      <PasswordStep />
    </Layout>
  );
}

function PasswordStep({ enabled = false }: { enabled?: boolean }) {
  const { t } = useTranslation("auth");
  const form = useForm({ password: "" });
  const regenerating = useForm({});
  const [confirm, dialog] = useConfirm();
  return (
    <SecurityPanel
      title={t(enabled ? "twoFactorSetup.chipOn" : "twoFactorSetup.heading")}
      description={t(enabled ? "twoFactorSetup.disableIntro" : "twoFactorSetup.intro")}
    >
      <form
        className="flex flex-col gap-5"
        onSubmit={(event) => {
          event.preventDefault();
          const field = event.currentTarget.querySelector<HTMLInputElement>("[data-password]");
          form.submit(
            enabled ? VisitMethod.Delete : VisitMethod.Post,
            "/settings/user/two-factor",
            {
              onError: () => {
                form.reset("password");
                field?.focus();
              },
            },
          );
        }}
      >
        <SignedInUsername />
        <PasswordField
          label={t("twoFactorSetup.password")}
          id="tf-password"
          name="password"
          autoComplete="current-password"
          required
          autoFocus={!enabled}
          error={form.errors.password}
          value={form.data.password}
          onChange={(e) => {
            form.setData("password", e.target.value);
            if (form.errors.password) form.clearErrors("password");
          }}
        />
        <Button
          type="submit"
          variant={enabled ? "destructive" : "secondary"}
          size="auth"
          disabled={form.processing}
        >
          {form.processing && <Spinner />}
          {t(enabled ? "twoFactorSetup.disable" : "twoFactorSetup.continue")}
        </Button>
      </form>
      {enabled ? (
        <div className="flex flex-col items-start gap-2 pt-3">
          <Button
            variant="outline"
            disabled={regenerating.processing}
            onClick={() =>
              confirm({
                title: t("twoFactorSetup.newCodes"),
                description: t("twoFactorSetup.newCodesHint"),
                confirm: t("twoFactorSetup.generate"),
                verifyPassword: true,
                onConfirm: () =>
                  regenerating.post("/settings/user/two-factor/recovery-codes", {
                    preserveState: true,
                  }),
              })
            }
          >
            {regenerating.processing && <Spinner />}
            {t("twoFactorSetup.newCodes")}
          </Button>
          <p className="text-sm text-muted-foreground">{t("twoFactorSetup.newCodesHint")}</p>
          {dialog}
        </div>
      ) : (
        <p className="text-sm leading-relaxed text-muted-foreground">
          <Trans t={t} i18nKey="twoFactorSetup.warning" components={{ b: <strong /> }} />
        </p>
      )}
    </SecurityPanel>
  );
}

async function copy(value: string, success: string, failure: string) {
  try {
    await copyText(value);
    notify(success);
  } catch {
    notifyWarning(failure);
  }
}

function Scan({ enrolment, onConfirmed }: { enrolment: Enrolment; onConfirmed: () => void }) {
  const { t } = useTranslation("auth");
  const form = useForm({ code: "" });
  const qr = useQrSvg(enrolment.uri) ?? "";
  return (
    <SecurityPanel
      identity={false}
      title={t("twoFactorSetup.scan")}
      description={t("twoFactorSetup.pair")}
      illustration={
        <div className="flex w-full flex-col items-center gap-3 py-3 text-center sm:gap-4 sm:py-4">
          <div
            className="aspect-square w-full max-w-52 rounded-xl border border-ink bg-white p-5 shadow-print md:max-w-64 [&_svg]:size-full"
            role="img"
            aria-label="QR"
            dangerouslySetInnerHTML={{ __html: qr }}
          />
          <div className="max-w-full text-sm font-medium">
            {t("twoFactorSetup.secret")}
            <div className="mt-2 flex items-center gap-2 rounded-xl bg-paper py-1 pr-1 pl-3">
              <code className="min-w-0 flex-1 font-mono text-xs font-bold break-all select-all sm:text-sm">
                {enrolment.secret}
              </code>
              <Button
                variant="view"
                size="icon"
                aria-label={t("twoFactorSetup.copyKey")}
                title={t("twoFactorSetup.copyKey")}
                onClick={() =>
                  void copy(
                    enrolment.secret,
                    t("twoFactorSetup.keyCopied"),
                    t("twoFactorSetup.copyFailed"),
                  )
                }
              >
                <CopyIcon />
              </Button>
            </div>
          </div>
        </div>
      }
    >
      <form
        className="flex flex-col gap-5"
        onSubmit={(e) => {
          e.preventDefault();
          form.transform((d) => ({ code: d.code.replace(/\s/g, "") }));
          form.post("/settings/user/two-factor/confirm", {
            preserveState: true,
            onSuccess: onConfirmed,
          });
        }}
      >
        <Field data-invalid={!!form.errors.code}>
          <FieldLabel htmlFor="tf-code">{t("twoFactorSetup.code")}</FieldLabel>
          <Input
            id="tf-code"
            required
            inputMode="numeric"
            autoComplete="one-time-code"
            placeholder="––– –––"
            size="code"
            aria-invalid={!!form.errors.code}
            value={form.data.code}
            onChange={(e) => form.setData("code", e.target.value)}
          />
          {form.errors.code && <FieldError>{form.errors.code}</FieldError>}
        </Field>
        <Button type="submit" variant="secondary" size="auth" disabled={form.processing}>
          {form.processing && <Spinner data-icon="inline-start" />}
          {t("twoFactorSetup.finish")}
        </Button>
      </form>
    </SecurityPanel>
  );
}

function Codes({ codes }: { codes: string[] }) {
  const { t } = useTranslation("auth");
  return (
    <SecurityPanel
      identity={false}
      title={t("twoFactorSetup.chipOn")}
      description={
        <Trans t={t} i18nKey="twoFactorSetup.codesKeep" components={{ b: <strong /> }} />
      }
    >
      <div className="py-4">
        <ul className="grid grid-cols-2 gap-1 text-center font-mono text-sm font-semibold tabular-nums sm:gap-2 sm:text-base">
          {codes.map((code) => (
            <li className="select-all" key={code}>
              {code}
            </li>
          ))}
        </ul>
        <div className="mt-2 flex justify-center pt-2 sm:mt-4 sm:pt-3">
          <Button
            variant="link-muted"
            size="inline"
            onClick={() =>
              void copy(
                codes.join("\n"),
                t("twoFactorSetup.copied"),
                t("twoFactorSetup.copyFailed"),
              )
            }
          >
            <CopyIcon data-icon="inline-start" />
            {t("twoFactorSetup.copy")}
          </Button>
        </div>
      </div>
      <p className="text-sm text-muted-foreground">{t("twoFactorSetup.codesUse")}</p>
      <Button variant="secondary" size="auth" onClick={() => router.visit("/settings/user")}>
        {t("twoFactorSetup.codesDone")}
      </Button>
    </SecurityPanel>
  );
}
