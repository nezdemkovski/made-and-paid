import { useTranslation } from "react-i18next";

import { PageHeader, Panel } from "@/components/layout/page";
import { ItemForm } from "@/features/inventory/components/item-form";
import type {
  ArticleNumberType,
  InventorySuggestFor,
  RetailPrice,
  SupplyType,
} from "@/types/inventory";
import { InventoryItemKind } from "@/types/inventory";

interface InventoryItemPrefill {
  kind: InventoryItemKind;
  name: string;
  quantity: string | null;
  sku: string | null;
  article_number_type: ArticleNumberType;
  article_number: string | null;
  suggest_for: InventorySuggestFor;
  unit_name: string | null;
  min_quantity: string | null;
  max_quantity: string | null;
  allow_below_zero: boolean;
  purchase_price: string | null;
  retail_price: string | null;
  retail_prices: RetailPrice[];
  supply_type: SupplyType;
  local_currency: string;
}

interface Props {
  values: InventoryItemPrefill;
  currencies: string[];
  articleNumberTypes: ArticleNumberType[];
  suggestFors: InventorySuggestFor[];
  supplyTypes: SupplyType[];
}

export default function Create({
  values,
  currencies,
  articleNumberTypes,
  suggestFors,
  supplyTypes,
}: Props) {
  const { t } = useTranslation("inventory");
  return (
    <Panel>
      <PageHeader
        title={
          values.kind === InventoryItemKind.Stock ? t("newStockTitle") : t("newPriceListTitle")
        }
      />
      <ItemForm
        key={JSON.stringify(values)}
        initial={values}
        creating
        url="/inventory-items"
        currencies={currencies}
        articleNumberTypes={articleNumberTypes}
        suggestFors={suggestFors}
        supplyTypes={supplyTypes}
        localCurrency={values.local_currency}
        submitLabel={t("form.create")}
      />
    </Panel>
  );
}
