import { SettingsGroup } from "@/types/settings";
import { useCompanyClock } from "@/features/navigation/lib/use-company-clock";
import {
  UserPlusIcon,
  MailMinusIcon,
  MailPlusIcon,
  HistoryIcon,
  LinkIcon,
  LogInIcon,
  KeyRoundIcon,
  KeyIcon,
  KeySquareIcon,
  ShieldCheckIcon,
  ShieldOffIcon,
  MailIcon,
} from "@/components/icons";
import { useTranslation } from "react-i18next";
import { Pagination } from "@/components/common/pagination";
import { SettingsEmpty } from "@/features/settings/components/settings-split";
import { SettingsArt } from "@/features/settings/components/settings-art";
import { SettingsPager } from "@/features/settings/components/settings-list";
import { PageHeader } from "@/components/layout/page";
import { UserEventKind } from "@/types/identity";
import type { Paginator } from "@/types/shared";

interface UserEvent {
  id: number;
  kind: UserEventKind;
  detail: string | null;
  created_at: string;
}

const symbols = {
  [UserEventKind.MCPAppConnected]: LinkIcon,
  [UserEventKind.MCPAppDisconnected]: LinkIcon,
  [UserEventKind.APICredentialCreated]: KeyIcon,
  [UserEventKind.APICredentialRevoked]: KeySquareIcon,
  [UserEventKind.APITokenCreated]: KeyIcon,
  [UserEventKind.APITokenRevoked]: KeySquareIcon,
  [UserEventKind.MonthlySummaryOn]: MailPlusIcon,
  [UserEventKind.MonthlySummaryOff]: MailMinusIcon,
  [UserEventKind.UserCreated]: UserPlusIcon,
  [UserEventKind.SignedIn]: LogInIcon,
  [UserEventKind.EmailChanged]: MailIcon,
  [UserEventKind.PasswordReset]: KeyRoundIcon,
  [UserEventKind.PasswordChanged]: KeyRoundIcon,
  [UserEventKind.TwoFactorEnabled]: ShieldCheckIcon,
  [UserEventKind.TwoFactorDisabled]: ShieldOffIcon,
};

export default function Events({ events }: { events: Paginator<UserEvent> }) {
  const { t } = useTranslation("auth");
  const { relativeDateTime } = useCompanyClock();
  const entries = events.data.map((e) => ({ ...e, at: relativeDateTime(e.created_at) }));
  return (
    <>
      <PageHeader title={t("user.events.title")} />
      {events.total === 0 ? (
        <SettingsEmpty
          art={<SettingsArt group={SettingsGroup.Security} large />}
          title={t("user.events.empty")}
        />
      ) : (
        <ol>
          {entries.map((e, i) => {
            const Icon = symbols[e.kind] ?? HistoryIcon;
            return (
              <li key={e.id} className="not-first:has-[h2]:pt-6">
                {entries[i - 1]?.at.date !== e.at.date && (
                  <h2 className="pb-1 text-lg">{e.at.date}</h2>
                )}
                <div className="settings-row flex items-center gap-3 py-3">
                  <Icon className="size-4.5 shrink-0 text-muted-foreground" />
                  <div className="min-w-0 flex-1 wrap-anywhere">
                    {t(`user.events.kinds.${e.kind}`, { defaultValue: t("user.events.unknown") })}
                    {e.kind === UserEventKind.EmailChanged && e.detail && (
                      <span className="ml-2 text-muted-foreground">{e.detail}</span>
                    )}
                  </div>
                  <time
                    dateTime={e.created_at}
                    className="shrink-0 text-sm text-muted-foreground tabular-nums"
                  >
                    {e.at.time}
                  </time>
                </div>
              </li>
            );
          })}
        </ol>
      )}
      {events.last_page > 1 && (
        <SettingsPager>
          <Pagination links={events.links} />
        </SettingsPager>
      )}
    </>
  );
}
