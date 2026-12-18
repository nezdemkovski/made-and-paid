import { memo } from "react";

import { NativeSelectOption } from "@/components/ui/native-select";

export const CurrencyOptions = memo(function CurrencyOptions({
  currencies,
  except = [],
}: {
  currencies: string[];
  except?: string[];
}) {
  return currencies
    .filter((c) => !except.includes(c))
    .map((c) => (
      <NativeSelectOption key={c} value={c}>
        {c}
      </NativeSelectOption>
    ));
});
