import { SettingsGroup } from "@/types/settings";
import { ArrowUpRightIcon } from "@/components/icons";
import { useTranslation } from "react-i18next";

import { ButtonLink } from "@/components/common/button-link";
import { number } from "@/lib/format";
import { Badge } from "@/components/ui/badge";
import { SettingsArt } from "@/features/settings/components/settings-art";
import {
  WebhookWorkspace,
  type WebhookDirectory,
} from "@/features/integrations/components/webhook-workspace";

interface Props extends WebhookDirectory {
  apiRequests: { this_month: number; last_month: number };
}

export default function Index({ webhooks, eventGroups, apiRequests }: Props) {
  const { t } = useTranslation("integrations");
  const active = webhooks.filter((hook) => hook.active).length;
  return (
    <WebhookWorkspace
      webhooks={webhooks}
      eventGroups={eventGroups}
      usage={
        <section className="flex flex-col gap-5" aria-labelledby="api-usage">
          <div className="flex flex-wrap items-center justify-between gap-3">
            <h2 id="api-usage" className="text-xl font-bold">
              {t("api.title")}
            </h2>
            <ButtonLink variant="outline" size="sm" href="/settings/user/api-credentials">
              {t("api.credentialsLink")}
              <ArrowUpRightIcon />
            </ButtonLink>
          </div>
          <dl className="grid grid-cols-2 gap-6">
            {(
              [
                ["thisMonth", apiRequests.this_month],
                ["lastMonth", apiRequests.last_month],
              ] as const
            ).map(([period, count]) => (
              <div key={period} className="min-w-0">
                <dt className="text-sm font-medium text-muted-foreground">
                  {t(`api.${period}Label`)}
                </dt>
                <dd className="mt-1 text-2xl font-bold tabular-nums wrap-anywhere">
                  {number(count, 0)}
                </dd>
              </div>
            ))}
          </dl>
        </section>
      }
    >
      <section
        aria-labelledby="webhooks-intro"
        className="mb-10 flex flex-col-reverse items-center gap-5 @lg/detail:flex-row"
      >
        <div className="min-w-0 flex-1">
          <h2
            id="webhooks-intro"
            className="text-2xl leading-tight font-extrabold tracking-tight text-balance @lg/detail:text-3xl"
          >
            {t("webhooks.connected")}
          </h2>
          <p className="mt-3 text-sm leading-relaxed @lg/detail:text-base">{t("webhooks.text")}</p>
          <div className="mt-4 flex flex-wrap gap-2">
            <Badge variant="default" size="status">
              {t("webhooks.active")} · {active}
            </Badge>
            <Badge variant="default" size="status">
              {t("webhooks.inactive")} · {webhooks.length - active}
            </Badge>
          </div>
        </div>
        <SettingsArt group={SettingsGroup.Integrations} large />
      </section>
    </WebhookWorkspace>
  );
}
