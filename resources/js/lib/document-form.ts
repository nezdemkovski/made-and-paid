import { useEffect, useEffectEvent, useRef, useState } from "react";
import type { InertiaFormProps } from "@inertiajs/react";

import { lookupValue, reloadLookup } from "@/lib/lookups";
import type { ExchangeRateLookup } from "@/types/documents";
import type { Lookup } from "@/types/shared";

export function useRevealOnError(
  fields: readonly string[],
  errors: Record<string, string>,
  initial = false,
) {
  const hasError = () => fields.some((key) => key in errors);
  const [open, setOpen] = useState(() => initial || hasError());
  const [seen, setSeen] = useState(errors);
  if (seen !== errors) {
    setSeen(errors);
    if (hasError()) setOpen(true);
  }
  return [open, setOpen] as const;
}

type Priced = {
  currency: string;
  exchange_rate: string;
  issued_on?: string;
  taxable_fulfillment_due?: string | null;
};

export const emptyRate = (rate: string) => !rate.trim() || /^0+([.,]0*)?$/.test(rate.trim());

export function useExchangeRate<T extends Priced>(
  form: InertiaFormProps<T>,
  localCurrency: string,
  rateDate?: string,
) {
  const [loaded, setLoaded] = useState(0);
  const automatic = useRef<{ currency: string; rate: string } | null>(null);
  const { currency } = form.data;
  const day = rateDate || form.data.taxable_fulfillment_due || form.data.issued_on;
  const request = useEffectEvent((selected: string, on: string) => {
    const canReplace = () => {
      const current = form.data.exchange_rate;
      return (
        emptyRate(current) ||
        (automatic.current?.currency === selected && automatic.current.rate === current)
      );
    };
    if (!canReplace()) return;
    if (automatic.current?.currency === selected) {
      const previous = automatic.current.rate;
      form.setData((prev) =>
        prev.currency === selected && prev.exchange_rate === previous
          ? { ...prev, exchange_rate: "" }
          : prev,
      );
      automatic.current = null;
      setLoaded((n) => n + 1);
    }
    let current = true;
    reloadLookup("exchangeRate", { rate_currency: selected, rate_date: on }, (props) => {
      if (!current) return;
      const rate = lookupValue(props.exchangeRate as Lookup<ExchangeRateLookup> | undefined);
      if (!rate?.rate) return;
      if (!canReplace()) return;
      const exchange_rate = rate.rate;
      automatic.current = { currency: selected, rate: exchange_rate };
      form.setData((prev) =>
        prev.currency === selected && emptyRate(prev.exchange_rate)
          ? { ...prev, exchange_rate }
          : prev,
      );
      setLoaded((n) => n + 1);
    });
    return () => {
      current = false;
    };
  });
  useEffect(() => {
    if (day && currency !== localCurrency) return request(currency, day);
  }, [currency, day, localCurrency]);
  return loaded;
}
