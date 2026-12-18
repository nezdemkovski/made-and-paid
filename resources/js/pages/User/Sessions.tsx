import { SettingsGroup } from "@/types/settings";
import { LaptopIcon, LogOutIcon, ShieldCheckIcon, SmartphoneIcon } from "@/components/icons";
import { useForm } from "@inertiajs/react";
import { useTranslation } from "react-i18next";

import { useConfirm } from "@/components/common/confirm";
import { Pagination } from "@/components/common/pagination";
import { SettingsEmpty } from "@/features/settings/components/settings-split";
import { SettingsArt } from "@/features/settings/components/settings-art";
import { SettingsPager } from "@/features/settings/components/settings-list";
import { PageHeader } from "@/components/layout/page";
import { Button } from "@/components/ui/button";
import { dateTime } from "@/lib/format";
import type { Paginator } from "@/types/shared";

interface Device {
  id: string;
  ip_address: string | null;
  user_agent: string | null;
  last_activity: string;
  device: string | null;
}

function DeviceInfo({ session }: { session: Device }) {
  const { t } = useTranslation("auth");
  const Icon = /Android|iPhone|iPad|Mobile/i.test(session.user_agent ?? "")
    ? SmartphoneIcon
    : LaptopIcon;
  return (
    <div className="flex min-w-0 items-center gap-3">
      <Icon className="size-5 shrink-0 text-muted-foreground" />
      <div className="min-w-0 wrap-anywhere">
        <div className="font-semibold">{session.device ?? t("user.sessions.unknownDevice")}</div>
        {session.ip_address && (
          <div className="text-sm text-muted-foreground tabular-nums">IP {session.ip_address}</div>
        )}
      </div>
    </div>
  );
}

export default function Sessions({
  currentSession,
  sessions,
}: {
  currentSession: Device | null;
  sessions: Paginator<Device>;
}) {
  const { t } = useTranslation("auth");
  const form = useForm({});
  const [confirm, dialog] = useConfirm();
  const page = sessions.data.length === 1 ? sessions.current_page - 1 : sessions.current_page;
  const end = (id: string) =>
    form.delete(
      `/settings/user/sessions/${encodeURIComponent(id)}${page > 1 ? `?page=${page}` : ""}`,
      {
        preserveScroll: true,
      },
    );
  if (!sessions.total) {
    return (
      <>
        <PageHeader title={t("user.sessions.title")} />
        <SettingsEmpty
          art={<SettingsArt group={SettingsGroup.Security} large />}
          title={t("user.sessions.current")}
          description={t("user.sessions.onlyThis")}
        >
          {currentSession && <DeviceInfo session={currentSession} />}
        </SettingsEmpty>
      </>
    );
  }
  return (
    <>
      <PageHeader title={t("user.sessions.title")} />
      {dialog}
      <div className="settings-stack">
        {currentSession && (
          <section className="flex flex-wrap items-center justify-between gap-3">
            <DeviceInfo session={currentSession} />
            <span className="flex items-center gap-2 text-sm font-bold">
              <ShieldCheckIcon className="size-5" />
              {t("user.sessions.current")}
            </span>
          </section>
        )}
        <section aria-labelledby="other-sessions">
          <div className="flex flex-wrap items-center justify-between gap-3 pb-3">
            <h2 className="flex items-center gap-2 text-lg" id="other-sessions">
              {t("user.sessions.other")}{" "}
              <span className="text-muted-foreground tabular-nums">{sessions.total}</span>
            </h2>
            <Button
              variant="outline"
              size="sm"
              disabled={form.processing}
              onClick={() =>
                confirm({
                  title: t("user.sessions.endAll"),
                  description: t("user.sessions.keepThis"),
                  confirm: t("user.sessions.signOutOthers"),
                  destructive: true,
                  onConfirm: () => form.delete("/settings/user/sessions"),
                })
              }
            >
              <LogOutIcon />
              {t("user.sessions.signOutOthers")}
            </Button>
          </div>
          <ul>
            {sessions.data.map((s) => {
              const at = dateTime(s.last_activity);
              return (
                <li
                  key={s.id}
                  className="settings-row grid grid-cols-[1fr_auto] items-center gap-x-3 gap-y-1 py-4 sm:grid-cols-[1fr_auto_auto] sm:gap-x-6"
                >
                  <DeviceInfo session={s} />
                  <time
                    dateTime={s.last_activity}
                    className="col-start-1 pl-8 text-sm text-muted-foreground tabular-nums sm:col-auto sm:pl-0"
                  >
                    <span className="mr-1 sm:block sm:text-xs">
                      {t("user.sessions.lastActive")}
                    </span>
                    {at.date} · {at.time}
                  </time>
                  <div className="col-start-2 row-span-2 row-start-1 sm:col-auto sm:row-auto">
                    <Button
                      variant="outline"
                      size="sm"
                      disabled={form.processing}
                      onClick={() => end(s.id)}
                    >
                      {t("user.sessions.signOut")}
                    </Button>
                  </div>
                </li>
              );
            })}
          </ul>
          {sessions.last_page > 1 && (
            <SettingsPager>
              <Pagination links={sessions.links} />
            </SettingsPager>
          )}
        </section>
      </div>
    </>
  );
}
