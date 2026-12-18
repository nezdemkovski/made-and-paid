import { ChevronDownIcon } from "@/components/icons";
import { useTranslation } from "react-i18next";

import { Checkbox } from "@/components/ui/checkbox";
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from "@/components/ui/collapsible";
import { Field, FieldLabel } from "@/components/ui/field";
import type { WebhookEvent, WebhookEventsOfGroup } from "@/types/webhooks";

export function EventMatrix({
  groups,
  value,
  onChange,
}: {
  groups: WebhookEventsOfGroup[];
  value: WebhookEvent[];
  onChange: (events: WebhookEvent[]) => void;
}) {
  const { t } = useTranslation("integrations");
  const set = (events: WebhookEvent[], on: boolean) => {
    const next = new Set(value);
    for (const event of events) {
      if (on) next.add(event);
      else next.delete(event);
    }
    onChange(groups.flatMap((group) => group.events).filter((event) => next.has(event)));
  };
  return (
    <div className="grid gap-1">
      {groups.map(({ group, events }) => {
        const count = events.filter((event) => value.includes(event)).length;
        const all = count === events.length;
        const label = t(`groups.${group}`);
        return (
          <Collapsible key={group}>
            <div className="flex items-center gap-3">
              <Checkbox
                checked={all}
                indeterminate={count > 0 && !all}
                aria-label={t(all ? "webhooks.clearGroup" : "webhooks.toggleGroup", {
                  group: label,
                })}
                onCheckedChange={() => set(events, !all)}
              />
              <CollapsibleTrigger type="button" aria-label={label} variant="row">
                <span className="min-w-0 flex-1 wrap-anywhere">{label}</span>
                <span className="text-xs font-medium text-muted-foreground tabular-nums">
                  {count} / {events.length}
                </span>
                <ChevronDownIcon className="size-4 shrink-0 transition-transform" />
              </CollapsibleTrigger>
            </div>
            <CollapsibleContent>
              <div className="grid gap-x-4 gap-y-3 pb-4 pl-8 @lg/detail:grid-cols-2">
                {events.map((event) => (
                  <Field key={event} orientation="horizontal">
                    <Checkbox
                      id={`event-${event}`}
                      checked={value.includes(event)}
                      onCheckedChange={(on) => set([event], on)}
                    />
                    <FieldLabel htmlFor={`event-${event}`}>{t(`events.${event}`)}</FieldLabel>
                  </Field>
                ))}
              </div>
            </CollapsibleContent>
          </Collapsible>
        );
      })}
    </div>
  );
}
