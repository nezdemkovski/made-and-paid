import { useTranslation } from "react-i18next";

import { ButtonAnchor } from "@/components/common/button-link";
import { Alert, AlertDescription } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import type { Conflict } from "@/types/drafts";

export function SaveIssue({
  errors,
  retry,
  conflict,
}: {
  errors: object;
  retry?: () => void;
  conflict?: Conflict;
}) {
  const { t } = useTranslation("common");
  const stale = conflict?.message ?? ("edit_version" in errors && String(errors.edit_version));
  if (!stale && !retry) return null;
  return (
    <Alert variant="destructive">
      <AlertDescription>{stale || t("autosaveFailed")}</AlertDescription>
      <div>
        {stale ? (
          <ButtonAnchor
            href={conflict?.latest ?? window.location.href}
            target="_blank"
            rel="noopener"
            variant="outline"
            size="sm"
          >
            {t("openLatest")}
          </ButtonAnchor>
        ) : (
          <Button type="button" onClick={retry} variant="outline" size="sm">
            {t("actions.retry")}
          </Button>
        )}
      </div>
    </Alert>
  );
}
