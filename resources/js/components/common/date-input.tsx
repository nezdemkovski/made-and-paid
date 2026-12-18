import { useBlockSave } from "@/components/common/editor-guard";
import { useState } from "react";
import { CalendarIcon } from "@/components/icons";
import { useTranslation } from "react-i18next";

import { Calendar } from "@/components/common/calendar";
import {
  InputGroup,
  InputGroupAddon,
  InputGroupButton,
  InputGroupInput,
} from "@/components/ui/input-group";
import { Popover, PopoverContent, PopoverTrigger } from "@/components/ui/popover";
import { isoDay, parseIsoDay } from "@/lib/format";
import { cn } from "cn";

export type DateChange = { target: { value: string } };

const display = (iso: string) => {
  const [y, m, d] = iso.split("-");
  return y && m && d ? `${d}.${m}.${y}` : "";
};

const parse = (text: string): string | null => {
  const s = text.trim();
  if (!s) return "";
  const iso = /^(\d{4})-(\d{1,2})-(\d{1,2})$/.exec(s);
  const cz = /^(\d{1,2})\.\s*(\d{1,2})\.\s*(\d{4})$/.exec(s);
  const [y, m, d] = iso
    ? [iso[1], iso[2], iso[3]].map(Number)
    : cz
      ? [cz[3], cz[2], cz[1]].map(Number)
      : [];
  if (!y || !m || !d) return null;
  const date = new Date(y, m - 1, d);
  return date.getMonth() === m - 1 ? isoDay(date) : null;
};

export function DateInput({
  id,
  value,
  onChange,
  onInvalidChange,
  className,
  disabled,
  required,
  validate,
  min,
  max,
  "aria-label": ariaLabel,
}: {
  id?: string;
  value: string;
  onChange: (change: DateChange) => void;
  onInvalidChange?: (invalid: boolean) => void;
  className?: string;
  disabled?: boolean;
  required?: boolean;
  validate?: boolean;
  min?: string;
  max?: string;
  "aria-label"?: string;
}) {
  const { t } = useTranslation();
  const [text, setText] = useState(display(value));
  const [open, setOpen] = useState(false);
  const [shown, setShown] = useState(value);
  if (shown !== value) {
    setShown(value);
    setText(display(value));
  }
  const keepInvalid = validate || !!onInvalidChange;
  const invalid = keepInvalid && (parse(text) === null || (required && !text.trim()));
  useBlockSave(!!invalid && !disabled);
  const message = invalid
    ? t("validation.rules.date", { attribute: t("validation.attributes.date") })
    : "";
  const commit = (iso: string) => {
    onInvalidChange?.(false);
    if (keepInvalid) setText(display(iso));
    onChange({ target: { value: iso } });
  };
  const selected = parseIsoDay(value);
  return (
    <InputGroup className={cn("w-44", className)} data-disabled={disabled || undefined}>
      <InputGroupInput
        id={id}
        inputMode="numeric"
        placeholder={t("date.placeholder")}
        aria-label={ariaLabel}
        ref={validate ? (input) => input?.setCustomValidity(message) : undefined}
        aria-invalid={keepInvalid ? invalid : undefined}
        disabled={disabled}
        required={required}
        value={text}
        onChange={(e) => {
          setText(e.target.value);
          const iso = parse(e.target.value);
          if (iso !== null && iso !== value) commit(iso);
          else onInvalidChange?.(iso === null);
        }}
        onBlur={() => {
          if (!invalid) setText(display(value));
        }}
      />
      <InputGroupAddon align="inline-end">
        <Popover open={open} onOpenChange={setOpen}>
          <PopoverTrigger
            disabled={disabled}
            onFocus={() => void import("./localized-calendar")}
            onPointerEnter={() => void import("./localized-calendar")}
            render={<InputGroupButton size="icon-xs" aria-label={t("date.pick")} />}
          >
            <CalendarIcon />
          </PopoverTrigger>
          <PopoverContent className="w-auto p-0" align="end">
            <Calendar
              mode="single"
              autoFocus
              selected={selected}
              defaultMonth={selected}
              disabled={[
                ...(min ? [{ before: parseIsoDay(min)! }] : []),
                ...(max ? [{ after: parseIsoDay(max)! }] : []),
              ]}
              onSelect={(d) => {
                if (d) commit(isoDay(d));
                setOpen(false);
              }}
            />
          </PopoverContent>
        </Popover>
      </InputGroupAddon>
    </InputGroup>
  );
}
