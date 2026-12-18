import { ArrowDownRightIcon, ArrowUpRightIcon } from "@/components/icons";
import { useTranslation } from "react-i18next";

import { number } from "@/lib/format";
import { cn } from "cn";

export function Yoy({ value, invert = false }: { value: string | null; invert?: boolean }) {
  const { t } = useTranslation("reports");
  if (value === null) return <span className="text-xs text-muted-foreground">–</span>;
  const zero = Number(value) === 0;
  const up = !zero && !value.startsWith("-");
  const good = invert ? !up : up;
  const Icon = up ? ArrowUpRightIcon : ArrowDownRightIcon;
  return (
    <span
      className={cn(
        "inline-flex items-center gap-0.5 text-xs tabular-nums",
        zero ? "text-muted-foreground" : good ? "text-primary" : "text-destructive",
      )}
      title={t("yoyHint")}
    >
      {!zero && <Icon className="size-3" aria-hidden />}
      {`${up ? "+" : ""}${number(value, 1)} %`}
    </span>
  );
}
