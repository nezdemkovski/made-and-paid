import { ChevronDownIcon } from "@/components/icons";
import { useTranslation } from "react-i18next";

import { EmptyNotice } from "@/components/common/empty-notice";
import { Cat } from "@/components/layout/cats";
import { inner, PageHeader, Panel } from "@/components/layout/page";
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from "@/components/ui/collapsible";
import { UninvoicedTable } from "@/features/subjects/components/uninvoiced-table";
import { cn } from "cn";
import type { UninvoicedContact } from "@/types/contacts";

interface Props {
  contacts: UninvoicedContact[];
}

export default function Index({ contacts }: Props) {
  const { t } = useTranslation("subjects");
  return (
    <Panel>
      <PageHeader title={t("uninvoiced.heading")} />
      <div className={cn(inner, "border-b py-3 text-sm")}>
        <Collapsible>
          <CollapsibleTrigger className="group inline-flex cursor-pointer items-center">
            <span className="text-primary group-hover:link-mark group-hover:text-foreground">
              {t("uninvoiced.how")}
            </span>
            <ChevronDownIcon className="ml-1 size-4 text-primary transition-transform group-data-[panel-open]:rotate-180" />
          </CollapsibleTrigger>
          <CollapsibleContent className="mt-2 max-w-2xl">
            <p className="text-muted-foreground">{t("uninvoiced.rule")}</p>
          </CollapsibleContent>
        </Collapsible>
      </div>
      {contacts.length === 0 ? (
        <EmptyNotice cat={Cat.Contacts} title={t("uninvoiced.empty")}>
          {t("uninvoiced.teaser")}
        </EmptyNotice>
      ) : (
        <div className={inner}>
          <UninvoicedTable rows={contacts} />
        </div>
      )}
    </Panel>
  );
}
