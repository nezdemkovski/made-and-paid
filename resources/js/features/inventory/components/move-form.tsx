import { PriceSide } from "@/types/inventory";
import { useForm, usePage } from "@inertiajs/react";
import { useTranslation } from "react-i18next";

import { CurrencyOptions } from "@/components/common/currency-options";
import { DateInput } from "@/components/common/date-input";
import { FormRow } from "@/components/common/form-row";
import { Segmented } from "@/components/common/segmented";
import { inner } from "@/components/layout/page";
import { Button } from "@/components/ui/button";
import { FieldError, FieldGroup } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { NativeSelect } from "@/components/ui/native-select";
import { Spinner } from "@/components/ui/spinner";
import { Textarea } from "@/components/ui/textarea";
import { amountText, decimalOrNull, isZero } from "@/features/inventory/lib/inventory";
import { decimalString } from "@/lib/amount";
import { useLookup, lookupValue } from "@/lib/lookups";
import type { Lookup } from "@/types/shared";
import { currencySymbol } from "@/lib/format";
import { cn } from "cn";
import type { InventoryMovePrice, InventoryMoveValues } from "@/types/inventory";
import { InventoryMoveDirection } from "@/types/inventory";

interface LocalPrice {
  currency: string;
  date: string;
  price: string;
  amount: string | null;
}

type PriceDraft = { currency: string; price: string; native_price: string | null };

const draft = (p: InventoryMovePrice, localCurrency: string): PriceDraft => ({
  currency: p.currency,
  price: amountText(p.price, p.currency),
  native_price: p.native_price == null ? null : amountText(p.native_price, localCurrency),
});

interface MoveValues {
  direction: InventoryMoveDirection;
  moved_on: string;
  quantity: string;
  purchase: PriceDraft;
  retail: PriceDraft;
  private_note: string;
}

function FormError({ message }: { message?: string }) {
  return message ? <FieldError className="w-full">{message}</FieldError> : null;
}

function PriceFields({
  side,
  value,
  local,
  currencies,
  errors,
  onChange,
}: {
  side: PriceSide;
  local: string;
  currencies: string[];
  value: PriceDraft;
  errors: Record<string, string | undefined>;
  onChange: (value: PriceDraft) => void;
}) {
  const { t } = useTranslation("inventory");
  const id = `move-${side}`;
  const symbol = currencySymbol(local);
  return (
    <>
      <FormRow label={t(`move.${side}Currency`)} htmlFor={`${id}-currency`}>
        <NativeSelect
          id={`${id}-currency`}
          className="w-28"
          value={value.currency}
          onChange={(e) => onChange({ ...value, currency: e.target.value })}
        >
          <CurrencyOptions currencies={currencies} />
        </NativeSelect>
        <FormError message={errors.currency} />
      </FormRow>
      <FormRow label={t(`move.${side}Price`)} htmlFor={`${id}-price`} required>
        <Input
          id={`${id}-price`}
          inputMode="decimal"
          required
          aria-invalid={!!errors.price}
          className="w-40 text-right"
          value={value.price}
          onChange={(e) => onChange({ ...value, price: e.target.value })}
        />
        <span className="text-sm text-muted-foreground">{value.currency}</span>
        <FormError message={errors.price} />
      </FormRow>
      {value.currency !== local && (
        <FormRow
          label={t(`move.${side}PriceLocal`, { currency: symbol })}
          htmlFor={`${id}-native`}
          required
        >
          <Input
            id={`${id}-native`}
            inputMode="decimal"
            required
            aria-invalid={!!errors.native_price}
            className="w-40 text-right"
            value={value.native_price ?? ""}
            onChange={(e) => onChange({ ...value, native_price: e.target.value })}
          />
          <span className="text-sm text-muted-foreground">{symbol}</span>
          <FormError message={errors.native_price} />
        </FormRow>
      )}
    </>
  );
}

export function MoveForm({
  initial,
  unitName,
  editing,
  url,
  currencies,
  localCurrency,
}: {
  initial: InventoryMoveValues;
  unitName: string | null;
  editing: boolean;
  url: string;
  currencies: string[];
  localCurrency: string;
}) {
  const { t } = useTranslation("inventory");
  const form = useForm<MoveValues>({
    direction: initial.direction,
    moved_on: initial.moved_on,
    quantity: amountText(initial.quantity),
    purchase: draft(initial.purchase, localCurrency),
    retail: draft(initial.retail, localCurrency),
    private_note: initial.private_note ?? "",
  });
  const { data: v } = form;
  const errors = form.errors as Record<string, string | undefined>;
  const out = v.direction === InventoryMoveDirection.Out;
  const side = out ? PriceSide.Retail : PriceSide.Purchase;
  const active = v[side];
  const price = decimalString(active.price, "");
  const query =
    active.currency !== localCurrency && price && v.moved_on && active.native_price === null
      ? { price_currency: active.currency, price_date: v.moved_on, unit_price: price }
      : null;
  useLookup("localPrice", query);
  const result = lookupValue(usePage().props.localPrice as Lookup<LocalPrice> | undefined);
  const suggested =
    query &&
    result &&
    result.date === query.price_date &&
    result.price === query.unit_price &&
    result.currency === query.price_currency
      ? amountText(result.amount, localCurrency)
      : "";
  const localPrice = active.native_price ?? suggested;
  const unit = unitName || t("move.units");

  return (
    <form
      className={cn(inner, "py-8")}
      onSubmit={(e) => {
        e.preventDefault();
        form.transform((data) => {
          const p = data.direction === InventoryMoveDirection.Out ? data.retail : data.purchase;
          return {
            direction: data.direction,
            moved_on: data.moved_on,
            quantity: decimalString(data.quantity),
            currency: p.currency,
            price: decimalOrNull(p.price),
            native_price: p.currency === localCurrency ? null : decimalOrNull(localPrice),
            private_note: data.private_note || null,
          };
        });
        if (editing) form.patch(url);
        else form.post(url);
      }}
    >
      <FieldGroup className="mx-auto max-w-3xl gap-4">
        <FormRow label={t("move.direction")}>
          {editing ? (
            <span>{t(`move.${v.direction}`)}</span>
          ) : (
            <Segmented
              value={v.direction}
              aria-label={t("move.direction")}
              onChange={(d) => form.setData("direction", d)}
              options={[
                { value: InventoryMoveDirection.In, label: t("move.in") },
                { value: InventoryMoveDirection.Out, label: t("move.out") },
              ]}
            />
          )}
          <FormError message={errors.direction} />
        </FormRow>
        <FormRow label={t("move.date")} htmlFor="move-date">
          <DateInput
            id="move-date"
            required
            className="w-44"
            value={v.moved_on}
            onChange={(e) => form.setData("moved_on", e.target.value)}
          />
          <FormError message={errors.moved_on} />
        </FormRow>
        <FormRow label={t("move.quantity", { unit })} htmlFor="move-quantity" required>
          <Input
            id="move-quantity"
            inputMode="decimal"
            required
            aria-invalid={!!errors.quantity}
            className="w-32 text-right"
            value={v.quantity}
            onChange={(e) => form.setData("quantity", e.target.value)}
          />
          {unitName && <span className="text-sm text-muted-foreground">{unitName}</span>}
          <FormError message={errors.quantity} />
        </FormRow>
        <PriceFields
          side={side}
          value={{ ...active, native_price: localPrice }}
          local={localCurrency}
          currencies={currencies}
          errors={errors}
          onChange={(p) =>
            form.setData(
              side,
              p.currency !== active.currency || p.price !== active.price
                ? { ...p, native_price: null }
                : p,
            )
          }
        />
        <FormRow label={t("move.note")} htmlFor="move-note">
          <Textarea
            id="move-note"
            className="max-w-xl"
            value={v.private_note}
            onChange={(e) => form.setData("private_note", e.target.value)}
          />
          <FormError message={errors.private_note} />
        </FormRow>
        <div className="mt-6 flex justify-center">
          <Button
            type="submit"
            variant="secondary"
            size="lg"
            disabled={form.processing || isZero(decimalString(v.quantity))}
          >
            {form.processing && <Spinner data-icon="inline-start" />}
            {editing ? t("move.save") : t("move.submit")}
          </Button>
        </div>
      </FieldGroup>
    </form>
  );
}
