import { FilePenLineIcon } from "@/components/icons";
import { Link } from "@inertiajs/react";
import { useTranslation } from "react-i18next";

export function DraftsLink({ href, count }: { href: string; count?: number }) {
  const { t } = useTranslation("invoices");
  return (
    <Link
      href={href}
      className="flex items-center gap-1.5 text-sm text-muted-foreground hover:text-foreground"
    >
      <FilePenLineIcon className="size-4" />
      <span className="max-sm:sr-only">{t("newActions.drafts")}</span>
      {count !== undefined && (
        <span className="h-5 min-w-5 rounded-full bg-foreground/[0.085] px-1.5 text-center text-xs leading-5 tabular-nums">
          {count}
        </span>
      )}
    </Link>
  );
}
