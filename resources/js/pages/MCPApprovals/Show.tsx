import { Head, useForm } from "@inertiajs/react";
import { useTranslation } from "react-i18next";
import type { AssistantOperation } from "@/lib/assistant-permissions";
import { Brand } from "@/components/layout/brand";
import { Button } from "@/components/ui/button";
import {
  Card,
  CardContent,
  CardDescription,
  CardFooter,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";

type Value = string | number | boolean | null | Value[] | { [key: string]: Value };

interface Approval {
  id: number;
  company: string;
  client: string;
  client_name: string;
  operation: AssistantOperation;
  review: { input: Value; effect: Value } | null;
  expires_at: string;
  approved: boolean | null;
  executed: boolean;
}

function Details({ value }: { value: Value }) {
  const { t } = useTranslation("auth");
  if (value === null) return <span>—</span>;
  if (typeof value !== "object")
    return <bdi className="whitespace-pre-wrap wrap-anywhere">{String(value)}</bdi>;
  if (Array.isArray(value))
    return (
      <ul>
        {value.map((item, index) => (
          <li key={index}>
            <Details value={item} />
          </li>
        ))}
      </ul>
    );
  const labels: Record<string, string> = {
    automatic_invoice_templates: t("approval.templates"),
    previous_email: t("approval.oldEmail"),
    new_email: t("approval.newEmail"),
  };
  return (
    <dl className="grid gap-3">
      {Object.entries(value).map(([key, item]) => (
        <div key={key} className="grid gap-1 sm:grid-cols-3">
          <dt className="text-muted-foreground capitalize">
            {labels[key] ?? key.replaceAll("_", " ")}
          </dt>
          <dd className="min-w-0 sm:col-span-2">
            <Details value={item} />
          </dd>
        </div>
      ))}
    </dl>
  );
}

export default function Show({ approval }: { approval: Approval }) {
  const { t, i18n } = useTranslation("auth");
  const form = useForm({ approve: false });
  function decide(approve: boolean) {
    form.transform(() => ({ approve }));
    form.patch(`/mcp/approvals/${approval.id}`, { replace: true });
  }
  return (
    <>
      <Head title={t("approval.title")} />
      <main className="mx-auto my-auto grid w-full max-w-2xl gap-5 p-4 md:p-8">
        <Brand />
        <h1 className="text-2xl font-bold">{t("approval.title")}</h1>
        <Card>
          <CardHeader>
            <CardDescription>
              <bdi>{approval.company}</bdi> · <bdi>{approval.client_name}</bdi>
            </CardDescription>
            <CardTitle>{t(`operations.${approval.operation}`)}</CardTitle>
          </CardHeader>
          {approval.review ? (
            <>
              <CardContent className="grid gap-5">
                <Details value={approval.review.effect} />
                <div className="border-t pt-4">
                  <Details value={approval.review.input} />
                </div>
                <p className="text-muted-foreground">
                  {t("approval.notice", {
                    time: new Date(approval.expires_at).toLocaleString(i18n.language, {
                      dateStyle: "short",
                      timeStyle: "short",
                    }),
                  })}
                </p>
              </CardContent>
              <CardFooter>
                <div className="ml-auto flex flex-wrap justify-end gap-3">
                  <Button
                    variant="outline"
                    disabled={form.processing}
                    onClick={() => decide(false)}
                  >
                    {t("approval.deny")}
                  </Button>
                  <Button disabled={form.processing} onClick={() => decide(true)}>
                    {t("approval.allow")}
                  </Button>
                </div>
              </CardFooter>
            </>
          ) : (
            <CardContent role="status">
              {approval.executed
                ? t("approval.executed")
                : approval.approved
                  ? t("approval.approved")
                  : t("approval.denied")}
            </CardContent>
          )}
        </Card>
      </main>
    </>
  );
}
