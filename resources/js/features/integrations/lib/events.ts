import type { WebhookEvent, WebhookEventsOfGroup } from "@/types/webhooks";

export const groupOf = (groups: WebhookEventsOfGroup[], event: WebhookEvent) =>
  groups.find((g) => g.events.includes(event))?.group;

export const defaultEvents = (groups: WebhookEventsOfGroup[]) => groups[0]?.events ?? [];
