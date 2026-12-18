import { useMemo } from "react";
import { useTranslation } from "react-i18next";

import { ButtonLink } from "@/components/common/button-link";
import { Pagination } from "@/components/common/pagination";
import { CatSpot } from "@/components/common/cat-spot";
import { Cat } from "@/components/layout/cats";
import { inner, Panel } from "@/components/layout/page";
import {
  Empty,
  EmptyContent,
  EmptyDescription,
  EmptyHeader,
  EmptyTitle,
} from "@/components/ui/empty";
import { ListSearch } from "@/features/lists/components/list-search";
import { SubjectRow } from "@/features/subjects/components/subject-row";
import { intlLocale } from "@/i18n";
import { useListFilters } from "@/lib/list-filters";
import { cn } from "cn";
import type { Contact, ContactType } from "@/types/contacts";
import type { Paginator } from "@/types/shared";

interface Props {
  contacts: Paginator<Contact>;
  filters: { q?: string; type?: ContactType; archived?: boolean };
  types: ContactType[];
}

const letter = (name: string) => {
  const c = name.trim().charAt(0).toLocaleUpperCase(intlLocale());
  return /\p{L}/u.test(c) ? c : "#";
};

export default function Index({ contacts, filters }: Props) {
  const { t } = useTranslation("subjects");
  const { visit } = useListFilters("/contacts", filters);
  const groups = useMemo(() => {
    const map = new Map<string, Contact[]>();
    for (const s of contacts.data) {
      const k = letter(s.name);
      const group = map.get(k);
      if (group) group.push(s);
      else map.set(k, [s]);
    }
    return [...map.entries()];
  }, [contacts.data]);
  const searching = !!filters.q;

  return (
    <Panel>
      <div className="border-b bg-surface p-2 md:p-3">
        <ListSearch
          className="h-12"
          query={filters.q}
          visit={visit}
          label={t("overview.search")}
          placeholder={t("list.searchPlaceholder")}
          autoFocus
        />
      </div>
      {contacts.total === 0 &&
        (searching ? (
          <Empty role="alert">
            <EmptyHeader>
              <CatSpot src={Cat.Searching} />
              <EmptyTitle>{t("list.noResults")}</EmptyTitle>
            </EmptyHeader>
          </Empty>
        ) : (
          <Empty>
            <EmptyHeader>
              <CatSpot src={Cat.Contacts} />
              <EmptyTitle>{t("list.emptyTitle")}</EmptyTitle>
              <EmptyDescription>{t("list.emptyDescription")}</EmptyDescription>
            </EmptyHeader>
            <EmptyContent>
              <ButtonLink variant="secondary" href="/contacts/create">
                {t("new")}
              </ButtonLink>
            </EmptyContent>
          </Empty>
        ))}
      {groups.map(([k, items]) => (
        <section key={k}>
          <h2 className={cn(inner, "border-b bg-surface pt-6 pb-2 text-sm uppercase")}>{k}</h2>
          <ul>
            {items.map((s) => (
              <SubjectRow key={s.id} s={s} />
            ))}
          </ul>
        </section>
      ))}
      <Pagination links={contacts.links} neutral />
    </Panel>
  );
}
