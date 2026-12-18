import { ToggleGroup, ToggleGroupItem } from "@/components/ui/toggle-group";
import { cn } from "cn";

export function Segmented<T extends string>({
  value,
  onChange,
  options,
  size,
  equalWidth,
  className,
  ...aria
}: {
  value: T;
  onChange: (value: T) => void;
  options: readonly { value: T; label: React.ReactNode; disabled?: boolean }[];
  size?: "sm" | "default";
  equalWidth?: boolean;
  className?: string;
  "aria-label"?: string;
}) {
  return (
    <div
      className={cn(
        "flex w-fit min-w-0 max-w-full rounded-xl border border-border bg-wash p-0.5",
        equalWidth && "@container w-full",
        className,
      )}
    >
      <ToggleGroup
        value={[value]}
        onValueChange={(v) => v[0] && onChange(v[0] as T)}
        spacing={0.5}
        variant="segment"
        size={size}
        className={cn(
          "min-w-0 flex-1 *:min-w-0 *:flex-auto",
          equalWidth && "grid auto-cols-fr @xs:grid-flow-col",
        )}
        {...aria}
      >
        {options.map((o) => (
          <ToggleGroupItem key={o.value} value={o.value} disabled={o.disabled}>
            {o.label}
          </ToggleGroupItem>
        ))}
      </ToggleGroup>
    </div>
  );
}
