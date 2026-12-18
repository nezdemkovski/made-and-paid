import { ContactDetailBasis } from "@/types/contact-details";
import { useState } from "react";
import { Link } from "@inertiajs/react";
import { SearchIcon } from "@/components/icons";
import { useTranslation } from "react-i18next";

import { ButtonLink } from "@/components/common/button-link";
import { CatSpot } from "@/components/common/cat-spot";
import { Cat } from "@/components/layout/cats";
import { inner, Panel, SectionTitle } from "@/components/layout/page";
import {
  Empty,
  EmptyContent,
  EmptyDescription,
  EmptyHeader,
  EmptyTitle,
} from "@/components/ui/empty";
import { InputGroup, InputGroupAddon, InputGroupInput } from "@/components/ui/input-group";
import { Skeleton } from "@/components/ui/skeleton";
import { useAccess, useLocalCurrency } from "@/features/navigation/lib/shell-props";
import { SubjectRow } from "@/features/subjects/components/subject-row";
import { UninvoicedSummary } from "@/features/subjects/components/uninvoiced-table";
import { money } from "@/lib/format";
import { useLookup } from "@/lib/lookups";
import { cn } from "cn";
import type { Contact, ContactRankings, UninvoicedContact } from "@/types/contacts";
import { Section } from "@/types/shared";
import type { RankingRow } from "@/types/reports";

interface Props {
  total: number;
  recent: Contact[];
  found?: Contact[];
  uninvoiced?: UninvoicedContact[];
  rankings?: ContactRankings;
}

function Ranking({
  title,
  rows,
  unit,
}: {
  title: string;
  rows: RankingRow[];
  unit: ContactDetailBasis;
}) {
  const { t } = useTranslation("subjects");
  const currency = useLocalCurrency();
  return (
    <section aria-label={title}>
      <h3 className="mb-1 text-sm font-medium text-muted-foreground">{title}</h3>
      <ol className="flex flex-col">
        {rows.map((r, index) => (
          <li
            key={`${r.contact_id}-${r.name}`}
            className="flex items-center justify-end gap-3 border-b py-3 last:border-b-0"
          >
            <span
              aria-hidden
              className={cn(
                "grid size-7 shrink-0 place-items-center rounded-full font-heading text-sm font-bold tabular-nums",
                index === 0 ? "bg-secondary text-ink" : "bg-muted text-muted-foreground",
              )}
            >
              {index + 1}
            </span>
            {r.contact_id ? (
              <Link
                href={`/contacts/${r.contact_id}`}
                className="min-w-0 flex-1 truncate text-sm font-semibold text-foreground"
              >
                {r.name}
              </Link>
            ) : (
              <span className="min-w-0 flex-1 truncate text-sm font-semibold text-foreground">
                {r.name}
              </span>
            )}
            <span className="text-right text-sm whitespace-nowrap">
              <span className="font-semibold tabular-nums">{money(r.amount, currency)}</span>
              <span className="block text-xs whitespace-nowrap text-muted-foreground">
                {t(`overview.${unit}`, { count: r.count })}
              </span>
            </span>
          </li>
        ))}
      </ol>
    </section>
  );
}

function Rankings({ rankings }: { rankings: ContactRankings }) {
  const { t } = useTranslation("subjects");
  if (rankings.customers.length === 0 && rankings.suppliers.length === 0) {
    return (
      <div className={cn(inner, "py-8 text-center")}>
        <h2 className="text-lg">{t("overview.noRankingsTitle")}</h2>
        <p className="mx-auto mt-1 max-w-xl text-muted-foreground">
          {t("overview.noRankingsText")}
        </p>
      </div>
    );
  }
  return (
    <section aria-label={t("overview.rankings", { year: rankings.year })}>
      <SectionTitle>{t("overview.rankings", { year: rankings.year })}</SectionTitle>
      <div className={cn(inner, "grid gap-5 pb-4")}>
        {rankings.customers.length > 0 && (
          <Ranking
            title={t("overview.topCustomers")}
            rows={rankings.customers}
            unit={ContactDetailBasis.Invoices}
          />
        )}
        {rankings.suppliers.length > 0 && (
          <Ranking
            title={t("overview.topSuppliers")}
            rows={rankings.suppliers}
            unit={ContactDetailBasis.Expenses}
          />
        )}
      </div>
    </section>
  );
}

function Overview({ recent, uninvoiced, rankings }: Omit<Props, "total" | "found">) {
  const { t } = useTranslation("subjects");
  const reports = useAccess().sees(Section.Reports);
  return (
    <>
      <div className={cn("grid items-start gap-5", reports && "lg:grid-cols-2")}>
        <Panel>
          <section aria-label={t("overview.recent")}>
            <SectionTitle>{t("overview.recent")}</SectionTitle>
            <ul className="border-t">
              {recent.map((s) => (
                <SubjectRow key={s.id} s={s} compact />
              ))}
            </ul>
          </section>
        </Panel>
        {reports && (
          <Panel>
            {rankings ? (
              <Rankings rankings={rankings} />
            ) : (
              <Skeleton className="mx-auto my-6 h-24 max-w-3xl" />
            )}
          </Panel>
        )}
      </div>
      {uninvoiced && (
        <Panel>
          <section aria-label={t("uninvoiced.title")} className="pb-4">
            <SectionTitle>{t("uninvoiced.title")}</SectionTitle>
            {uninvoiced.length > 0 ? (
              <div className={inner}>
                <UninvoicedSummary rows={uninvoiced} />
                <div className="py-3 text-right">
                  <Link href="/contacts/lately-uninvoiced">{t("uninvoiced.all")}</Link>
                </div>
              </div>
            ) : (
              <p className={cn(inner, "text-muted-foreground")}>{t("uninvoiced.teaser")}</p>
            )}
          </section>
        </Panel>
      )}
    </>
  );
}

export default function Index({ total, found, ...overview }: Props) {
  const { t } = useTranslation("subjects");
  const [q, setQ] = useState("");
  const searching = q.trim() !== "";
  useLookup("found", searching ? { q: q.trim() } : null, 300);

  if (total === 0) {
    return (
      <Panel>
        <Empty>
          <EmptyHeader>
            <CatSpot src={Cat.Contacts} />
            <EmptyTitle>{t("overview.emptyTitle")}</EmptyTitle>
            <EmptyDescription>{t("overview.emptyDescription")}</EmptyDescription>
          </EmptyHeader>
          <EmptyContent className="flex-row justify-center">
            <ButtonLink variant="secondary" href="/contacts/create">
              {t("new")}
            </ButtonLink>
            <ButtonLink variant="outline" href="/contact-imports/create">
              {t("nav.import")}
            </ButtonLink>
          </EmptyContent>
        </Empty>
      </Panel>
    );
  }

  return (
    <>
      <div className="flex flex-col gap-5">
        <div className="mx-3 md:mx-0 md:max-w-md">
          <InputGroup>
            <InputGroupAddon>
              <SearchIcon />
            </InputGroupAddon>
            <InputGroupInput
              type="search"
              aria-label={t("overview.search")}
              placeholder={t("list.searchPlaceholder")}
              value={q}
              onChange={(e) => setQ(e.target.value)}
            />
          </InputGroup>
        </div>
        {!searching ? (
          <Overview {...overview} />
        ) : found && found.length === 0 ? (
          <Empty role="alert">
            <EmptyHeader>
              <CatSpot src={Cat.Searching} />
              <EmptyTitle>{t("list.noResults")}</EmptyTitle>
            </EmptyHeader>
          </Empty>
        ) : (
          <Panel>
            <ul>
              {(found ?? []).map((s) => (
                <SubjectRow key={s.id} s={s} />
              ))}
            </ul>
          </Panel>
        )}
      </div>
    </>
  );
}
