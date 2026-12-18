import { router, useForm } from "@inertiajs/react";
import { useTranslation } from "react-i18next";

import { inner, PageHeader, Panel } from "@/components/layout/page";
import { Alert, AlertDescription } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Spinner } from "@/components/ui/spinner";
import { useShellProps } from "@/features/navigation/lib/shell-props";
import { cn } from "cn";
import type { Invitation } from "@/types/members";

interface Props {
  invitation: Invitation;
  token: string;
  emailMatches: boolean;
}

export default function Create({ invitation, token, emailMatches }: Props) {
  const { t } = useTranslation("auth");
  const current = useShellProps().auth.user?.email ?? "";
  const form = useForm({ token });
  return (
    <Panel className="mt-4">
      <PageHeader title={t("invite.title", { account: invitation.account_name })} />
      <div className={cn(inner, "mx-auto flex max-w-xl flex-col items-center gap-6 py-12")}>
        <p className="text-center">{t("invite.forEmail", { email: invitation.email })}</p>
        {emailMatches ? (
          <form
            onSubmit={(e) => {
              e.preventDefault();
              form.post("/accepted-invitations");
            }}
          >
            <Button type="submit" variant="secondary" size="lg" disabled={form.processing}>
              {form.processing && <Spinner data-icon="inline-start" />}
              {t("invite.submit")}
            </Button>
          </form>
        ) : (
          <>
            <Alert>
              <AlertDescription>
                {t("invite.otherEmail", { current, email: invitation.email })}
              </AlertDescription>
            </Alert>
            <Button variant="outline" onClick={() => router.post("/logout")}>
              {t("invite.signOut")}
            </Button>
          </>
        )}
      </div>
    </Panel>
  );
}
