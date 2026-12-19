import { vatIdLabel } from "@/lib/labels";
import { identityLabel } from "@/lib/identities";
import { cn } from "cn";
import { CalendarIcon } from "@/components/icons";

import { EventList } from "@/components/common/event-list";
import { Separator } from "@/components/ui/separator";
import { Tooltip, TooltipContent, TooltipTrigger } from "@/components/ui/tooltip";
import { useLocalCurrency } from "@/features/navigation/lib/shell-props";
import { money, number } from "@/lib/format";
import type { PartySnapshot } from "@/types/documents";
import type { EventView } from "@/types/events";

export function ClientAddress({ client }: { client: PartySnapshot }) {
  return (
    <>
      {client.street && <div className="mb-1">{client.street}</div>}
      {(client.zip || client.city) && (
        <div className="mb-1">{[client.zip, client.city].filter(Boolean).join(" ")}</div>
      )}
      {client.identities?.map((identity, index) => (
        <div
          key={identity.type}
          className={cn(
            "mb-1 flex flex-wrap gap-x-2 wrap-anywhere text-muted-foreground",
            index === 0 && "mt-2",
          )}
        >
          <span className="min-w-10">{identityLabel(identity.type)}</span>
          <span>{identity.code}</span>
        </div>
      ))}
      {client.vat_no && (
        <div
          className={cn(
            "mb-1 flex flex-wrap gap-x-2 wrap-anywhere text-muted-foreground",
            !client.identities?.length && "mt-2",
          )}
        >
          <span className="min-w-10">{vatIdLabel(client.country)}</span>
          <span>{client.vat_no}</span>
        </div>
      )}
    </>
  );
}

export function MetaRow({ label, value, hint }: { label: string; value: string; hint?: string }) {
  return (
    <div className="mb-1.5 flex flex-wrap items-baseline justify-between gap-x-3 gap-y-1">
      <span className="text-muted-foreground">{label}</span>
      <span className="min-w-0 text-right font-medium wrap-anywhere">
        {hint ? (
          <Tooltip>
            <TooltipTrigger render={<span className="underline decoration-dotted" />}>
              {value}
            </TooltipTrigger>
            <TooltipContent className="max-w-xs">{hint}</TooltipContent>
          </Tooltip>
        ) : (
          value
        )}
      </span>
    </div>
  );
}

export function LocalCurrencyTotal({
  document: d,
  text,
}: {
  document: { currency: string; total_local: string; exchange_rate: string };
  text: (values: {
    amount: string;
    rate: string;
    currency: string;
    localCurrency: string;
  }) => string;
}) {
  const localCurrency = useLocalCurrency(d.currency);
  if (d.currency === localCurrency) return null;
  return (
    <div className="text-right text-muted-foreground">
      {text({
        amount: money(d.total_local, localCurrency),
        rate: number(d.exchange_rate, 3),
        currency: d.currency,
        localCurrency,
      })}
    </div>
  );
}

export function DocumentEvents({ title, events }: { title: string; events: EventView[] }) {
  if (events.length === 0) return null;
  return (
    <>
      <Separator />
      <div className="py-4 md:pb-12">
        <section className="mx-auto mt-2 mb-4 md:mt-8 md:w-4/5 lg:w-2/3">
          <h2 className="mb-2 flex items-center gap-2 px-2 text-lg md:px-0">
            <CalendarIcon className="size-6 text-muted-foreground" strokeWidth={1.5} />
            {title}
          </h2>
          <EventList events={events} showInvoice={false} />
        </section>
      </div>
    </>
  );
}
