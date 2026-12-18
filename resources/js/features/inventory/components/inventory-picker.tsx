import { useWorkspacePage } from "@/lib/workspace";
import { useState } from "react";
import { BoxIcon, PackageSearchIcon } from "@/components/icons";
import { useTranslation } from "react-i18next";

import { Button } from "@/components/ui/button";
import {
  Command,
  CommandEmpty,
  CommandGroup,
  CommandInput,
  CommandItem,
  CommandList,
} from "@/components/ui/command";
import { Popover, PopoverContent, PopoverTrigger } from "@/components/ui/popover";
import { useLookup } from "@/lib/lookups";
import { useLocalCurrency } from "@/features/navigation/lib/shell-props";
import { money, number } from "@/lib/format";
import type { InventorySuggestion } from "@/types/invoices";

export function InventoryPicker({
  currency,
  label,
  onPick,
}: {
  currency?: string;
  label?: string;
  onPick: (item: InventorySuggestion) => void;
}) {
  const localCurrency = useLocalCurrency();
  const { t } = useTranslation("inventory");
  const { inventorySuggestions } = useWorkspacePage<{
    inventorySuggestions?: InventorySuggestion[];
    [key: string]: unknown;
  }>().props;
  const [open, setOpen] = useState(false);
  const [q, setQ] = useState("");
  useLookup(
    "inventorySuggestions",
    open ? { line_search: q, currency: currency ?? "" } : null,
    200,
  );
  const data = inventorySuggestions ?? [];

  return (
    <Popover open={open} onOpenChange={setOpen}>
      <PopoverTrigger render={<Button type="button" variant="ghost" size="sm" />}>
        <PackageSearchIcon data-icon="inline-start" />
        {label ?? t("picker.trigger")}
      </PopoverTrigger>
      <PopoverContent className="w-96 p-0" align="start">
        <Command shouldFilter={false}>
          <CommandInput
            autoFocus
            aria-label={t("picker.search")}
            placeholder={t("picker.placeholder")}
            value={q}
            onValueChange={setQ}
          />
          <CommandList aria-label={t("picker.results")}>
            {inventorySuggestions && <CommandEmpty>{t("picker.empty")}</CommandEmpty>}
            <CommandGroup>
              {data.map((item) => (
                <CommandItem
                  key={item.id}
                  value={String(item.id)}
                  onSelect={() => {
                    onPick(item);
                    setOpen(false);
                    setQ("");
                  }}
                >
                  {item.track_quantity && <BoxIcon className="text-muted-foreground" aria-hidden />}
                  <span className="min-w-0 flex-1">
                    <span className="block truncate">{item.name}</span>
                    <span className="block text-xs text-muted-foreground">
                      {[
                        item.sku,
                        item.track_quantity
                          ? t("picker.inStock", {
                              quantity: number(item.quantity ?? 0, 3),
                              unit: item.unit_name ?? "",
                            })
                          : t("picker.priceList"),
                      ]
                        .filter(Boolean)
                        .join(" · ")}
                    </span>
                  </span>
                  <span className="tabular-nums">
                    {money(item.unit_price, currency ?? localCurrency, {
                      maximumFractionDigits: 5,
                    })}
                  </span>
                </CommandItem>
              ))}
            </CommandGroup>
          </CommandList>
        </Command>
      </PopoverContent>
    </Popover>
  );
}
