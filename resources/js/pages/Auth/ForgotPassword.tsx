import { useEffect, useState } from "react";
import { Link, useForm } from "@inertiajs/react";
import { MailCheckIcon, SendIcon } from "@/components/icons";
import { useTranslation } from "react-i18next";

import { AuthCard } from "@/components/layout/auth-card";
import { Button } from "@/components/ui/button";
import { Field, FieldError, FieldGroup, FieldLabel } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { Spinner } from "@/components/ui/spinner";

const RESEND_SECONDS = 60;

interface Props {
  status: string | null;
  mailAvailable: boolean;
}

export default function ForgotPassword({ status, mailAvailable }: Props) {
  const { t } = useTranslation("auth");
  if (mailAvailable) return <ResetLinkForm status={status} />;
  return (
    <AuthCard title={t("forgot.unavailable")}>
      <p className="text-muted-foreground">{t("forgot.setup")}</p>
      <Link href="/login" className="mt-7 inline-block font-semibold">
        {t("forgot.signIn")}
      </Link>
    </AuthCard>
  );
}

function ResetLinkForm({ status }: { status: string | null }) {
  const { t } = useTranslation("auth");
  const form = useForm({ email: "" });
  const [submitted, setSubmitted] = useState<{ email: string; until: number }>();
  const [remaining, setRemaining] = useState(0);
  const sent =
    !!status && !form.hasErrors && submitted?.email === form.data.email.trim().toLowerCase();
  const waiting = sent && remaining > 0;
  useEffect(() => {
    if (!submitted) return;
    const timer = window.setInterval(() => {
      const seconds = Math.max(0, Math.ceil((submitted.until - Date.now()) / 1000));
      setRemaining(seconds);
      if (!seconds) clearInterval(timer);
    }, 1000);
    return () => clearInterval(timer);
  }, [submitted]);
  return (
    <AuthCard title={t(sent ? "forgot.sent" : "forgot.title")}>
      <p role="status" className="text-muted-foreground">
        {t(sent ? "forgot.sentText" : "forgot.text")}
      </p>
      <form
        className="mt-7"
        onSubmit={(e) => {
          e.preventDefault();
          if (form.processing || waiting) return;
          form.post("/forgot-password", {
            onSuccess: () => {
              setSubmitted({
                email: form.data.email.trim().toLowerCase(),
                until: Date.now() + RESEND_SECONDS * 1000,
              });
              setRemaining(RESEND_SECONDS);
            },
          });
        }}
      >
        <FieldGroup className="gap-5">
          <Field data-invalid={!!form.errors.email}>
            <FieldLabel htmlFor="email">{t("login.email")}</FieldLabel>
            <Input
              id="email"
              name="email"
              type="email"
              autoComplete="username"
              size="lg"
              required
              autoFocus
              aria-invalid={!!form.errors.email}
              value={form.data.email}
              onChange={(e) => form.setData("email", e.target.value)}
            />
            {form.errors.email && <FieldError>{form.errors.email}</FieldError>}
          </Field>
          <Button
            type="submit"
            size="auth"
            variant={sent ? "outline" : "secondary"}
            disabled={form.processing || waiting}
          >
            {form.processing ? <Spinner /> : sent ? <MailCheckIcon /> : <SendIcon />}
            {t(sent ? "forgot.resend" : "forgot.submit")}
            {waiting && <span className="tabular-nums">{remaining} s</span>}
          </Button>
          <Link href="/login" className="self-center text-sm">
            {t("forgot.signIn")}
          </Link>
        </FieldGroup>
      </form>
    </AuthCard>
  );
}
