import type { ComponentProps } from "react";
import { NativeSelect, NativeSelectOption } from "@/components/ui/native-select";
import { countryName } from "@/lib/format";

type Props = ComponentProps<typeof NativeSelect> & { countries: string[] };

export function CountrySelect({ countries, children, ...props }: Props) {
  const options = countries.map((code) => ({ code, name: countryName(code) }));
  options.sort((a, b) => a.name.localeCompare(b.name));
  return (
    <NativeSelect {...props}>
      {children}
      {options.map(({ code, name }) => (
        <NativeSelectOption key={code} value={code}>
          {name}
        </NativeSelectOption>
      ))}
    </NativeSelect>
  );
}
