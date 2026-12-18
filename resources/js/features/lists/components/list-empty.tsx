import { useListSearch } from "@/lib/list-filters";
import { useTranslation } from "react-i18next";

import { CatSpot } from "@/components/common/cat-spot";
import { Cat } from "@/components/layout/cats";
import { ButtonLink } from "@/components/common/button-link";
import {
  Empty,
  EmptyContent,
  EmptyDescription,
  EmptyHeader,
  EmptyTitle,
} from "@/components/ui/empty";
import { useAccess } from "@/features/navigation/lib/shell-props";
import { ListKind } from "@/types/lists";
import { Section } from "@/types/shared";

const cats = {
  [ListKind.Invoices]: Cat.Running,
  [ListKind.Estimates]: Cat.Writing,
  [ListKind.Expenses]: Cat.Counting,
} satisfies Record<ListKind, string>;

export function ListEmpty({ kind }: { kind: ListKind }) {
  const { t } = useTranslation("lists");
  const { t: ti } = useTranslation("invoices");
  const { t: te } = useTranslation("estimates");
  const { t: tx } = useTranslation("expenses");
  const access = useAccess();
  const canCreate = access.writes(kind === ListKind.Expenses ? Section.Expenses : Section.Invoices);
  const { filtered, hasQuery } = useListSearch();
  const title =
    kind === ListKind.Estimates
      ? te("list.emptyTitle")
      : kind === ListKind.Expenses
        ? tx("list.emptyTitle")
        : t("firstInvoice");
  const message =
    kind === ListKind.Estimates
      ? te("list.emptyText")
      : kind === ListKind.Expenses
        ? tx("list.emptyDescription")
        : t("firstInvoiceText");
  return (
    <div className="border-b py-5">
      <Empty>
        <EmptyHeader>
          <CatSpot src={filtered ? Cat.Searching : cats[kind]} />
          {filtered || !canCreate ? (
            <>
              <EmptyTitle>{ti("list.empty.title")}</EmptyTitle>
              {filtered && (
                <EmptyDescription>
                  {hasQuery ? ti("list.empty.withQuery") : t("noMatches")}
                </EmptyDescription>
              )}
            </>
          ) : (
            <>
              <EmptyTitle>{title}</EmptyTitle>
              <EmptyDescription>{message}</EmptyDescription>
            </>
          )}
        </EmptyHeader>
        {(filtered || canCreate) && (
          <EmptyContent>
            {filtered ? (
              <ButtonLink variant="outline" href={`/${kind}`}>
                {t("showAll")}
              </ButtonLink>
            ) : (
              <ButtonLink variant="secondary" href={`/${kind}/create`}>
                {t(`create.${kind}`)}
              </ButtonLink>
            )}
          </EmptyContent>
        )}
      </Empty>
    </div>
  );
}
