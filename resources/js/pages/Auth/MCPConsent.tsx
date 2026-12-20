import { WriteScope, writeScope } from "@/lib/assistant-permissions";
import { useForm } from "@inertiajs/react";
import { useTranslation } from "react-i18next";
import { ConnectionPermissions } from "@/components/common/connection-permissions";
import { TriangleAlertIcon } from "@/components/icons";
import { AuthCard } from "@/components/layout/auth-card";
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Switch } from "@/components/ui/switch";
import { Initials } from "@/components/common/initials";
import { OfflineAccessScope } from "@/types/mcp";
import { identityText, type Identity } from "@/lib/identities";

interface Props {
  companies: { id: number; name: string; identities: Identity[] }[];
  nonce: string;
  offline: boolean;
  scopes: string[];
  clientName: string;
  clientId: string;
  unverified: boolean;
  callback: string;
  email: string;
}

export default function MCPConsent({
  companies,
  nonce,
  offline,
  scopes: requested,
  clientName,
  clientId,
  unverified,
  callback,
  email,
}: Props) {
  const { t } = useTranslation("auth");
  const available = offline ? [...requested, OfflineAccessScope] : requested;
  const form = useForm({
    nonce,
    companies: companies.length === 1 ? [{ account_id: companies[0].id, scopes: available }] : [],
  });
  const selected = form.data.companies;
  const writes = selected.some((c) => c.scopes.some(writeScope));
  function choose(id: number, scopes?: string[]) {
    const others = selected.filter((c) => c.account_id !== id);
    form.setData("companies", scopes ? [...others, { account_id: id, scopes }] : others);
  }
  function decide(approve: boolean) {
    form.transform((data) => ({ ...data, approve }));
    form.post("/oauth/authorize", { replace: true });
  }
  return (
    <AuthCard
      wide
      title={unverified ? t("connection.verifyTitle") : t("connection.title", { app: clientName })}
    >
      <div className="mt-3 grid gap-4 wrap-anywhere">
        <p className="text-sm text-muted-foreground">{email}</p>
        {unverified && (
          <Alert>
            <TriangleAlertIcon />
            <AlertTitle>{t("connection.unverified")}</AlertTitle>
            <AlertDescription>
              <p>{t("connection.warning")}</p>
              <dl className="grid gap-2">
                <div>
                  <dt className="font-bold">{t("connection.appName")}</dt>
                  <dd className="break-all">
                    <bdi>{clientName}</bdi>
                  </dd>
                </div>
                <div>
                  <dt className="font-bold">{t("connection.clientId")}</dt>
                  <dd className="font-mono break-all">
                    <bdi dir="ltr">{clientId}</bdi>
                  </dd>
                </div>
                <div>
                  <dt className="font-bold">{t("connection.callback")}</dt>
                  <dd className="font-mono break-all">
                    <bdi dir="ltr">{callback}</bdi>
                  </dd>
                </div>
              </dl>
            </AlertDescription>
          </Alert>
        )}
        {!unverified && (
          <p className="text-sm">
            {t("connection.redirect")}{" "}
            <bdi dir="ltr" className="break-all">
              {callback}
            </bdi>
          </p>
        )}
        {companies.length === 0 ? (
          <p role="status">{t("connection.unavailable")}</p>
        ) : (
          <>
            <p className="font-bold">{t("connection.select")}</p>
            {requested.some(writeScope) && (
              <div className="text-sm">
                <p>{t("connection.write")}</p>
                <details>
                  <summary className="w-fit cursor-pointer rounded-md py-1 font-bold text-primary hover:link-mark focus-visible:shadow-focus">
                    {t("connection.approvalTitle")}
                  </summary>
                  <p>{t("connection.approvalRules")}</p>
                </details>
              </div>
            )}
            <div className="grid gap-3">
              {companies.map((c) => {
                const choice = selected.find((item) => item.account_id === c.id);
                const permissions = choice?.scopes.filter((s) => s !== OfflineAccessScope) ?? [];
                const changes = permissions.filter(writeScope).length;
                return (
                  <section key={c.id} aria-label={c.name} className="rounded-2xl border p-4">
                    <label className="flex items-center gap-3 font-semibold">
                      <Initials name={c.name} />
                      <span className="min-w-0 flex-1 wrap-anywhere">
                        {c.name}
                        {c.identities.length > 0 && (
                          <span className="block text-xs text-muted-foreground">
                            {c.identities.map(identityText).join(" · ")}
                          </span>
                        )}
                      </span>
                      <Switch
                        data-company={c.id}
                        aria-label={c.name}
                        checked={!!choice}
                        disabled={form.processing}
                        onCheckedChange={(v) => choose(c.id, v ? available : undefined)}
                      />
                    </label>
                    {choice && (
                      <div className="mt-3 grid gap-1 text-sm">
                        <div className="flex flex-wrap items-baseline gap-x-3 gap-y-1">
                          <strong>
                            {t(
                              changes
                                ? "connection.changes"
                                : permissions.length
                                  ? "connection.read"
                                  : "connection.empty",
                            )}
                          </strong>
                          {permissions.length > 0 && (
                            <span>
                              {t("connection.counts", {
                                reads: permissions.length - changes,
                                writes: changes,
                              })}
                            </span>
                          )}
                        </div>
                        <p className="text-muted-foreground">
                          {t(
                            choice.scopes.includes(OfflineAccessScope)
                              ? "connection.offline"
                              : "connection.once",
                          )}
                        </p>
                        <details>
                          <summary className="w-fit cursor-pointer rounded-md py-2 font-bold text-primary hover:link-mark focus-visible:shadow-focus">
                            {t("connection.edit")}
                          </summary>
                          <ConnectionPermissions
                            scopes={available}
                            selected={choice.scopes}
                            disabled={form.processing}
                            onChange={(v) => choose(c.id, v)}
                          />
                        </details>
                      </div>
                    )}
                  </section>
                );
              })}
            </div>
          </>
        )}
        <div className="sticky bottom-0 z-10 flex flex-wrap justify-end gap-3 border-t bg-card py-4">
          <Button variant="outline" disabled={form.processing} onClick={() => decide(false)}>
            {t("approval.deny")}
          </Button>
          <Button
            disabled={
              !selected.length ||
              selected.some((c) => !c.scopes.some((s) => s !== OfflineAccessScope)) ||
              form.processing
            }
            onClick={() => decide(true)}
          >
            {t(writes ? "connection.allowWrite" : "connection.allow")}
          </Button>
        </div>
      </div>
    </AuthCard>
  );
}
