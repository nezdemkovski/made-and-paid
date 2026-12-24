import { sameAmount } from "@/lib/amount";
import { Input } from "@/components/ui/input";
import { NativeSelect, NativeSelectOption } from "@/components/ui/native-select";

const rateOptions = (rates: number[], current: string) => {
  const options = rates.map(String);
  const selected = options.find((r) => sameAmount(r, current));
  return { options: selected ? options : [...options, current], selected: selected ?? current };
};

export function VatRateSelect({
  rates,
  value,
  onChange,
  className = "w-full",
  ...props
}: {
  rates: number[];
  value: string;
  onChange: (value: string) => void;
  id?: string;
  className?: string;
  "aria-label"?: string;
  "aria-invalid"?: boolean;
  "aria-describedby"?: string;
}) {
  if (!rates.some((rate) => rate > 0))
    return (
      <Input
        className={className}
        type="number"
        step="any"
        min={0}
        max={100}
        required
        value={value}
        onChange={(e) => onChange(e.target.value)}
        {...props}
      />
    );
  const { options, selected } = rateOptions(rates, value);
  return (
    <NativeSelect
      className={className}
      required
      value={selected}
      onChange={(e) => onChange(e.target.value)}
      {...props}
    >
      {options.map((r) => (
        <NativeSelectOption key={r} value={r}>
          {r} %
        </NativeSelectOption>
      ))}
    </NativeSelect>
  );
}
