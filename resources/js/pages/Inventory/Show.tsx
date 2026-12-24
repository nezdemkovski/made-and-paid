import { Link, router, useForm } from "@inertiajs/react";
import {
  ArchiveIcon,
  ArchiveRestoreIcon,
  CirclePlusIcon,
  CopyIcon,
  PencilIcon,
  Trash2Icon,
} from "@/components/icons";
import { useTranslation } from "react-i18next";

import { useConfirm } from "@/components/common/confirm";
import { PrivateNote } from "@/components/common/private-note";
import { Panel, inner, SectionTitle } from "@/components/layout/page";
import { Badge } from "@/components/ui/badge";
import {
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
} from "@/components/ui/dropdown-menu";
import { Separator } from "@/components/ui/separator";
import {
  ActionMenu,
  ActionTile,
  ActionTileLink,
  ActionTiles,
} from "@/features/documents/components/action-tiles";
import { DocumentHeader } from "@/features/documents/components/document-header";
import { MovesTable } from "@/features/inventory/components/moves-table";
import { useLocalCurrency } from "@/features/navigation/lib/shell-props";
import { money, number } from "@/lib/format";
import { cn } from "cn";
import type { InventoryItemDetail } from "@/types/inventory";
import { InventoryItemKind } from "@/types/inventory";

interface Props {
  item: InventoryItemDetail;
}

function Fact({ label, children }: { label: string; children: React.ReactNode }) {
  return (
    <div className="flex gap-4 py-1">
      <dt className="w-48 flex-none text-muted-foreground">{label}</dt>
      <dd className="min-w-0 tabular-nums">{children}</dd>
    </div>
  );
}

export default function Show({ item }: Props) {
  const { t } = useTranslation("inventory");
  const { t: tc } = useTranslation();
  const localCurrency = useLocalCurrency();
  const [confirm, confirmDialog] = useConfirm();
  const noteForm = useForm({});
  const path = `/inventory-items/${item.id}`;
  const stock = item.kind === InventoryItemKind.Stock;
  const unit = item.unit_name ?? "";
  const perUnit = (amount: string, currency = localCurrency) =>
    `${money(amount, currency, { maximumFractionDigits: 5 })}${unit ? `/${unit}` : ""}`;
  const duplicate = `/inventory-items/create?kind=${item.kind}&from=${item.id}`;
  const archive = () =>
    router.post(`${path}/archive`, {}, { onSuccess: () => router.visit("/inventory-items") });
  const unarchive = () => router.delete(`${path}/archive`, { preserveScroll: true });
  const saveNote = (note: string | null) =>
    new Promise<void>((resolve) => {
      noteForm.transform(() => ({ private_note: note }));
      noteForm.patch(path, { preserveScroll: true, onFinish: () => resolve() });
    });

  return (
    <Panel>
      {confirmDialog}
      <DocumentHeader
        title={<span className="whitespace-pre-wrap">{item.name}</span>}
        actions={
          <ActionTiles>
            {item.archived ? (
              <>
                <ActionTileLink
                  icon={<CopyIcon />}
                  label={tc("actions.duplicate")}
                  href={duplicate}
                />
                <ActionTile
                  icon={<ArchiveRestoreIcon />}
                  label={t("actions.unarchive")}
                  onClick={unarchive}
                />
              </>
            ) : (
              <>
                {stock && (
                  <ActionTileLink
                    icon={<CirclePlusIcon />}
                    label={t("actions.addMove")}
                    href={`${path}/moves/create`}
                  />
                )}
                <ActionTileLink
                  icon={<PencilIcon />}
                  label={tc("actions.edit")}
                  href={`${path}/edit`}
                />
                <ActionMenu label={tc("actions.more")} aria-label={t("detail.moreActions")}>
                  <DropdownMenuContent align="end">
                    <DropdownMenuGroup>
                      <DropdownMenuItem render={<Link href={duplicate} />}>
                        <CopyIcon />
                        {tc("actions.duplicate")}
                      </DropdownMenuItem>
                      {item.moves.length > 0 ? (
                        <DropdownMenuItem onClick={archive}>
                          <ArchiveIcon />
                          {t("actions.archive")}
                        </DropdownMenuItem>
                      ) : (
                        <DropdownMenuItem
                          variant="destructive"
                          onClick={() =>
                            confirm({
                              title: t("deleteConfirm"),
                              confirm: tc("actions.delete"),
                              destructive: true,
                              onConfirm: () => router.delete(path),
                            })
                          }
                        >
                          <Trash2Icon />
                          {tc("actions.delete")}
                        </DropdownMenuItem>
                      )}
                    </DropdownMenuGroup>
                  </DropdownMenuContent>
                </ActionMenu>
              </>
            )}
          </ActionTiles>
        }
      >
        <div className="mt-1 flex flex-wrap items-center gap-x-6 text-sm">
          {item.archived ? (
            <Badge variant="secondary">{t("detail.archived")}</Badge>
          ) : (
            stock && (
              <span>
                {t("detail.inStock")}{" "}
                <strong className="tabular-nums" data-testid="stock-quantity">
                  {number(item.quantity ?? "0", 3)} {unit}
                </strong>
              </span>
            )
          )}
          {item.sku && <span>SKU: {item.sku}</span>}
        </div>
      </DocumentHeader>

      <SectionTitle className="border-t">{t("detail.facts")}</SectionTitle>
      <dl className={cn(inner, "grid gap-x-12 pb-6 md:grid-cols-2")}>
        <div>
          <Fact label={t("detail.purchasePrice")}>
            {item.purchase_price !== null && perUnit(item.purchase_price)}
          </Fact>
          {stock && (
            <>
              <Fact label={t("detail.averageCost")}>
                {item.average_cost !== null && perUnit(item.average_cost)}
              </Fact>
              <Fact label={t("detail.purchaseValue")}>
                {item.purchase_value !== null && money(item.purchase_value, localCurrency)}
              </Fact>
              {item.stocktake_value != null && (
                <Fact label={t("detail.stocktakeValue")}>
                  {money(item.stocktake_value, localCurrency)}
                </Fact>
              )}
            </>
          )}
          <Fact label={t("detail.retailPrice")}>
            {perUnit(item.retail_price)}
            {item.retail_prices.length > 0 && (
              <span className="ml-2 text-muted-foreground">
                ({t("detail.otherPrices")}:{" "}
                {item.retail_prices.map((p) => perUnit(p.amount, p.currency)).join(", ")})
              </span>
            )}
          </Fact>
          {stock && (
            <>
              <Fact label={t("detail.saleValue")}>
                {item.sale_value !== null && money(item.sale_value, localCurrency)}
              </Fact>
              <Fact label={t("detail.margin")}>
                {item.margin !== null &&
                  item.margin_amount !== null &&
                  `${number(item.margin, 1)} % (${money(item.margin_amount, localCurrency)})`}
              </Fact>
            </>
          )}
        </div>
        <div>
          <Fact label={t("form.supplyType")}>{t(`supplyType.${item.supply_type}`)}</Fact>
          {item.article_number && (
            <Fact label={item.article_number_type.toUpperCase()}>{item.article_number}</Fact>
          )}
          {stock && item.min_quantity !== null && (
            <Fact label={t("form.minQuantity")}>
              {number(item.min_quantity, 3)} {unit}
            </Fact>
          )}
          {stock && item.max_quantity !== null && (
            <Fact label={t("form.maxQuantity")}>
              {number(item.max_quantity, 3)} {unit}
            </Fact>
          )}
          <p className="py-1">
            {!stock
              ? t("detail.notTracked")
              : item.allow_below_zero
                ? t("detail.belowZeroAllowed")
                : t("detail.belowZeroForbidden")}
          </p>
          <p className="py-1">{t(`suggestForLong.${item.suggest_for}`)}</p>
        </div>
      </dl>

      <Separator />
      <PrivateNote
        key={item.id}
        value={item.private_note}
        pending={noteForm.processing}
        onSave={saveNote}
      />

      {stock && (
        <>
          <SectionTitle className="border-t">{t("detail.moves")}</SectionTitle>
          <div className={cn(inner, "pb-6")}>
            {item.moves.length === 0 ? (
              <p className="text-muted-foreground">{t("detail.noMoves")}</p>
            ) : (
              <MovesTable
                moves={item.moves}
                unitName={item.unit_name}
                label={t("detail.moves")}
                localCurrency={localCurrency}
              />
            )}
          </div>
        </>
      )}
    </Panel>
  );
}
