import { useTranslation } from "react-i18next";

import { PageHeader, Panel } from "@/components/layout/page";
import { ItemForm } from "@/features/inventory/components/item-form";
import { useLocalCurrency } from "@/features/navigation/lib/shell-props";
import type {
  ArticleNumberType,
  InventoryItem,
  InventorySuggestFor,
  SupplyType,
} from "@/types/inventory";
import { InventoryItemKind } from "@/types/inventory";

interface Props {
  item: InventoryItem;
  currencies: string[];
  articleNumberTypes: ArticleNumberType[];
  suggestFors: InventorySuggestFor[];
  supplyTypes: SupplyType[];
}

export default function Edit({
  item,
  currencies,
  articleNumberTypes,
  suggestFors,
  supplyTypes,
}: Props) {
  const { t } = useTranslation("inventory");
  const localCurrency = useLocalCurrency();
  return (
    <Panel>
      <PageHeader
        title={item.kind === InventoryItemKind.PriceList ? t("editPriceListTitle") : t("editTitle")}
      />
      <ItemForm
        key={item.id}
        initial={item}
        creating={false}
        url={`/inventory-items/${item.id}`}
        currencies={currencies}
        articleNumberTypes={articleNumberTypes}
        suggestFors={suggestFors}
        supplyTypes={supplyTypes}
        localCurrency={localCurrency}
        submitLabel={t("form.save")}
      />
    </Panel>
  );
}
