import { useTranslation } from "react-i18next";

import { ButtonAnchor } from "@/components/common/button-link";
import { Alert, AlertDescription } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";

export function SaveIssue({
  errors,
  retry,
  conflict,
}: {
  errors: object;
  retry?: () => void;
  conflict?: string;
}) {
  const { t } = useTranslation("common");
  const stale = conflict || "edit_version" in errors;
  if (!stale && !retry) return null;
  return (
    <Alert variant="destructive">
      <AlertDescription>{t(stale ? "errors.STALE_EDIT" : "autosaveFailed")}</AlertDescription>
      <div>
        {stale ? (
          <ButtonAnchor
            href={conflict ?? window.location.href}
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
