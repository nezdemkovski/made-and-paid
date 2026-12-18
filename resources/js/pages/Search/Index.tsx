import { Link, router } from "@inertiajs/react";
import { SearchIcon } from "@/components/icons";
import { useTranslation } from "react-i18next";

import { EmptyNotice } from "@/components/common/empty-notice";
import { Cat } from "@/components/layout/cats";
import { inner, PageHeader, Panel } from "@/components/layout/page";
import { InputGroup, InputGroupAddon, InputGroupInput } from "@/components/ui/input-group";
import { EstimateRow } from "@/features/estimates/components/estimate-row";
import { ExpenseRow } from "@/features/expenses/components/expense-row";
import { InvoiceRow } from "@/features/invoices/components/invoice-row";
import { hasQuickResults } from "@/features/search/lib/use-quick-search";
import { useDebouncedInput } from "@/lib/use-debounced";
import { cn } from "cn";
import type { QuickResults } from "@/types/search";

interface Props {
  q: string;
  results: QuickResults;
}

function Section({ title, children }: { title: string; children: React.ReactNode }) {
  return (
    <section aria-label={title}>
      <h2 className={cn(inner, "border-t bg-surface py-3 text-lg")}>{title}</h2>
      {children}
    </section>
  );
}

export default function Index({ q, results }: Props) {
  const { t } = useTranslation("search");
  const [value, setValue] = useDebouncedInput(q, (next) =>
    router.get("/search", next.trim() ? { q: next.trim() } : {}, {
      preserveState: true,
      replace: true,
    }),
  );

  return (
    <>
      <PageHeader title={t("quick.title")} />
      <Panel>
        <div className={cn(inner, "py-6")}>
          <InputGroup className="mx-auto max-w-xl">
            <InputGroupAddon>
              <SearchIcon />
            </InputGroupAddon>
            <InputGroupInput
              autoFocus
              type="search"
              aria-label={t("query")}
              placeholder={t("quick.placeholder")}
              value={value}
              onChange={(e) => setValue(e.target.value)}
            />
          </InputGroup>
        </div>
        {q.trim().length >= 2 && !hasQuickResults(results) && (
          <div className="border-t">
            <EmptyNotice cat={Cat.Searching} title={t("noResults")} />
          </div>
        )}
        {results.invoices.length > 0 && (
          <Section title={t("tabs.invoices")}>
            <div className="border-y">
              {results.invoices.map((i) => (
                <InvoiceRow key={i.id} i={i} />
              ))}
            </div>
          </Section>
        )}
        {results.estimates.length > 0 && (
          <Section title={t("tabs.estimates")}>
            <div className="border-y">
              {results.estimates.map((e) => (
                <EstimateRow key={e.id} e={e} />
              ))}
            </div>
          </Section>
        )}
        {results.expenses.length > 0 && (
          <Section title={t("tabs.expenses")}>
            <ul className="border-y">
              {results.expenses.map((e) => (
                <ExpenseRow key={e.id} expense={e} />
              ))}
            </ul>
          </Section>
        )}
        {results.contacts.length > 0 && (
          <Section title={t("quick.contacts")}>
            <ul className="border-y">
              {results.contacts.map((c) => (
                <li key={c.id} className={cn(inner, "border-b py-3 last:border-b-0")}>
                  <Link href={`/contacts/${c.id}`}>{c.name}</Link>
                  {c.city && <span className="ml-2 text-muted-foreground">{c.city}</span>}
                </li>
              ))}
            </ul>
          </Section>
        )}
      </Panel>
    </>
  );
}
