import { SettingsGroup } from "@/types/settings";
import { SettingsEmpty } from "@/features/settings/components/settings-split";
import { SettingsArt } from "@/features/settings/components/settings-art";
import { SettingsList } from "@/features/settings/components/settings-list";
import type { IssuedCredential as Issued } from "@/types/flash";
import { router, useForm, usePage } from "@inertiajs/react";
import { CopyIcon, KeyRoundIcon } from "@/components/icons";
import { useState } from "react";
import { useTranslation } from "react-i18next";

import { useConfirm } from "@/components/common/confirm";
import { FormRow } from "@/components/common/form-row";
import { PageHeader } from "@/components/layout/page";
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Field, FieldError, FieldGroup, FieldLabel } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { Spinner } from "@/components/ui/spinner";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { dateTime } from "@/lib/format";
import { copyText } from "@/lib/copy-text";

interface Credential {
  id: number;
  name: string;
  client_id: string;
  last_used_at: string | null;
  created_at: string;
}

const tokenUrl = "/api/oauth/token";

export default function Index({ credentials }: { credentials: Credential[] }) {
  const { t } = useTranslation("auth");
  const issued = usePage().flash.issuedCredential;
  const form = useForm({ name: "" });
  const [confirm, dialog] = useConfirm();
  const [creating, setCreating] = useState(false);

  const revoke = (c: Credential) =>
    confirm({
      title: t("apiCredentials.revokeTitle", { name: c.name }),
      description: t("apiCredentials.revokeText"),
      confirm: t("apiCredentials.revokeConfirm"),
      destructive: true,
      onConfirm: () =>
        new Promise<void>((resolve) =>
          router.delete(`/settings/user/api-credentials/${c.id}`, {
            preserveScroll: true,
            onFinish: () => resolve(),
          }),
        ),
    });

  const intro = t("apiCredentials.intro", { url: `POST ${window.location.origin}${tokenUrl}` });
  if (!credentials.length && !creating && !issued) {
    return (
      <>
        <PageHeader title={t("apiCredentials.title")} />
        <SettingsEmpty
          art={<SettingsArt group={SettingsGroup.Security} large />}
          title={t("apiCredentials.empty")}
          description={intro}
        >
          <Button variant="secondary" size="lg" onClick={() => setCreating(true)}>
            <KeyRoundIcon data-icon="inline-start" />
            {t("apiCredentials.create")}
          </Button>
        </SettingsEmpty>
      </>
    );
  }
  return (
    <>
      <PageHeader title={t("apiCredentials.title")} />
      <section className="grid gap-6" aria-labelledby="api-credentials">
        <h2 id="api-credentials" className="text-xl">
          {t("apiCredentials.heading")}
        </h2>
        <p className="text-sm wrap-anywhere text-muted-foreground">{intro}</p>

        {issued && <IssuedCredential issued={issued} />}

        <form
          onSubmit={(e) => {
            e.preventDefault();
            form.post("/settings/user/api-credentials", {
              preserveScroll: true,
              onSuccess: () => {
                form.reset();
                setCreating(false);
              },
            });
          }}
        >
          <FieldGroup className="gap-4">
            <FormRow
              label={t("apiCredentials.name")}
              htmlFor="credentialName"
              hint={t("apiCredentials.nameHint")}
              required
            >
              <Input
                id="credentialName"
                required
                className="max-w-sm"
                aria-invalid={!!form.errors.name}
                value={form.data.name}
                onChange={(e) => form.setData("name", e.target.value)}
              />
              {form.errors.name && <FieldError className="w-full">{form.errors.name}</FieldError>}
            </FormRow>
            <div className="flex justify-center">
              <Button type="submit" variant="secondary" disabled={form.processing}>
                {form.processing ? (
                  <Spinner data-icon="inline-start" />
                ) : (
                  <KeyRoundIcon data-icon="inline-start" />
                )}
                {t("apiCredentials.create")}
              </Button>
            </div>
          </FieldGroup>
        </form>

        {credentials.length > 0 && (
          <SettingsList
            pageFooter
            items={credentials}
            text={(item) => [item.name, item.client_id].join(" ")}
          >
            {(rows) => (
              <Table variant="receipt">
                <TableHeader>
                  <TableRow>
                    <TableHead>{t("apiCredentials.name")}</TableHead>
                    <TableHead>{t("apiCredentials.clientId")}</TableHead>
                    <TableHead className="hidden md:table-cell">
                      {t("apiCredentials.createdAt")}
                    </TableHead>
                    <TableHead>{t("apiCredentials.lastUsed")}</TableHead>
                    <TableHead className="w-0" />
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {rows.map((c) => (
                    <TableRow key={c.id}>
                      <TableCell entry="title">{c.name}</TableCell>
                      <TableCell
                        caption={t("apiCredentials.clientId")}
                        truncate
                        className="max-w-40"
                      >
                        <code className="text-sm">{c.client_id}</code>
                      </TableCell>
                      <TableCell className="hidden md:table-cell">{at(c.created_at)}</TableCell>
                      <TableCell caption={t("apiCredentials.lastUsed")}>
                        {c.last_used_at ? (
                          at(c.last_used_at)
                        ) : (
                          <span className="text-muted-foreground">{t("apiCredentials.never")}</span>
                        )}
                      </TableCell>
                      <TableCell>
                        <Button
                          variant="outline"
                          size="sm"
                          aria-label={t("apiCredentials.revokeLabel", { name: c.name })}
                          onClick={() => revoke(c)}
                        >
                          {t("apiCredentials.revoke")}
                        </Button>
                      </TableCell>
                    </TableRow>
                  ))}
                </TableBody>
              </Table>
            )}
          </SettingsList>
        )}
      </section>
      {dialog}
    </>
  );
}

function at(iso: string) {
  const { date, time } = dateTime(iso);
  return `${date} ${time}`;
}

function IssuedCredential({ issued }: { issued: Issued }) {
  const { t } = useTranslation("auth");
  return (
    <Alert>
      <KeyRoundIcon />
      <AlertTitle>{t("apiCredentials.issuedTitle", { name: issued.name })}</AlertTitle>
      <AlertDescription>
        <div className="grid gap-3">
          <p>{t("apiCredentials.issuedText")}</p>
          <CopyField
            id="issuedClientId"
            label={t("apiCredentials.clientId")}
            value={issued.client_id}
          />
          <CopyField
            id="issuedClientSecret"
            label={t("apiCredentials.clientSecret")}
            value={issued.client_secret}
          />
        </div>
      </AlertDescription>
    </Alert>
  );
}

function CopyField({ id, label, value }: { id: string; label: string; value: string }) {
  const { t } = useTranslation("auth");
  const [copied, setCopied] = useState(false);
  return (
    <Field>
      <FieldLabel htmlFor={id}>{label}</FieldLabel>
      <div className="flex gap-2">
        <Input id={id} readOnly value={value} onFocus={(e) => e.target.select()} />
        <Button
          type="button"
          variant="outline"
          onClick={() => void copyText(value).then(() => setCopied(true))}
        >
          <CopyIcon data-icon="inline-start" />
          {copied ? t("apiCredentials.copied") : t("apiCredentials.copy")}
        </Button>
      </div>
    </Field>
  );
}
