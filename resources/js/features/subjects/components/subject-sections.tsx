import { ListKind } from "@/types/lists";
import { Link } from "@inertiajs/react";
import { useWorkspacePage } from "@/lib/workspace";
import { useTranslation } from "react-i18next";

import { inner, SectionTitle } from "@/components/layout/page";
import { ExpenseRow } from "@/features/expenses/components/expense-row";
import { InvoiceRow } from "@/features/invoices/components/invoice-row";
import { useLocalCurrency } from "@/features/navigation/lib/shell-props";
import { money } from "@/lib/format";
import { cn } from "cn";
import type { ContactExpenseSection, ContactInvoiceSection } from "@/types/contact-details";

function Section({
  id,
  title,
  total,
  more,
  children,
}: {
  id: string;
  title: string;
  total: string | null;
  more?: React.ReactNode;
  children: React.ReactNode;
}) {
  const localCurrency = useLocalCurrency();
  return (
    <section aria-labelledby={id}>
      <SectionTitle className="flex items-baseline justify-between gap-4 border-b bg-surface">
        <span id={id}>{title}</span>
        {total !== null && (
          <span className="tabular-nums normal-case">{money(total, localCurrency)}</span>
        )}
      </SectionTitle>
      {children}
      {more && <div className={cn(inner, "py-3 text-center")}>{more}</div>}
    </section>
  );
}

export function SubjectMoreLink({
  prop,
  data,
  children,
}: {
  prop: ListKind | "eventPage";
  data: Record<string, string>;
  children: React.ReactNode;
}) {
  const { url } = useWorkspacePage();
  return (
    <Link href={url} data={data} only={[prop]} preserveState preserveScroll replace>
      {children}
    </Link>
  );
}

export function SubjectInvoiceSectionList({
  section,
  full = false,
}: {
  section: ContactInvoiceSection;
  full?: boolean;
}) {
  const { t } = useTranslation("subjects");
  return (
    <Section
      id={`section-invoices-${section.scope}`}
      title={t(`sections.invoices.${section.scope}`)}
      total={section.total}
      more={
        !full &&
        section.count > section.items.length && (
          <SubjectMoreLink prop={ListKind.Invoices} data={{ invoice_scope: section.scope }}>
            {t(`sections.moreInvoices.${section.scope}`)}
          </SubjectMoreLink>
        )
      }
    >
      {section.items.map((i) => (
        <InvoiceRow key={i.id} i={i} />
      ))}
    </Section>
  );
}

export function SubjectExpenseSectionList({
  section,
  full = false,
}: {
  section: ContactExpenseSection;
  full?: boolean;
}) {
  const { t } = useTranslation("subjects");
  return (
    <Section
      id={`section-expenses-${section.scope}`}
      title={t(`sections.expenses.${section.scope}`)}
      total={section.total}
      more={
        !full &&
        section.count > section.items.length && (
          <SubjectMoreLink prop={ListKind.Expenses} data={{ expense_scope: section.scope }}>
            {t(`sections.moreExpenses.${section.scope}`)}
          </SubjectMoreLink>
        )
      }
    >
      {section.items.map((e) => (
        <ExpenseRow key={e.id} expense={e} />
      ))}
    </Section>
  );
}
