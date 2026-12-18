import { SettingsGroup } from "@/types/settings";
import type { ReactNode } from "react";
import { useState } from "react";
import { router } from "@inertiajs/react";
import {
  CircleCheckIcon,
  CircleXIcon,
  Clock3Icon,
  LayoutGridIcon,
  PauseIcon,
  WebhookIcon,
} from "@/components/icons";
import { useTranslation } from "react-i18next";

import { PageHeader } from "@/components/layout/page";
import { SettingsArt } from "@/features/settings/components/settings-art";
import { SettingsSplit } from "@/features/settings/components/settings-split";
import { WebhookForm } from "@/features/integrations/components/webhook-form";
import {
  WebhookDeliveryStatus,
  type WebhookEventsOfGroup,
  type WebhookListItem,
} from "@/types/webhooks";

export interface WebhookDirectory {
  webhooks: WebhookListItem[];
  eventGroups: WebhookEventsOfGroup[];
}

function statusIcon(hook: WebhookListItem) {
  if (!hook.active) return <PauseIcon className="size-4.5 shrink-0 text-muted-foreground" />;
  switch (hook.last_delivery_status) {
    case WebhookDeliveryStatus.Delivered:
      return <CircleCheckIcon className="size-5 shrink-0 fill-mint text-ink" />;
    case WebhookDeliveryStatus.Failed:
      return <CircleXIcon className="size-5 shrink-0 fill-peach text-ink" />;
    case WebhookDeliveryStatus.Pending:
      return <Clock3Icon className="size-5 shrink-0 fill-gold text-ink" />;
    default:
      return <WebhookIcon className="size-5 shrink-0" />;
  }
}

function endpoint(url: string) {
  const parsed = URL.parse(url);
  if (!parsed) return url;
  return parsed.host + (parsed.pathname === "/" ? "" : parsed.pathname);
}

export function WebhookWorkspace({
  webhooks,
  eventGroups,
  selected,
  create = false,
  children,
  usage,
}: WebhookDirectory & {
  selected?: number;
  create?: boolean;
  children?: ReactNode;
  usage?: ReactNode;
}) {
  const { t } = useTranslation("integrations");
  const [adding, setAdding] = useState(create);
  const add = () => setAdding(true);
  const addresses = webhooks.map((hook) => endpoint(hook.url));
  const occurrences = new Map<string, number>();
  for (const address of addresses) occurrences.set(address, (occurrences.get(address) ?? 0) + 1);
  const items = webhooks.map((hook, index) => {
    const address = addresses[index]!;
    const duplicate = (occurrences.get(address) ?? 0) > 1;
    const status = hook.last_delivery_status && t(`webhooks.status.${hook.last_delivery_status}`);
    const state = t(hook.active ? "webhooks.active" : "webhooks.inactive");
    return {
      id: String(hook.id),
      title: duplicate ? `#${hook.id} · ${address}` : address,
      clampTitle: true,
      detail: [state, t("webhooks.eventsCount", { count: hook.events.length }), status]
        .filter(Boolean)
        .join(" · "),
      href: `/settings/webhooks/${hook.id}`,
      icon: statusIcon(hook),
      keywords: [hook.url, ...hook.events.map((event) => t(`events.${event}`))].join(" "),
    };
  });

  return (
    <>
      <PageHeader title={t("webhooks.title")} />
      <SettingsSplit
        label={t("webhooks.title")}
        selected={adding ? undefined : String(selected ?? "overview")}
        empty={{
          art: <SettingsArt group={SettingsGroup.Integrations} large />,
          title: t("webhooks.empty"),
          description: t("webhooks.text"),
          extra: usage,
        }}
        items={
          items.length
            ? [
                {
                  id: "overview",
                  title: t("webhooks.overview"),
                  href: "/settings/webhooks",
                  icon: <LayoutGridIcon className="size-4.5 shrink-0" />,
                },
                ...items,
              ]
            : []
        }
        add={{
          label: t(items.length ? "webhooks.new" : "webhooks.first"),
          active: adding,
          onClick: add,
        }}
      >
        {adding ? (
          <WebhookForm
            key="new"
            groups={eventGroups}
            onDismiss={() => (create ? router.visit("/settings/webhooks") : setAdding(false))}
            onCreated={() => setAdding(false)}
          />
        ) : (
          <>
            {children}
            {usage}
          </>
        )}
      </SettingsSplit>
    </>
  );
}
