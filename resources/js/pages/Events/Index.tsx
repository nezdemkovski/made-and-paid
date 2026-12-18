import { useTranslation } from "react-i18next";

import { EmptyNotice } from "@/components/common/empty-notice";
import { EventList } from "@/components/common/event-list";
import { Pagination } from "@/components/common/pagination";
import { Cat } from "@/components/layout/cats";
import { ActivityDays } from "@/features/activity/components/activity-days";
import { Activity } from "@/features/activity/lib/activity";
import { ActivityHeader } from "@/features/activity/components/activity-header";
import { withQuery } from "@/features/activity/lib/query";
import { EventCategory } from "@/types/events";
import type { EventView } from "@/types/events";
import type { FeedLinks } from "@/types/feeds";
import type { Paginator } from "@/types/shared";

const EventTab = { All: "all", ...EventCategory } as const;
type EventTab = (typeof EventTab)[keyof typeof EventTab];

interface Props {
  events: Paginator<EventView>;
  filters: { category?: EventCategory };
  categories: EventCategory[];
  feeds: FeedLinks;
}

export default function Index({ events, filters, categories, feeds }: Props) {
  const { t } = useTranslation("todos");
  const tab: EventTab = filters.category ?? EventTab.All;
  return (
    <>
      <ActivityHeader
        view={Activity.Events}
        title={t(`eventLog.titles.${tab}`)}
        feeds={feeds}
        filters={[
          { label: t("eventLog.tabs.all"), href: "/events", active: tab === EventTab.All },
          ...categories.map((c) => ({
            label: t(`eventLog.tabs.${c}`),
            href: withQuery("/events", { category: c }),
            active: tab === c,
          })),
        ]}
      />
      <div className="activity-feed" scroll-region="">
        {events.data.length === 0 ? (
          <EmptyNotice
            cat={tab === EventTab.All ? Cat.Writing : Cat.Searching}
            title={t("eventLog.empty")}
          />
        ) : (
          <ActivityDays items={events.data}>
            {(rows) => (
              <div className="px-4">
                <EventList events={rows} showTotal timeOnly />
              </div>
            )}
          </ActivityDays>
        )}
      </div>
      <Pagination replace links={events.links} />
    </>
  );
}
