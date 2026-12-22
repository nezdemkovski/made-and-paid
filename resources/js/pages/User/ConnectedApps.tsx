import { SettingsGroup } from "@/types/settings";
import { router, useForm } from "@inertiajs/react";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import type { AssistantOperation } from "@/lib/assistant-permissions";
import { useConfirm } from "@/components/common/confirm";
import { ConnectionPermissions } from "@/components/common/connection-permissions";
import { AssistantIcon, CopyIcon, PlusIcon } from "@/components/icons";
import { PageHeader } from "@/components/layout/page";
import { Button } from "@/components/ui/button";
import { Initials } from "@/components/common/initials";
import { changeSummary } from "@/lib/assistant-permissions";
import { useCanLeave } from "@/features/settings/lib/pending-changes";
import { SettingsForm } from "@/features/settings/components/settings-form";
import { SettingsArt } from "@/features/settings/components/settings-art";
import { SettingsDetail, SettingsSplit } from "@/features/settings/components/settings-split";
import { dateTime } from "@/lib/format";
import { copyText } from "@/lib/copy-text";
import { OfflineAccessScope } from "@/types/mcp";

interface Company {
  id: number;
  name: string;
  disabled: boolean;
}
interface Connection {
  account_id: number;
  grant_id: string;
  id: string;
  company: string;
  client_name: string;
  scopes: string[];
  created_at: string;
  last_used_at: string | null;
  expires_at: string;
  activity: { operation: AssistantOperation; success: boolean; at: string }[];
}
interface SetupProps {
  serverUrl: string;
  claude: boolean;
  automaticRegistration: boolean;
}

function Timestamp({ value }: { value: string }) {
  const at = dateTime(value);
  return (
    <time dateTime={value} className="tabular-nums">
      {at.date} · {at.time}
    </time>
  );
}

function CopyValue({ value }: { value: string }) {
  const { t } = useTranslation("auth");
  const [copied, setCopied] = useState(false);
  const [failed, setFailed] = useState(false);
  async function copy() {
    try {
      await copyText(value);
      setCopied(true);
      setFailed(false);
    } catch {
      setFailed(true);
    }
  }
  return (
    <div className="flex flex-wrap items-center gap-2">
      <code className="min-w-0 grow basis-56 text-sm break-all select-all">{value}</code>
      <Button type="button" size="sm" variant="outline" onClick={() => void copy()}>
        <CopyIcon />
        {t(copied ? "apiCredentials.copied" : "apiCredentials.copy")}
      </Button>
      {failed && (
        <p role="status" className="w-full text-sm">
          {t("connection.manualCopy")}
        </p>
      )}
    </div>
  );
}

function Setup({ serverUrl, claude, automaticRegistration }: SetupProps) {
  const { t } = useTranslation("settings", { keyPrefix: "connections" });
  const url = new URL(serverUrl);
  const local =
    url.protocol !== "https:" || ["localhost", "127.0.0.1", "[::1]"].includes(url.hostname);
  return (
    <SettingsDetail
      title={t("setup")}
      hint={t("start")}
      icon={<AssistantIcon className="size-9 shrink-0" />}
    >
      <div className="grid gap-2">
        <h3 className="font-bold">{t("address")}</h3>
        <CopyValue value={serverUrl} />
      </div>
      <div className="grid gap-1">
        {(
          [
            ["ChatGPT", local ? "local" : "chatgpt"],
            ["Cursor", "cursor"],
          ] as const
        ).map(([name, instructions]) => (
          <details key={name} className="settings-row py-3">
            <summary className="cursor-pointer font-bold">{name}</summary>
            <p className="mt-3 text-sm">{t(automaticRegistration ? instructions : "allowlist")}</p>
          </details>
        ))}
        <details className="settings-row py-3">
          <summary className="cursor-pointer font-bold">Claude Code</summary>
          <div className="mt-3 grid gap-3 text-sm">
            {claude ? (
              <>
                <p>{t("command")}</p>
                <CopyValue
                  value={`claude mcp add --transport http --client-id claude-code --callback-port 39877 made-and-paid ${serverUrl}`}
                />
                <p>{t("login")}</p>
                <CopyValue value="claude mcp login made-and-paid" />
              </>
            ) : (
              <p>{t("allowlist")}</p>
            )}
          </div>
        </details>
      </div>
    </SettingsDetail>
  );
}

const hasAccess = (scopes: string[]) => scopes.some((scope) => scope !== OfflineAccessScope);

function Editor({ item }: { item: Connection }) {
  const { t } = useTranslation("settings", { keyPrefix: "connections" });
  const { t: operation } = useTranslation("auth", { keyPrefix: "operations" });
  const [confirm, dialog] = useConfirm();
  const form = useForm({ scopes: item.scopes });
  const path = "/settings/user/connected-apps/" + encodeURIComponent(item.id);
  const disconnect = () =>
    confirm({
      title: t("title", { app: item.client_name, company: item.company }),
      description: t("description"),
      confirm: t("disconnect"),
      destructive: true,
      onConfirm: () =>
        new Promise<void>((resolve) =>
          router.delete(path, { preserveScroll: true, onFinish: () => resolve() }),
        ),
    });
  const empty = !hasAccess(form.data.scopes);
  return (
    <div className="grid gap-4">
      {dialog}
      <dl className="grid grid-cols-1 gap-3 text-sm @md:grid-cols-3">
        {(
          [
            ["connected", item.created_at],
            ["lastUsed", item.last_used_at],
            ["expires", item.expires_at],
          ] as const
        ).map(([k, v]) => (
          <div key={k}>
            <dt className="text-xs text-muted-foreground">{t(k)}</dt>
            <dd>{v ? <Timestamp value={v} /> : t("never")}</dd>
          </div>
        ))}
      </dl>
      <details className="py-2">
        <summary className="cursor-pointer text-sm font-semibold">{t("activity")}</summary>
        {item.activity.length === 0 ? (
          <p className="mt-2 text-sm">{t("noCalls")}</p>
        ) : (
          <ul className="mt-2">
            {item.activity.map((entry, i) => (
              <li
                className="flex flex-wrap items-center justify-between gap-2 py-2 text-sm"
                key={entry.at + i}
              >
                <div>
                  <span className="wrap-anywhere">{operation(entry.operation)}</span>
                  <div className="text-xs text-muted-foreground">
                    <Timestamp value={entry.at} />
                  </div>
                </div>
                <span>{t(entry.success ? "success" : "failure")}</span>
              </li>
            ))}
          </ul>
        )}
      </details>
      {hasAccess(item.scopes) && (
        <SettingsForm
          form={form}
          disabled={empty}
          className="grid gap-3"
          onSave={(done) => form.patch(path, { preserveScroll: true, onSuccess: () => done() })}
        >
          <h3 className="font-bold">{t("permissions", { count: form.data.scopes.length })}</h3>
          <p className="text-sm text-muted-foreground">{t("restrict")}</p>
          <ConnectionPermissions
            scopes={item.scopes}
            selected={form.data.scopes}
            onChange={(v) => form.setData("scopes", v)}
            disabled={form.processing}
          />
          {empty && <p role="alert">{t("emptySelection")}</p>}
          {form.errors.scopes && <p role="alert">{t("conflict")}</p>}
        </SettingsForm>
      )}
      <div className="flex justify-end">
        <Button
          type="button"
          variant="outline"
          size="sm"
          disabled={form.processing || form.isDirty}
          onClick={disconnect}
        >
          {t("disconnect")}
        </Button>
      </div>
    </div>
  );
}

function Assistant({
  items,
  companies,
  connect,
}: {
  items: Connection[];
  companies: Company[];
  connect: () => void;
}) {
  const shared = new Set(items.map((item) => item.account_id));
  const others = companies.filter((c) => !shared.has(c.id));
  const { t } = useTranslation("settings", { keyPrefix: "connections" });
  const { t: permission } = useTranslation("auth");
  const canLeave = useCanLeave();
  const [open, setOpen] = useState<string | undefined>(
    items.length === 1 ? items[0].id : undefined,
  );
  return (
    <article>
      <SettingsDetail
        title={items[0].client_name}
        hint={t("personal")}
        icon={<AssistantIcon className="size-9 shrink-0" />}
      >
        {items.map((item) => {
          const summary = changeSummary(item.scopes, permission);
          const active = open === item.id;
          const toggle = () => setOpen(active ? undefined : item.id);
          return (
            <section key={item.id}>
              <button
                type="button"
                className="settings-row flex w-full items-center gap-3 py-3 text-left"
                aria-expanded={active}
                onClick={() => {
                  if (canLeave(toggle)) toggle();
                }}
              >
                <Initials name={item.company} />
                <span className="min-w-0 flex-1 wrap-anywhere">
                  <strong>{item.company}</strong>
                  <span className="block text-sm text-muted-foreground">
                    {summary ?? t(hasAccess(item.scopes) ? "view" : "noAccess")}
                  </span>
                </span>
                <span className="text-sm font-bold">{t(active ? "hide" : "manage")}</span>
              </button>
              {active && <Editor key={item.scopes.join(",")} item={item} />}
            </section>
          );
        })}
        {others.length > 0 && (
          <div className="grid gap-1">
            {others.map((c) => (
              <div key={c.id} className="flex items-center gap-3 py-3 text-sm">
                <Initials name={c.name} />
                <div className="min-w-0 flex-1 wrap-anywhere">
                  <strong>{c.name}</strong>
                  <p className="text-muted-foreground">{t(c.disabled ? "blocked" : "noAccess")}</p>
                </div>
                {!c.disabled && (
                  <Button
                    type="button"
                    variant="outline"
                    size="sm"
                    onClick={() => {
                      if (canLeave(connect)) connect();
                    }}
                  >
                    {t("connect")}
                  </Button>
                )}
              </div>
            ))}
          </div>
        )}
      </SettingsDetail>
    </article>
  );
}
export default function ConnectedApps({
  connections,
  companies,
  ...setup
}: SetupProps & { connections: Connection[]; companies: Company[] }) {
  const { t } = useTranslation("settings");
  const groups = Array.from(Map.groupBy(connections, (item) => item.grant_id).values());
  const [id, pick] = useState<string | undefined>(connections[0]?.grant_id);
  const [starting, setStarting] = useState(false);
  const index = groups.findIndex((items) => items[0].grant_id === id);
  const current = groups[index];
  return (
    <>
      <PageHeader title={t("menu.connectedApps.title")} />
      <SettingsSplit
        label={t("connections.list")}
        selected={index + 1}
        empty={{
          art: <SettingsArt group={SettingsGroup.Assistants} large />,
          title: t("connections.setup"),
          description: t("connections.start"),
        }}
        add={
          !groups.length
            ? {
                label: t("connections.connect"),
                active: starting,
                onClick: () => setStarting(true),
              }
            : undefined
        }
        items={
          groups.length
            ? [
                ...groups.map((items, i) => ({
                  id: i + 1,
                  title: items[0].client_name,
                  detail:
                    items.length === 1
                      ? items[0].company
                      : t("connections.companies", { count: items.length }),
                  keywords: items.map((item) => item.company).join(" "),
                  icon: <AssistantIcon className="size-5" />,
                  onSelect: () => pick(items[0].grant_id),
                })),
                {
                  id: 0,
                  title: t("connections.setup"),
                  detail: t("connections.setupHint"),
                  icon: <PlusIcon className="size-5" />,
                  onSelect: () => pick(undefined),
                },
              ]
            : []
        }
      >
        {current ? (
          <Assistant
            companies={companies}
            connect={() => pick(undefined)}
            items={current}
            key={current[0].grant_id}
          />
        ) : (
          <Setup {...setup} />
        )}
      </SettingsSplit>
    </>
  );
}
