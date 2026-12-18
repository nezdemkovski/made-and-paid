import { useState } from "react";
import { useForm } from "@inertiajs/react";
import { PackageSearchIcon, Trash2Icon } from "@/components/icons";
import { useTranslation } from "react-i18next";

import { CurrencyOptions } from "@/components/common/currency-options";
import { DateInput } from "@/components/common/date-input";
import { FormRow } from "@/components/common/form-row";
import { Segmented } from "@/components/common/segmented";
import { inner, PageHeader, Panel } from "@/components/layout/page";
import { Button } from "@/components/ui/button";
import {
  Command,
  CommandEmpty,
  CommandGroup,
  CommandInput,
  CommandItem,
  CommandList,
} from "@/components/ui/command";
import { FieldError, FieldGroup } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { NativeSelect } from "@/components/ui/native-select";
import { Popover, PopoverContent, PopoverTrigger } from "@/components/ui/popover";
import { Spinner } from "@/components/ui/spinner";
import { Textarea } from "@/components/ui/textarea";
import { decimalOrNull, isZero } from "@/features/inventory/lib/inventory";
import { decimalString } from "@/lib/amount";
import { currencySymbol } from "@/lib/format";
import { cn } from "cn";
import type { InventoryItem } from "@/types/inventory";
import { InventoryMoveDirection } from "@/types/inventory";

interface Props {
  items: InventoryItem[];
  movedOn: string;
  localCurrency: string;
  currencies: string[];
}

interface Line {
  item: InventoryItem;
  quantity: string;
  currency: string;
  price: string;
  native_price: string;
}

interface BatchValues {
  direction: InventoryMoveDirection;
  moved_on: string;
  private_note: string;
  lines: Line[];
}

const COLUMNS = "grid-cols-[1fr_6rem_6rem_7rem_7rem_2.5rem]";

function ItemPicker({
  items,
  label,
  onPick,
}: {
  items: InventoryItem[];
  label: string;
  onPick: (item: InventoryItem) => void;
}) {
  const { t } = useTranslation("inventory");
  const [open, setOpen] = useState(false);
  return (
    <Popover open={open} onOpenChange={setOpen}>
      <PopoverTrigger render={<Button type="button" variant="ghost" size="sm" />}>
        <PackageSearchIcon data-icon="inline-start" />
        {label}
      </PopoverTrigger>
      <PopoverContent className="w-96 p-0" align="start">
        <Command>
          <CommandInput
            autoFocus
            aria-label={t("picker.search")}
            placeholder={t("picker.placeholder")}
          />
          <CommandList aria-label={t("picker.results")}>
            <CommandEmpty>{t("picker.empty")}</CommandEmpty>
            <CommandGroup>
              {items.map((item) => (
                <CommandItem
                  key={item.id}
                  value={String(item.id)}
                  keywords={[item.name, item.sku ?? "", item.article_number ?? ""]}
                  onSelect={() => {
                    onPick(item);
                    setOpen(false);
                  }}
                >
                  <span className="min-w-0 flex-1">
                    <span className="block truncate">{item.name}</span>
                    {item.sku && (
                      <span className="block text-xs text-muted-foreground">{item.sku}</span>
                    )}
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

export default function Create({ items, movedOn, localCurrency, currencies }: Props) {
  const { t } = useTranslation("inventory");
  const form = useForm<BatchValues>({
    direction: InventoryMoveDirection.In,
    moved_on: movedOn,
    private_note: "",
    lines: [],
  });
  const { data: v } = form;
  const errors = form.errors as Record<string, string | undefined>;
  const change = (i: number, patch: Partial<Line>) =>
    form.setData(
      "lines",
      v.lines.map((x, j) => (j === i ? { ...x, ...patch } : x)),
    );
  const valid = v.lines.length > 0 && v.lines.every((l) => !isZero(decimalString(l.quantity)));
  const out = v.direction === InventoryMoveDirection.Out;
  const lineError = (i: number) =>
    Object.entries(errors).find(([k]) => k.startsWith(`lines.${i}.`))?.[1];

  return (
    <Panel>
      <PageHeader title={t("batch.title")} />
      <form
        className={cn(inner, "py-8")}
        onSubmit={(e) => {
          e.preventDefault();
          form.transform((data) => ({
            direction: data.direction,
            moved_on: data.moved_on,
            private_note: data.private_note || null,
            lines: data.lines.map((l) => ({
              inventory_item_id: l.item.id,
              quantity: decimalString(l.quantity),
              currency: l.currency,
              price: decimalOrNull(l.price),
              native_price: l.currency === localCurrency ? null : decimalOrNull(l.native_price),
            })),
          }));
          form.post("/inventory-batches");
        }}
      >
        <FieldGroup className="mx-auto max-w-4xl gap-4">
          <FormRow label={t("move.direction")}>
            <Segmented
              value={v.direction}
              aria-label={t("move.direction")}
              onChange={(d) => form.setData("direction", d)}
              options={[
                { value: InventoryMoveDirection.In, label: t("move.in") },
                { value: InventoryMoveDirection.Out, label: t("move.out") },
              ]}
            />
          </FormRow>
          <FormRow label={t("move.date")} htmlFor="batch-date">
            <DateInput
              id="batch-date"
              className="w-44"
              value={v.moved_on}
              onChange={(e) => form.setData("moved_on", e.target.value)}
            />
            {errors.moved_on && <FieldError className="w-full">{errors.moved_on}</FieldError>}
          </FormRow>
          <FormRow label={t("move.note")} htmlFor="batch-note">
            <Textarea
              id="batch-note"
              className="max-w-xl"
              value={v.private_note}
              onChange={(e) => form.setData("private_note", e.target.value)}
            />
          </FormRow>
          <div className="mt-4 flex flex-col gap-2 overflow-x-auto">
            <div
              className={cn(
                "hidden gap-2 text-xs text-muted-foreground uppercase md:grid",
                COLUMNS,
              )}
            >
              <span>{t("batch.item")}</span>
              <span className="text-right">{t("batch.quantity")}</span>
              <span>{t("batch.currency")}</span>
              <span className="text-right">{t("batch.price")}</span>
              <span className="text-right">
                {t("batch.nativePrice", { currency: currencySymbol(localCurrency) })}
              </span>
              <span />
            </div>
            {v.lines.map((l, i) => (
              <div key={`${l.item.id}-${i}`} className="flex flex-col gap-1">
                <div className={cn("grid items-center gap-2", COLUMNS)}>
                  <span className="truncate">{l.item.name}</span>
                  <Input
                    aria-label={t("batch.quantityOf", { name: l.item.name })}
                    inputMode="decimal"
                    className="text-right"
                    value={l.quantity}
                    onChange={(e) => change(i, { quantity: e.target.value })}
                  />
                  <NativeSelect
                    aria-label={t("batch.currencyOf", { name: l.item.name })}
                    value={l.currency}
                    onChange={(e) => change(i, { currency: e.target.value })}
                  >
                    <CurrencyOptions currencies={currencies} />
                  </NativeSelect>
                  <Input
                    aria-label={t("batch.priceOf", { name: l.item.name })}
                    inputMode="decimal"
                    placeholder={t("batch.defaultPrice")}
                    className="text-right"
                    value={l.price}
                    onChange={(e) => change(i, { price: e.target.value })}
                  />
                  <Input
                    aria-label={t("batch.nativePriceOf", {
                      name: l.item.name,
                      currency: currencySymbol(localCurrency),
                    })}
                    inputMode="decimal"
                    disabled={l.currency === localCurrency}
                    className="text-right"
                    value={l.currency === localCurrency ? "" : l.native_price}
                    onChange={(e) => change(i, { native_price: e.target.value })}
                  />
                  <Button
                    type="button"
                    variant="ghost-muted"
                    size="icon"
                    aria-label={t("batch.remove")}
                    onClick={() =>
                      form.setData(
                        "lines",
                        v.lines.filter((_, j) => j !== i),
                      )
                    }
                  >
                    <Trash2Icon />
                  </Button>
                </div>
                {lineError(i) && <FieldError>{lineError(i)}</FieldError>}
              </div>
            ))}
            {errors.lines && <FieldError>{errors.lines}</FieldError>}
            <div>
              <ItemPicker
                items={items}
                label={t("batch.addItem")}
                onPick={(item) =>
                  form.setData("lines", [
                    ...v.lines,
                    {
                      item,
                      quantity: "1",
                      currency: localCurrency,
                      price: "",
                      native_price: "",
                    },
                  ])
                }
              />
            </div>
          </div>
          <div className="mt-6 flex justify-center">
            <Button
              type="submit"
              variant="secondary"
              size="lg"
              disabled={!valid || form.processing}
            >
              {form.processing && <Spinner data-icon="inline-start" />}
              {out ? t("batch.issue") : t("batch.receive")}
            </Button>
          </div>
        </FieldGroup>
      </form>
    </Panel>
  );
}
