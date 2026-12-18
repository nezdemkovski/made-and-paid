import { useTranslation } from "react-i18next";

import { PageHeader, Panel } from "@/components/layout/page";
import { MoveForm } from "@/features/inventory/components/move-form";
import { useLocalCurrency } from "@/features/navigation/lib/shell-props";
import type { InventoryItem, InventoryMoveValues } from "@/types/inventory";

interface Props {
  item: InventoryItem;
  values: InventoryMoveValues;
  currencies: string[];
}

export default function Create({ item, values, currencies }: Props) {
  const { t } = useTranslation("inventory");
  const localCurrency = useLocalCurrency();
  return (
    <Panel>
      <PageHeader title={t("move.newTitle", { name: item.name })} />
      <MoveForm
        key={JSON.stringify(values)}
        initial={values}
        unitName={item.unit_name}
        editing={false}
        url={`/inventory-items/${item.id}/moves`}
        currencies={currencies}
        localCurrency={localCurrency}
      />
    </Panel>
  );
}
