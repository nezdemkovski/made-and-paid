import {
  WebhookWorkspace,
  type WebhookDirectory,
} from "@/features/integrations/components/webhook-workspace";
import { WebhookForm } from "@/features/integrations/components/webhook-form";
import { WebhookDeliveries } from "@/features/integrations/components/webhook-deliveries";
import type { Webhook, WebhookDelivery } from "@/types/webhooks";

interface Props extends WebhookDirectory {
  webhook: Webhook;
  secret: string;
  deliveries: WebhookDelivery[];
}

export default function Show({ webhooks, webhook, secret, deliveries, eventGroups }: Props) {
  return (
    <WebhookWorkspace webhooks={webhooks} eventGroups={eventGroups} selected={webhook.id}>
      <WebhookForm
        key={`${webhook.id}-${webhook.updated_at}`}
        hook={webhook}
        groups={eventGroups}
        secret={secret}
      >
        <WebhookDeliveries webhookId={webhook.id} deliveries={deliveries} groups={eventGroups} />
      </WebhookForm>
    </WebhookWorkspace>
  );
}
