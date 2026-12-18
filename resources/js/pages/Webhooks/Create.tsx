import {
  WebhookWorkspace,
  type WebhookDirectory,
} from "@/features/integrations/components/webhook-workspace";

export default function Create(props: WebhookDirectory) {
  return <WebhookWorkspace {...props} create />;
}
