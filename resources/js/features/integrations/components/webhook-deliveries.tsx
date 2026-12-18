import { useState } from "react";
import { router } from "@inertiajs/react";
import { ChevronRightIcon, RefreshCwIcon } from "@/components/icons";
import { useTranslation } from "react-i18next";

import { Button } from "@/components/ui/button";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { DeliveryStatus } from "@/features/integrations/components/delivery-status";
import { groupOf } from "@/features/integrations/lib/events";
import { SettingsList } from "@/features/settings/components/settings-list";
import { useCompanyClock } from "@/features/navigation/lib/use-company-clock";
import { useCatchUp } from "@/lib/live";
import { useReload } from "@/lib/lookups";
import {
  WebhookDeliveryStatus,
  type WebhookDelivery,
  type WebhookEventsOfGroup,
} from "@/types/webhooks";

interface Props {
  webhookId: number;
  deliveries: WebhookDelivery[];
  groups: WebhookEventsOfGroup[];
}

function useDeliveryTime() {
  const { dateTime } = useCompanyClock();
  return (iso: string) => {
    const { date, time } = dateTime(iso);
    return `${date} ${time}`;
  };
}

const refreshProps = ["deliveries", "webhooks"];

export function WebhookDeliveries({ webhookId, deliveries, groups }: Props) {
  const { t } = useTranslation("integrations");
  const when = useDeliveryTime();
  const { reloading: refreshing, reload } = useReload();
  const [open, setOpen] = useState(true);
  useCatchUp(
    deliveries.some((d) => d.status === WebhookDeliveryStatus.Pending),
    refreshProps,
  );
  const title = (item: WebhookDelivery) => {
    const group = groupOf(groups, item.event);
    return [group && t(`groups.${group}`), t(`events.${item.event}`)].filter(Boolean).join(": ");
  };
  return (
    <section aria-labelledby="webhook-deliveries" className="min-w-0 pt-4">
      <div className="flex items-center justify-between gap-2">
        <h3 id="webhook-deliveries" className="text-xl font-bold">
          {deliveries.length ? (
            <button
              type="button"
              className="flex items-center gap-2 text-left cursor-pointer aria-expanded:[&_svg]:rotate-90"
              aria-expanded={open}
              onClick={() => setOpen(!open)}
            >
              <ChevronRightIcon className="size-4 shrink-0 transition-transform" />
              {t("webhooks.deliveries")}
            </button>
          ) : (
            t("webhooks.deliveries")
          )}
        </h3>
        <Button
          type="button"
          variant="ghost"
          size="icon-sm"
          aria-label={t("webhooks.refresh")}
          title={t("webhooks.refresh")}
          disabled={refreshing}
          onClick={() => reload(refreshProps)}
        >
          <RefreshCwIcon className={refreshing ? "animate-spin" : undefined} />
        </Button>
      </div>
      {!deliveries.length ? (
        <p className="mt-1 text-sm text-muted-foreground">{t("webhooks.deliveriesEmpty")}</p>
      ) : (
        <div hidden={!open}>
          <SettingsList
            items={deliveries}
            pageSize={3}
            text={(item) =>
              [
                title(item),
                item.event,
                t(`webhooks.status.${item.status}`),
                item.response_status,
                item.error,
                when(item.created_at),
              ].join(" ")
            }
          >
            {(rows) => (
              <div className="mt-2">
                <Table variant="receipt">
                  <TableHeader>
                    <TableRow>
                      <TableHead>{t("webhooks.colEvent")}</TableHead>
                      <TableHead>{t("webhooks.colStatus")}</TableHead>
                      <TableHead>{t("webhooks.colResponse")}</TableHead>
                      <TableHead>{t("webhooks.colAttempts")}</TableHead>
                      <TableHead />
                    </TableRow>
                  </TableHeader>
                  <TableBody>
                    {rows.map((d) => (
                      <Delivery key={d.id} item={d} title={title(d)} webhookId={webhookId} />
                    ))}
                  </TableBody>
                </Table>
              </div>
            )}
          </SettingsList>
        </div>
      )}
    </section>
  );
}

function Delivery({
  item,
  title,
  webhookId,
}: {
  item: WebhookDelivery;
  title: string;
  webhookId: number;
}) {
  const { t } = useTranslation("integrations");
  const when = useDeliveryTime();
  const [expanded, setExpanded] = useState(false);
  const [sending, setSending] = useState(false);
  const retry = () => {
    setSending(true);
    router.post(
      `/settings/webhooks/${webhookId}/deliveries/${item.id}/retry`,
      {},
      {
        preserveScroll: true,
        onFinish: () => setSending(false),
      },
    );
  };
  const error = item.error && item.error !== `HTTP ${item.response_status}` ? item.error : null;
  return (
    <>
      <TableRow>
        <TableCell entry="title">
          <button
            type="button"
            className="flex cursor-pointer items-start gap-1.5 text-left hover:link-mark aria-expanded:[&_svg]:rotate-90"
            aria-expanded={expanded}
            onClick={() => setExpanded(!expanded)}
          >
            <ChevronRightIcon className="mt-0.5 size-4 shrink-0 transition-transform" />
            <span>
              <span className="block max-w-56 font-semibold whitespace-normal">{title}</span>
              <time
                className="text-xs font-normal text-muted-foreground"
                dateTime={item.created_at}
              >
                {when(item.created_at)}
              </time>
            </span>
          </button>
        </TableCell>
        <TableCell>
          <DeliveryStatus status={item.status} />
          {item.next_attempt_at && item.attempts > 0 && (
            <div className="mt-1 max-w-40 text-xs whitespace-normal text-muted-foreground">
              {t("webhooks.nextAttempt", { time: when(item.next_attempt_at) })}
            </div>
          )}
          {error && (
            <div title={error} className="mt-1 max-w-40 truncate text-xs text-muted-foreground">
              {error}
            </div>
          )}
        </TableCell>
        <TableCell caption={t("webhooks.colResponse")}>{item.response_status ?? "—"}</TableCell>
        <TableCell caption={t("webhooks.colAttempts")}>{item.attempts}</TableCell>
        <TableCell entry="action">
          {item.status !== WebhookDeliveryStatus.Pending && (
            <Button type="button" size="sm" variant="outline" disabled={sending} onClick={retry}>
              {t("webhooks.retry")}
            </Button>
          )}
        </TableCell>
      </TableRow>
      {expanded && (
        <TableRow>
          <TableCell colSpan={5} entry="title">
            <div className="grid min-w-0 grid-cols-1 gap-2">
              {error && <p className="text-sm wrap-anywhere whitespace-normal">{error}</p>}
              <pre className="max-h-64 max-w-full overflow-auto rounded-xl bg-wash p-3 font-mono text-xs font-medium break-all whitespace-pre-wrap select-text">
                {JSON.stringify(item.payload, null, 2)}
              </pre>
            </div>
          </TableCell>
        </TableRow>
      )}
    </>
  );
}
