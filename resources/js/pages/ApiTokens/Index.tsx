import { passwordProtected } from "@/features/settings/lib/password-confirmation";
import { SettingsGroup } from "@/types/settings";
import { SettingsEmpty } from "@/features/settings/components/settings-split";
import { SettingsArt } from "@/features/settings/components/settings-art";
import { SettingsList } from "@/features/settings/components/settings-list";
import type { IssuedAPIToken as Issued } from "@/types/flash";
import { router, useForm, usePage } from "@inertiajs/react";
import { CopyIcon, KeyRoundIcon } from "@/components/icons";
import { useState } from "react";
import { useTranslation } from "react-i18next";

import { useConfirm } from "@/components/common/confirm";
import { FormRow } from "@/components/common/form-row";
import { PageHeader } from "@/components/layout/page";
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Checkbox } from "@/components/ui/checkbox";
import {
  Field,
  FieldError,
  FieldGroup,
  FieldLabel,
  FieldLegend,
  FieldSet,
} from "@/components/ui/field";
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

const APIScope = {
  Read: "api:read",
  Write: "api:write",
  Webhooks: "api:webhooks",
} as const;

type APIScope = (typeof APIScope)[keyof typeof APIScope];

const scopeLabel = {
  [APIScope.Read]: "apiTokens.scope.read",
  [APIScope.Write]: "apiTokens.scope.write",
  [APIScope.Webhooks]: "apiTokens.scope.webhooks",
} as const;

interface APIToken {
  id: number;
  name: string;
  scopes: APIScope[];
  expires_at: string;
  last_used_at: string | null;
  created_at: string;
}

const settingsUrl = "/settings/user/api-credentials";

export default function Index({ tokens }: { tokens: APIToken[] }) {
  const { t } = useTranslation("auth");
  const issued = usePage().flash.issuedAPIToken;
  const form = useForm({ name: "", scopes: [APIScope.Read] as APIScope[] });
  const scopeError = Object.entries(form.errors).find(
    ([key]) => key === "scopes" || key.startsWith("scopes."),
  )?.[1];
  const [confirm, dialog] = useConfirm();
  const [creating, setCreating] = useState(false);

  const revoke = (token: APIToken) =>
    confirm({
      title: t("apiTokens.revokeTitle", { name: token.name }),
      description: t("apiTokens.revokeText"),
      confirm: t("apiTokens.revokeConfirm"),
      destructive: true,
      onConfirm: () =>
        new Promise<void>((resolve) =>
          router.delete(`${settingsUrl}/${token.id}`, {
            ...passwordProtected,
            preserveScroll: true,
            onFinish: () => resolve(),
          }),
        ),
    });

  const intro = t("apiTokens.intro");
  if (!tokens.length && !creating && !issued) {
    return (
      <>
        <PageHeader title={t("apiTokens.title")} />
        <SettingsEmpty
          art={<SettingsArt group={SettingsGroup.Security} large />}
          title={t("apiTokens.empty")}
          description={intro}
        >
          <Button variant="secondary" size="lg" onClick={() => setCreating(true)}>
            <KeyRoundIcon data-icon="inline-start" />
            {t("apiTokens.create")}
          </Button>
        </SettingsEmpty>
      </>
    );
  }
  return (
    <>
      <PageHeader title={t("apiTokens.title")} />
      <section className="grid gap-6" aria-labelledby="api-tokens">
        <h2 id="api-tokens" className="text-xl">
          {t("apiTokens.heading")}
        </h2>
        <p className="text-sm wrap-anywhere text-muted-foreground">{intro}</p>

        {issued && <IssuedToken issued={issued} />}

        <form
          onSubmit={(e) => {
            e.preventDefault();
            form.post(settingsUrl, {
              ...passwordProtected,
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
              label={t("apiTokens.name")}
              htmlFor="tokenName"
              hint={t("apiTokens.nameHint")}
              required
            >
              <Input
                id="tokenName"
                required
                className="max-w-sm"
                aria-invalid={!!form.errors.name}
                value={form.data.name}
                onChange={(e) => form.setData("name", e.target.value)}
              />
              {form.errors.name && <FieldError className="w-full">{form.errors.name}</FieldError>}
            </FormRow>
            <FieldSet aria-describedby={scopeError ? "api-scope-error" : undefined}>
              <FieldLegend variant="label">{t("apiTokens.permissions")}</FieldLegend>
              <FieldGroup className="gap-2">
                {Object.values(APIScope).map((scope) => (
                  <Field key={scope} orientation="horizontal">
                    <Checkbox
                      id={scope}
                      checked={form.data.scopes.includes(scope)}
                      onCheckedChange={(checked) =>
                        form.setData(
                          "scopes",
                          checked
                            ? [...form.data.scopes, scope]
                            : form.data.scopes.filter((selected) => selected !== scope),
                        )
                      }
                    />
                    <FieldLabel htmlFor={scope}>{t(scopeLabel[scope])}</FieldLabel>
                  </Field>
                ))}
              </FieldGroup>
              {scopeError && <FieldError id="api-scope-error">{scopeError}</FieldError>}
            </FieldSet>
            <div className="flex justify-center">
              <Button
                type="submit"
                variant="secondary"
                disabled={form.processing || form.data.scopes.length === 0}
              >
                {form.processing ? (
                  <Spinner data-icon="inline-start" />
                ) : (
                  <KeyRoundIcon data-icon="inline-start" />
                )}
                {t("apiTokens.create")}
              </Button>
            </div>
          </FieldGroup>
        </form>

        {tokens.length > 0 && (
          <SettingsList pageFooter items={tokens} text={(item) => item.name}>
            {(rows) => (
              <Table variant="receipt">
                <TableHeader>
                  <TableRow>
                    <TableHead>{t("apiTokens.name")}</TableHead>
                    <TableHead>{t("apiTokens.permissions")}</TableHead>
                    <TableHead>{t("apiTokens.expiresAt")}</TableHead>
                    <TableHead>{t("apiTokens.lastUsed")}</TableHead>
                    <TableHead className="w-0" />
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {rows.map((token) => (
                    <TableRow key={token.id}>
                      <TableCell entry="title">{token.name}</TableCell>
                      <TableCell caption={t("apiTokens.permissions")}>
                        {token.scopes.map((scope) => t(scopeLabel[scope])).join(", ")}
                      </TableCell>
                      <TableCell caption={t("apiTokens.expiresAt")}>
                        {at(token.expires_at)}
                      </TableCell>
                      <TableCell caption={t("apiTokens.lastUsed")}>
                        {token.last_used_at ? (
                          at(token.last_used_at)
                        ) : (
                          <span className="text-muted-foreground">{t("apiTokens.never")}</span>
                        )}
                      </TableCell>
                      <TableCell>
                        <Button
                          variant="outline"
                          size="sm"
                          aria-label={t("apiTokens.revokeLabel", { name: token.name })}
                          onClick={() => revoke(token)}
                        >
                          {t("apiTokens.revoke")}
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

function IssuedToken({ issued }: { issued: Issued }) {
  const { t } = useTranslation("auth");
  return (
    <Alert>
      <KeyRoundIcon />
      <AlertTitle>{t("apiTokens.issuedTitle", { name: issued.name })}</AlertTitle>
      <AlertDescription>
        <div className="grid gap-3">
          <p>{t("apiTokens.issuedText")}</p>
          <CopyField id="issuedAPIToken" label={t("apiTokens.token")} value={issued.token} />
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
          {copied ? t("apiTokens.copied") : t("apiTokens.copy")}
        </Button>
      </div>
    </Field>
  );
}
