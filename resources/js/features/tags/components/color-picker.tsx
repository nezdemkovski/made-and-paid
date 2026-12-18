import { CheckIcon } from "@/components/icons";
import { useTranslation } from "react-i18next";

import { RadioGroup } from "@/components/ui/radio-group";
import { RadioGroupSwatch } from "@/components/ui/radio-group-swatch";
import { textOn } from "@/features/tags/lib/tags";

export function ColorPicker({
  colors,
  value,
  onChange,
}: {
  colors: string[];
  value: string;
  onChange: (c: string) => void;
}) {
  const { t } = useTranslation("tags");
  return (
    <RadioGroup
      aria-label={t("settings.color")}
      value={value}
      onValueChange={(c) => onChange(c as string)}
      className="grid max-w-fit grid-cols-6 gap-1.5 min-[350px]:grid-cols-8"
    >
      {colors.map((color) => (
        <RadioGroupSwatch
          key={color}
          value={color}
          color={color}
          textColor={textOn(color)}
          aria-label={t("settings.colorOption", { color })}
        >
          {value === color && <CheckIcon />}
        </RadioGroupSwatch>
      ))}
    </RadioGroup>
  );
}
