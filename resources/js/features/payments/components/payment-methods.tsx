import {
  BanknoteIcon,
  BoxIcon,
  CreditCardIcon,
  LandmarkIcon,
  MessageSquareMoreIcon,
} from "@/components/icons";
import { ToggleGroup, ToggleGroupItem } from "@/components/ui/toggle-group";
import { paymentMethodLabel } from "@/lib/labels";
import { PaymentMethod } from "@/types/documents";

const methodIcons = {
  [PaymentMethod.Bank]: LandmarkIcon,
  [PaymentMethod.Card]: CreditCardIcon,
  [PaymentMethod.Cash]: BanknoteIcon,
  [PaymentMethod.Cod]: BoxIcon,
  [PaymentMethod.Custom]: MessageSquareMoreIcon,
};

export function PaymentMethods({
  label,
  methods,
  value,
  onChange,
}: {
  label: string;
  methods: PaymentMethod[];
  value: PaymentMethod;
  onChange: (method: PaymentMethod) => void;
}) {
  return (
    <ToggleGroup
      aria-label={label}
      variant="method"
      value={[value]}
      onValueChange={(selected) => {
        const method = methods.find((entry) => selected.includes(entry));
        if (method) onChange(method);
      }}
    >
      {methods.map((method) => {
        const Icon = methodIcons[method];
        return (
          <ToggleGroupItem key={method} value={method}>
            <Icon className="size-7 transition-transform motion-safe:group-hover/toggle:-rotate-6" />
            {paymentMethodLabel(method)}
          </ToggleGroupItem>
        );
      })}
    </ToggleGroup>
  );
}
