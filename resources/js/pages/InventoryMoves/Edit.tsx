import { useTranslation } from "react-i18next";

import { PageHeader, Panel } from "@/components/layout/page";
import { MoveForm } from "@/features/inventory/components/move-form";
import { useLocalCurrency } from "@/features/navigation/lib/shell-props";
import type { InventoryItem, InventoryMove, InventoryMoveValues } from "@/types/inventory";

interface Props {
  item: InventoryItem;
  move: InventoryMove;
  values: InventoryMoveValues;
  currencies: string[];
}

export default function Edit({ item, move, values, currencies }: Props) {
  const { t } = useTranslation("inventory");
  const localCurrency = useLocalCurrency();
  return (
    <Panel>
      <PageHeader title={t("move.editTitle", { name: item.name })} />
      <MoveForm
        key={move.id}
        initial={values}
        unitName={item.unit_name}
        editing
        url={`/inventory-moves/${move.id}`}
        currencies={currencies}
        localCurrency={localCurrency}
      />
    </Panel>
  );
}
