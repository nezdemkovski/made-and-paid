import { useForm } from "@inertiajs/react";
import { CirclePlusIcon, Trash2Icon } from "@/components/icons";
import { useTranslation } from "react-i18next";

import { CurrencyOptions } from "@/components/common/currency-options";
import { FormRow } from "@/components/common/form-row";
import { Segmented } from "@/components/common/segmented";
import { inner } from "@/components/layout/page";
import { Button } from "@/components/ui/button";
import { Checkbox } from "@/components/ui/checkbox";
import { FieldError, FieldGroup, FieldSeparator } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { NativeSelect, NativeSelectOption } from "@/components/ui/native-select";
import { Spinner } from "@/components/ui/spinner";
import { Textarea } from "@/components/ui/textarea";
import { amountText, decimalOrNull } from "@/features/inventory/lib/inventory";
import { decimalString } from "@/lib/amount";
import { currencySymbol } from "@/lib/format";
import { cn } from "cn";
import type {
  ArticleNumberType,
  InventorySuggestFor,
  RetailPrice,
  SupplyType,
} from "@/types/inventory";
import { InventoryItemKind } from "@/types/inventory";

export interface ItemSource {
  kind: InventoryItemKind;
  name: string;
  sku: string | null;
  article_number_type: ArticleNumberType;
  article_number: string | null;
  suggest_for: InventorySuggestFor;
  unit_name: string | null;
  min_quantity: string | null;
  max_quantity: string | null;
  allow_below_zero: boolean;
  net_realizable_price?: string | null;
  purchase_price: string | null;
  retail_price: string | null;
  retail_prices: RetailPrice[];
  supply_type: SupplyType;
  quantity?: string | null;
}

interface ItemValues {
  kind: InventoryItemKind;
  name: string;
  sku: string;
  article_number_type: ArticleNumberType;
  article_number: string;
  suggest_for: InventorySuggestFor;
  unit_name: string;
  quantity: string;
  min_quantity: string;
  max_quantity: string;
  allow_below_zero: boolean;
  net_realizable_price: string;
  purchase_price: string;
  retail_price: string;
  retail_prices: RetailPrice[];
  supply_type: SupplyType;
}

const itemValues = (i: ItemSource, localCurrency: string): ItemValues => ({
  kind: i.kind,
  name: i.name,
  sku: i.sku ?? "",
  article_number_type: i.article_number_type,
  article_number: i.article_number ?? "",
  suggest_for: i.suggest_for,
  unit_name: i.unit_name ?? "",
  quantity: amountText(i.quantity),
  min_quantity: amountText(i.min_quantity),
  max_quantity: amountText(i.max_quantity),
  allow_below_zero: i.allow_below_zero,
  net_realizable_price: amountText(i.net_realizable_price ?? null, localCurrency),
  purchase_price: amountText(i.purchase_price, localCurrency),
  retail_price: amountText(i.retail_price, localCurrency),
  retail_prices: i.retail_prices.map((p) => ({
    currency: p.currency,
    amount: amountText(p.amount, p.currency),
  })),
  supply_type: i.supply_type,
});

const payload = (v: ItemValues, creating: boolean) => {
  const stock = v.kind === InventoryItemKind.Stock;
  return {
    ...(creating ? { kind: v.kind } : {}),
    name: v.name,
    sku: v.sku || null,
    article_number_type: v.article_number_type,
    article_number: v.article_number || null,
    suggest_for: v.suggest_for,
    unit_name: v.unit_name || null,
    ...(creating && stock ? { quantity: decimalOrNull(v.quantity) } : {}),
    ...(stock
      ? {
          net_realizable_price: decimalOrNull(v.net_realizable_price),
          min_quantity: decimalOrNull(v.min_quantity),
          max_quantity: decimalOrNull(v.max_quantity),
          allow_below_zero: v.allow_below_zero,
        }
      : {}),
    purchase_price: decimalOrNull(v.purchase_price),
    retail_price: decimalOrNull(v.retail_price),
    retail_prices: v.retail_prices
      .filter((p) => p.amount.trim() !== "")
      .map((p) => ({ currency: p.currency, amount: decimalString(p.amount) })),
    supply_type: v.supply_type,
  };
};

function FormError({ message }: { message?: string }) {
  return message ? <FieldError className="w-full">{message}</FieldError> : null;
}

export function ItemForm({
  initial,
  creating,
  url,
  currencies,
  localCurrency,
  submitLabel,
  articleNumberTypes,
  suggestFors,
  supplyTypes,
}: {
  initial: ItemSource;
  creating: boolean;
  url: string;
  currencies: string[];
  localCurrency: string;
  submitLabel: string;
  articleNumberTypes: ArticleNumberType[];
  suggestFors: InventorySuggestFor[];
  supplyTypes: SupplyType[];
}) {
  const { t } = useTranslation("inventory");
  const form = useForm(itemValues(initial, localCurrency));
  const { data: v, errors } = form;
  const err = errors as Record<string, string | undefined>;
  const stock = v.kind === InventoryItemKind.Stock;
  const symbol = currencySymbol(localCurrency);
  const field = (
    k:
      | "name"
      | "sku"
      | "article_number"
      | "unit_name"
      | "quantity"
      | "min_quantity"
      | "max_quantity"
      | "net_realizable_price"
      | "purchase_price"
      | "retail_price",
  ) => ({
    id: `item-${k}`,
    value: v[k],
    "aria-invalid": !!errors[k],
    onChange: (e: React.ChangeEvent<HTMLInputElement | HTMLTextAreaElement>) =>
      form.setData(k, e.target.value),
  });
  const setPrice = (i: number, patch: Partial<RetailPrice>) =>
    form.setData(
      "retail_prices",
      v.retail_prices.map((x, j) => (j === i ? { ...x, ...patch } : x)),
    );
  const priceErrors = Object.entries(err)
    .filter(([k]) => k.startsWith("retail_prices"))
    .map(([, m]) => m);

  return (
    <form
      className={cn(inner, "py-8")}
      onSubmit={(e) => {
        e.preventDefault();
        form.transform((data) => payload(data, creating));
        if (creating) form.post(url);
        else form.patch(url);
      }}
    >
      <FieldGroup className="mx-auto max-w-3xl gap-4">
        <FormRow label={t("form.name")} htmlFor="item-name" required>
          <Textarea {...field("name")} required rows={1} className="max-w-xl" />
          <FormError message={errors.name} />
        </FormRow>
        <FormRow label={t("form.sku")} htmlFor="item-sku" required={stock}>
          <Input {...field("sku")} required={stock} className="max-w-64" />
          <FormError message={errors.sku} />
        </FormRow>
        <FormRow label={t("form.articleNumberType")} htmlFor="item-article_number_type">
          <NativeSelect
            id="item-article_number_type"
            className="w-28"
            value={v.article_number_type}
            onChange={(e) =>
              form.setData("article_number_type", e.target.value as ArticleNumberType)
            }
          >
            {articleNumberTypes.map((a) => (
              <NativeSelectOption key={a} value={a}>
                {a.toUpperCase()}
              </NativeSelectOption>
            ))}
          </NativeSelect>
        </FormRow>
        <FormRow label={t("form.articleNumber")} htmlFor="item-article_number">
          <Input {...field("article_number")} className="max-w-64" />
          <FormError message={errors.article_number} />
        </FormRow>
        <FormRow label={t("form.suggestFor")}>
          <Segmented
            value={v.suggest_for}
            onChange={(s) => form.setData("suggest_for", s)}
            aria-label={t("form.suggestFor")}
            options={suggestFors.map((s) => ({ value: s, label: t(`suggestFor.${s}`) }))}
          />
        </FormRow>
        <FormRow label={t("form.unitName")} htmlFor="item-unit_name">
          <Input {...field("unit_name")} placeholder={t("form.unitPlaceholder")} className="w-32" />
          <FormError message={errors.unit_name} />
        </FormRow>

        {stock && (
          <>
            <FieldSeparator />
            {creating && (
              <FormRow label={t("form.quantity")} htmlFor="item-quantity" required>
                <Input
                  {...field("quantity")}
                  required
                  inputMode="decimal"
                  className="w-32 text-right"
                />
                <FormError message={errors.quantity} />
              </FormRow>
            )}
            <FormRow
              label={t("form.minQuantity")}
              htmlFor="item-min_quantity"
              hint={t("form.minQuantityHint")}
            >
              <Input {...field("min_quantity")} inputMode="decimal" className="w-32 text-right" />
              <FormError message={errors.min_quantity} />
            </FormRow>
            <FormRow
              label={t("form.maxQuantity")}
              htmlFor="item-max_quantity"
              hint={t("form.maxQuantityHint")}
            >
              <Input {...field("max_quantity")} inputMode="decimal" className="w-32 text-right" />
              <FormError message={errors.max_quantity} />
            </FormRow>
            <FormRow label={t("form.allowBelowZero")} htmlFor="item-allow_below_zero">
              <Checkbox
                id="item-allow_below_zero"
                checked={v.allow_below_zero}
                onCheckedChange={(c) => form.setData("allow_below_zero", !!c)}
              />
            </FormRow>
          </>
        )}

        <FieldSeparator />
        <FormRow
          label={
            stock ? t("form.purchasePrice") : t("form.purchasePriceLocal", { currency: symbol })
          }
          htmlFor="item-purchase_price"
          required={stock}
        >
          <Input
            {...field("purchase_price")}
            required={stock}
            inputMode="decimal"
            className="w-40 text-right"
          />
          <span className="text-sm text-muted-foreground">{symbol}</span>
          <FormError message={errors.purchase_price} />
        </FormRow>
        <FormRow label={t("form.retailPrice")} htmlFor="item-retail_price" required>
          <Input
            {...field("retail_price")}
            required
            inputMode="decimal"
            className="w-40 text-right"
          />
          <span className="text-sm text-muted-foreground">{symbol}</span>
          <FormError message={errors.retail_price} />
        </FormRow>
        {stock && (
          <FormRow label={t("form.netRealizablePrice")} htmlFor="item-net_realizable_price">
            <Input
              {...field("net_realizable_price")}
              inputMode="decimal"
              className="w-40 text-right"
            />
            <span className="text-sm text-muted-foreground">{symbol}</span>
            <FormError message={errors.net_realizable_price} />
          </FormRow>
        )}
        <FormRow label={t("form.otherPrices")}>
          <div className="flex flex-col gap-2">
            {v.retail_prices.map((p, i) => (
              <div key={i} className="flex flex-wrap items-center gap-2">
                <Input
                  aria-label={t("form.otherPriceAmount")}
                  inputMode="decimal"
                  required
                  className="w-32 text-right"
                  value={p.amount}
                  onChange={(e) => setPrice(i, { amount: e.target.value })}
                />
                <NativeSelect
                  aria-label={t("form.currency")}
                  className="w-28"
                  value={p.currency}
                  onChange={(e) => setPrice(i, { currency: e.target.value })}
                >
                  <CurrencyOptions currencies={currencies} except={[localCurrency]} />
                </NativeSelect>
                <span className="text-sm text-muted-foreground">{t("form.withoutVat")}</span>
                <Button
                  type="button"
                  variant="ghost-muted"
                  size="icon"
                  aria-label={t("form.removePrice")}
                  onClick={() =>
                    form.setData(
                      "retail_prices",
                      v.retail_prices.filter((_, j) => j !== i),
                    )
                  }
                >
                  <Trash2Icon />
                </Button>
              </div>
            ))}
            <div>
              <Button
                type="button"
                variant="outline-primary"
                size="sm"
                onClick={() =>
                  form.setData("retail_prices", [
                    ...v.retail_prices,
                    {
                      currency: currencies.find((c) => c !== localCurrency) ?? "EUR",
                      amount: "",
                    },
                  ])
                }
              >
                <CirclePlusIcon data-icon="inline-start" />
                {t("form.addPrice")}
              </Button>
            </div>
            {priceErrors.length > 0 && <FormError message={priceErrors[0]} />}
          </div>
        </FormRow>
        <FormRow label={t("form.supplyType")}>
          <Segmented
            value={v.supply_type}
            onChange={(s) => form.setData("supply_type", s)}
            aria-label={t("form.supplyType")}
            options={supplyTypes.map((s) => ({ value: s, label: t(`supplyType.${s}`) }))}
          />
        </FormRow>

        <div className="mt-6 flex justify-center">
          <Button
            type="submit"
            variant="secondary"
            size="lg"
            disabled={form.processing || !v.name.trim()}
          >
            {form.processing && <Spinner data-icon="inline-start" />}
            {submitLabel}
          </Button>
        </div>
      </FieldGroup>
    </form>
  );
}
