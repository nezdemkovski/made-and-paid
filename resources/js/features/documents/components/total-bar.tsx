import type { ReactNode } from "react";
import { useTranslation } from "react-i18next";

import { inner } from "@/components/layout/page";
import { Button } from "@/components/ui/button";
import { money } from "@/lib/format";
import { cn } from "cn";

export function TotalBar({
  retry,
  total,
  currency,
  children,
}: {
  retry?: () => void;
  total: string;
  currency: string;
  children?: ReactNode;
}) {
  const { t } = useTranslation();
  if (retry)
    return (
      <div className={cn(inner, "flex items-center justify-end gap-3 py-5")} role="alert">
        {t("editor.previewFailed")}
        <Button type="button" variant="outline" onClick={retry}>
          {t("actions.retry")}
        </Button>
      </div>
    );
  return (
    <div
      className={cn(
        inner,
        "flex flex-col items-end gap-1 border-t border-dashed border-input bg-wash py-5",
      )}
    >
      {children}
      <div className="ink-line w-fit max-w-full font-heading text-3xl font-extrabold tracking-tight tabular-nums wrap-anywhere">
        {money(total, currency)}
      </div>
    </div>
  );
}
