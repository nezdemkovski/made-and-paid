import { Link, router } from "@inertiajs/react";
import { EllipsisIcon } from "@/components/icons";
import { useTranslation } from "react-i18next";

import { useConfirm } from "@/components/common/confirm";
import { Button } from "@/components/ui/button";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import type { InventoryMove } from "@/types/inventory";

export function MoveActions({ move }: { move: InventoryMove }) {
  const { t } = useTranslation("inventory");
  const { t: tc } = useTranslation();
  const [confirm, dialog] = useConfirm();
  const item = move.inventory_item_id;
  return (
    <>
      {dialog}
      <DropdownMenu>
        <DropdownMenuTrigger
          render={<Button variant="ghost" size="icon-sm" aria-label={t("moves.actions")} />}
        >
          <EllipsisIcon />
        </DropdownMenuTrigger>
        <DropdownMenuContent align="end">
          <DropdownMenuGroup>
            {!move.invoice_id && !move.expense_id && (
              <DropdownMenuItem render={<Link href={`/inventory-moves/${move.id}/edit`} />}>
                {tc("actions.edit")}
              </DropdownMenuItem>
            )}
            <DropdownMenuItem
              render={<Link href={`/inventory-items/${item}/moves/create?from=${move.id}`} />}
            >
              {tc("actions.duplicate")}
            </DropdownMenuItem>
            {!move.invoice_id && !move.expense_id && (
              <DropdownMenuItem
                variant="destructive"
                onClick={() =>
                  confirm({
                    title: t("moves.deleteConfirm"),
                    confirm: tc("actions.delete"),
                    destructive: true,
                    onConfirm: () =>
                      new Promise<void>((resolve) =>
                        router.delete(`/inventory-moves/${move.id}`, {
                          preserveScroll: true,
                          onFinish: () => resolve(),
                        }),
                      ),
                  })
                }
              >
                {tc("actions.delete")}
              </DropdownMenuItem>
            )}
          </DropdownMenuGroup>
        </DropdownMenuContent>
      </DropdownMenu>
    </>
  );
}
