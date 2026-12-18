import { useTranslation } from "react-i18next";

import { Badge } from "@/components/ui/badge";
import type { WebhookDeliveryStatus } from "@/types/webhooks";

const VARIANT: Record<WebhookDeliveryStatus, "pending" | "success" | "destructive"> = {
  pending: "pending",
  delivered: "success",
  failed: "destructive",
};

export function DeliveryStatus({ status }: { status: WebhookDeliveryStatus }) {
  const { t } = useTranslation("integrations");
  return <Badge variant={VARIANT[status]}>{t(`webhooks.status.${status}`)}</Badge>;
}
