import { Link } from "@inertiajs/react";
import { useTranslation } from "react-i18next";

import { EmptyNotice } from "@/components/common/empty-notice";
import { Cat } from "@/components/layout/cats";
import { inner, Panel, SectionTitle } from "@/components/layout/page";
import type { DealNextStepItem } from "@/types/deals";
import { date } from "@/lib/format";
import { cn } from "cn";

interface Props {
  steps: DealNextStepItem[];
}

export default function NextSteps({ steps }: Props) {
  const { t } = useTranslation("deals");
  const groups = new Map<string, DealNextStepItem[]>();
  for (const s of steps) groups.set(s.due_on, [...(groups.get(s.due_on) ?? []), s]);

  return (
    <Panel>
      {steps.length === 0 && <EmptyNotice cat={Cat.Schedule} title={t("nextSteps.empty")} />}
      {[...groups.entries()].map(([due, items]) => (
        <section key={due}>
          <SectionTitle
            className={cn("border-b bg-surface", items[0]!.overdue && "text-destructive")}
          >
            {t("nextSteps.dueBy")} {items[0]!.due_today ? t("nextSteps.today") : date(due)}
          </SectionTitle>
          <ul>
            {items.map((s) => (
              <li key={s.id} className={cn(inner, "flex flex-wrap gap-x-1 border-b py-2.5")}>
                <Link href={`/deals/${s.deal_id}`}>
                  <span className="sr-only">{t("nextSteps.deal")}</span>
                  {s.deal_name}
                </Link>
                <span className="text-muted-foreground">:</span>
                <span className="flex-1">{s.name}</span>
              </li>
            ))}
          </ul>
        </section>
      ))}
    </Panel>
  );
}
