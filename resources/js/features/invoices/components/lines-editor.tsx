import { useBlockSave } from "@/components/common/editor-guard";
import { useForm } from "@inertiajs/react";
import { memo, useCallback, useEffect, useId, useMemo, useRef, useState } from "react";
import type { InertiaFormProps } from "@inertiajs/react";
import { useTranslation } from "react-i18next";
import {
  BoxIcon,
  CircleXIcon,
  GripVerticalIcon,
  CirclePlusIcon,
  PercentIcon,
} from "@/components/icons";

import { Button } from "@/components/ui/button";
import { FieldError } from "@/components/ui/field";
import { Label } from "@/components/ui/label";
import { Input } from "@/components/ui/input";
import { VatRateSelect } from "@/components/common/vat-rate-select";
import { InputGroup, InputGroupAddon, InputGroupTextarea } from "@/components/ui/input-group";
import { decimalString, isZero } from "@/lib/amount";
import { storedDecimalInput, money } from "@/lib/format";
import { cn } from "cn";
import { InventoryPicker } from "@/features/inventory/components/inventory-picker";
import { discountQuery } from "@/features/invoices/lib/discount";
import type { DiscountInput } from "@/features/invoices/lib/discount";
import { lookupError, lookupValue, problemMessage } from "@/lib/lookups";
import { CountryFeature, type Lookup } from "@/types/shared";
import { NativeSelect, NativeSelectOption } from "@/components/ui/native-select";
import { useAccess } from "@/features/navigation/lib/shell-props";
import { VatTreatment, type DocumentLine } from "@/types/documents";

export type LineDefaults = Pick<DocumentLine, "unit_name" | "vat_rate">;

const emptyLine = ({ unit_name, vat_rate }: LineDefaults): DocumentLine => ({
  name: "",
  quantity: "1",
  unit_name,
  unit_price: "0",
  vat_rate,
});

export function AmountInput({
  value,
  onChange,
  className,
  ...props
}: { value: string; onChange: (value: string) => void } & Omit<
  React.ComponentProps<typeof Input>,
  "value" | "onChange"
>) {
  const [text, setText] = useState<string | null>(null);
  const { t } = useTranslation();
  const invalid = !!text?.trim() && !decimalString(text, "");
  useBlockSave(invalid);
  const message = invalid
    ? t("validation.rules.numeric", { attribute: t("validation.attributes.amount") })
    : "";
  return (
    <Input
      {...props}
      aria-invalid={invalid || props["aria-invalid"]}
      ref={(input) => input?.setCustomValidity(message)}
      title={message || undefined}
      inputMode="decimal"
      className={cn("text-right", className)}
      value={text ?? (isZero(value) ? "" : storedDecimalInput(value))}
      onChange={(e) => {
        setText(e.target.value);
        const amount = decimalString(e.target.value, "");
        if (amount || !e.target.value.trim()) onChange(amount || "0");
      }}
      onBlur={() => {
        if (!invalid) setText(null);
      }}
    />
  );
}

function DiscountForm({
  input,
  onInsert,
  onClose,
}: {
  input: DiscountInput;
  onInsert: (lines: DocumentLine[]) => void;
  onClose: () => void;
}) {
  const { t } = useTranslation("invoices");
  const { t: tc } = useTranslation();
  const [percent, setPercent] = useState("10");
  const [error, setError] = useState<string | null>(null);
  const discount = useForm({});
  const pending = discount.processing;
  const insert = () => {
    discount.transform(() => discountQuery(decimalString(percent), input));
    discount.post(window.location.pathname, {
      only: ["discount"],
      async: true,
      preserveUrl: true,
      preserveState: true,
      preserveScroll: true,
      replace: true,
      onSuccess: (page) => {
        const found = page.props.discount as Lookup<DocumentLine[]> | undefined;
        const problem = lookupError(found);
        if (problem) return setError(problemMessage(problem));
        onInsert(lookupValue(found) ?? []);
        onClose();
      },
      onError: onClose,
    });
  };
  return (
    <div className="flex flex-col gap-1">
      <div className="flex items-center gap-2">
        <Input
          inputMode="decimal"
          aria-label={t("lines.discountPercent")}
          aria-invalid={!!error}
          className="w-20 text-right"
          value={percent}
          onChange={(e) => setPercent(e.target.value)}
          onKeyDown={(e) => {
            if (e.key !== "Enter") return;
            e.preventDefault();
            insert();
          }}
        />
        <span className="text-sm text-muted-foreground">%</span>
        <Button type="button" variant="outline" size="sm" disabled={pending} onClick={insert}>
          {t("lines.addDiscount")}
        </Button>
        <Button type="button" variant="ghost" size="sm" onClick={onClose}>
          {tc("actions.cancel")}
        </Button>
      </div>
      {error && <FieldError>{error}</FieldError>}
    </div>
  );
}

function LineField({
  label,
  className,
  children,
}: {
  label: string;
  className: string;
  children: React.ReactNode;
}) {
  return (
    <div className={cn("flex min-w-0 flex-col gap-1", className)}>
      <span aria-hidden className="text-xs font-semibold text-muted-foreground md:hidden">
        {label}
      </span>
      {children}
    </div>
  );
}

export function LinesEditor<T extends { lines: DocumentLine[] }>({
  form,
  vatPayer,
  showVat = vatPayer,
  vatTreatment = false,
  vatCode = false,
  defaults,
  vatRates,
  amounts,
  currency,
  discount,
  inventory = false,
}: {
  form: Pick<InertiaFormProps<T>, "data" | "setData" | "errors">;
  vatPayer: boolean;
  showVat?: boolean;
  vatTreatment?: boolean;
  vatCode?: boolean;
  defaults: LineDefaults;
  vatRates: number[];
  amounts?: string[];
  currency: string;
  discount?: { language: string };
  inventory?: boolean;
}) {
  const { t } = useTranslation("invoices");
  const [drag, setDrag] = useState<number | null>(null);
  const [discounting, setDiscounting] = useState(false);
  const {
    data: { lines },
    setData,
  } = form;
  const errorsByLine = useMemo(() => {
    const grouped: Record<number, Record<string, string>> = {};
    for (const [field, message] of Object.entries(form.errors as Record<string, string>)) {
      const [group, index, key] = field.split(".");
      if (group === "lines" && index && key) (grouped[Number(index)] ??= {})[key] = message;
    }
    return grouped;
  }, [form.errors]);
  const editor = useRef<HTMLDivElement>(null);
  useEffect(() => {
    if (Object.keys(errorsByLine).length) {
      editor.current?.querySelector<HTMLElement>('[aria-invalid="true"]')?.focus();
    }
  }, [errorsByLine]);
  const unit_name = defaults.unit_name;
  const vat_rate = vatPayer ? defaults.vat_rate : "0";
  const blank = useCallback(() => emptyLine({ unit_name, vat_rate }), [unit_name, vat_rate]);
  const change = useCallback(
    (edit: (lines: DocumentLine[]) => DocumentLine[]) => {
      setData((prev) => ({ ...prev, lines: edit(prev.lines) }));
    },
    [setData],
  );
  const cols = showVat
    ? "md:grid-cols-[2rem_4.5rem_4.5rem_1fr_8.5rem_4.5rem_2rem]"
    : "md:grid-cols-[2rem_4.5rem_4.5rem_1fr_8.5rem_2rem]";

  return (
    <div ref={editor} className="flex flex-col gap-2">
      <div className={cn("hidden gap-2 text-sm font-semibold text-muted-foreground md:grid", cols)}>
        <span />
        <span className="pl-1">{t("lines.quantity")}</span>
        <span className="pl-1">{t("lines.unit")}</span>
        <span className="pl-1">{t("lines.description")}</span>
        <span className="pr-1 text-right">{t("lines.unitPrice")}</span>
        {showVat && <span className="pr-1 text-right">{t("lines.vatPercent")}</span>}
        <span />
      </div>
      {lines.map((line, i) => (
        <LineEditor
          key={i}
          index={i}
          line={line}
          cols={cols}
          showVat={showVat}
          vatTreatment={vatTreatment}
          vatCode={vatCode}
          vatRates={vatRates}
          amount={amounts?.[i]}
          currency={currency}
          errors={errorsByLine[i]}
          drag={drag}
          setDrag={setDrag}
          change={change}
          blank={blank}
        />
      ))}
      <div className="mt-2 flex flex-wrap items-center gap-2 md:gap-4 md:pl-10">
        <Button
          type="button"
          variant="outline-primary"
          size="sm"
          onClick={() => change((current) => [...current, blank()])}
        >
          <CirclePlusIcon data-icon="inline-start" />
          {t("lines.add")}
        </Button>
        {discount &&
          (discounting ? (
            <DiscountForm
              input={{ lines, currency, language: discount?.language ?? "" }}
              onInsert={(found) => change((current) => [...current, ...found])}
              onClose={() => setDiscounting(false)}
            />
          ) : (
            <Button type="button" variant="ghost" size="sm" onClick={() => setDiscounting(true)}>
              <PercentIcon data-icon="inline-start" />
              {t("lines.discount")}
            </Button>
          ))}
        {inventory && (
          <InventoryPicker
            currency={currency}
            onPick={(item) => {
              const line: DocumentLine = {
                name: item.name,
                quantity: "1",
                unit_name: item.unit_name ?? defaults.unit_name,
                unit_price: item.unit_price,
                vat_rate: vatPayer ? defaults.vat_rate : "0",
                inventory_item_id: item.id,
              };
              change((current) => {
                const last = current.at(-1);
                const empty = last && !last.name.trim() && isZero(last.unit_price);
                return empty ? [...current.slice(0, -1), line] : [...current, line];
              });
            }}
          />
        )}
      </div>
    </div>
  );
}

function move(lines: DocumentLine[], from: number, to: number) {
  const next = [...lines];
  const [item] = next.splice(from, 1);
  next.splice(to, 0, item!);
  return next;
}

const LineEditor = memo(function LineEditor({
  index: i,
  line,
  cols,
  showVat,
  vatTreatment,
  vatCode,
  vatRates,
  amount,
  currency,
  errors,
  drag,
  setDrag,
  change,
  blank,
}: {
  index: number;
  line: DocumentLine;
  cols: string;
  showVat: boolean;
  vatTreatment: boolean;
  vatCode: boolean;
  vatRates: number[];
  amount?: string;
  currency: string;
  errors?: Record<string, string>;
  drag: number | null;
  setDrag: (index: number | null) => void;
  change: (edit: (lines: DocumentLine[]) => DocumentLine[]) => void;
  blank: () => DocumentLine;
}) {
  const { t } = useTranslation("invoices");
  const { supports } = useAccess();
  const errorID = useId();
  const [target, setTarget] = useState(false);
  const update = (patch: Partial<DocumentLine>) =>
    change((lines) => lines.map((l, j) => (j === i ? { ...l, ...patch } : l)));
  const remove = () =>
    change((lines) => (lines.length === 1 ? [blank()] : lines.filter((_, j) => j !== i)));
  return (
    <div
      role="group"
      aria-label={t("lines.item", { number: i + 1 })}
      className="flex flex-col gap-1 max-md:rounded-xl max-md:border max-md:bg-surface max-md:px-3 max-md:pb-3"
    >
      <div
        className={cn(
          "grid grid-cols-[2.5rem_1fr_1fr_2.5rem] items-start gap-2 max-md:items-center max-md:gap-x-3",
          cols,
          drag === i && "opacity-50",
          target &&
            drag !== null &&
            drag !== i &&
            "relative after:absolute after:inset-x-0 after:h-0.5 after:bg-primary",
          target && drag !== null && drag !== i && (drag < i ? "after:bottom-0" : "after:top-0"),
        )}
        onDragOver={(e) => {
          if (drag === null) return;
          e.preventDefault();
          setTarget(true);
        }}
        onDragLeave={(e) => {
          if (!(e.relatedTarget instanceof Node && e.currentTarget.contains(e.relatedTarget)))
            setTarget(false);
        }}
        onDrop={(e) => {
          if (drag === null) return;
          e.preventDefault();
          setTarget(false);
          setDrag(null);
          if (drag !== i) change((lines) => move(lines, drag, i));
        }}
      >
        <Button
          type="button"
          variant="ghost-muted"
          size="icon"
          draggable
          onDragStart={() => setDrag(i)}
          onDragEnd={() => setDrag(null)}
          className="cursor-grab"
          aria-label={t("lines.move")}
        >
          <GripVerticalIcon className="size-5" />
        </Button>
        <span
          aria-hidden
          className="col-span-2 text-center text-sm font-bold tabular-nums md:hidden"
        >
          {t("lines.item", { number: i + 1 })}
        </span>
        <LineField label={t("lines.quantity")} className="max-md:col-span-2 max-md:row-start-3">
          <AmountInput
            aria-label={t("lines.quantity")}
            aria-invalid={!!errors?.quantity}
            aria-describedby={errors?.quantity ? `${errorID}-quantity` : undefined}
            value={line.quantity}
            onChange={(quantity) => update({ quantity })}
          />
        </LineField>
        <LineField label={t("lines.unitName")} className="max-md:col-span-2 max-md:row-start-3">
          <Input
            aria-label={t("lines.unitName")}
            aria-invalid={!!errors?.unit_name}
            aria-describedby={errors?.unit_name ? `${errorID}-unit_name` : undefined}
            placeholder={t("lines.unitPlaceholder")}
            value={line.unit_name}
            onChange={(e) => update({ unit_name: e.target.value })}
          />
        </LineField>
        <LineField
          label={t("lines.description")}
          className="max-md:col-span-full max-md:row-start-2"
        >
          <InputGroup>
            <InputGroupTextarea
              aria-label={t("lines.description")}
              aria-invalid={!!errors?.name}
              aria-describedby={errors?.name ? `${errorID}-name` : undefined}
              rows={1}
              className="min-h-10"
              value={line.name}
              onChange={(e) => update({ name: e.target.value })}
            />
            {line.inventory_item_id && (
              <InputGroupAddon align="inline-end">
                <BoxIcon aria-label={t("lines.fromInventory")} />
              </InputGroupAddon>
            )}
          </InputGroup>
        </LineField>
        <LineField
          label={t("lines.unitPrice")}
          className={cn(
            "max-md:row-start-4",
            showVat ? "max-md:col-span-2" : "max-md:col-span-full",
          )}
        >
          <AmountInput
            aria-label={t("lines.unitPrice")}
            aria-invalid={!!errors?.unit_price}
            aria-describedby={errors?.unit_price ? `${errorID}-unit_price` : undefined}
            value={line.unit_price}
            onChange={(unit_price) => update({ unit_price })}
          />
        </LineField>
        {showVat && (
          <LineField label={t("lines.vatRate")} className="max-md:col-span-2 max-md:row-start-4">
            <VatRateSelect
              aria-label={t("lines.vatRate")}
              aria-invalid={!!errors?.vat_rate}
              aria-describedby={errors?.vat_rate ? `${errorID}-vat_rate` : undefined}
              rates={vatRates}
              value={line.vat_rate}
              onChange={(vat_rate) =>
                update({ vat_rate, vat_treatment: undefined, outside_vat: undefined })
              }
            />
          </LineField>
        )}
        <div className="flex justify-end max-md:col-start-4 max-md:row-start-1">
          <Button
            type="button"
            variant="ghost-muted"
            size="icon"
            aria-label={t("lines.remove")}
            onClick={remove}
          >
            <CircleXIcon className="size-5" />
          </Button>
        </div>
      </div>
      {(vatCode || line.vat_rc_code) && (
        <div className="flex items-center justify-end gap-2 md:pr-10">
          <Label htmlFor={errorID + "-rc"}>{t("lines.domesticCode")}</Label>
          <Input
            id={errorID + "-rc"}
            className="w-24"
            maxLength={3}
            value={line.vat_rc_code ?? ""}
            onChange={(e) => update({ vat_rc_code: e.target.value || undefined })}
          />
        </div>
      )}
      {showVat && vatTreatment && isZero(line.vat_rate) && (
        <div className="flex justify-end md:pr-10">
          <NativeSelect
            aria-label={t("lines.vatTreatment")}
            value={line.vat_treatment ?? ""}
            onChange={(e) =>
              update({ vat_treatment: (e.target.value || undefined) as VatTreatment | undefined })
            }
          >
            <NativeSelectOption value="">{t("lines.noExemption")}</NativeSelectOption>
            {supports(CountryFeature.VatReportingFields) && (
              <NativeSelectOption value={VatTreatment.ExemptWithoutDeduction}>
                {t("lines.exemptWithoutDeduction")}
              </NativeSelectOption>
            )}
            <NativeSelectOption value={VatTreatment.IntraCommunity}>
              {t("lines.intraCommunity")}
            </NativeSelectOption>
            <NativeSelectOption value={VatTreatment.Export}>
              {t("lines.exportGoods")}
            </NativeSelectOption>
          </NativeSelect>
        </div>
      )}
      {amount !== undefined && !isZero(amount) && (
        <div className="text-right text-sm font-bold tabular-nums max-md:mt-2 max-md:border-t max-md:border-dashed max-md:pt-2 md:pr-10">
          {money(amount, currency)}
        </div>
      )}
      {errors &&
        Object.entries(errors).map(([field, message]) => (
          <FieldError key={field} id={`${errorID}-${field}`} className="md:ml-10">
            {message}
          </FieldError>
        ))}
    </div>
  );
});
