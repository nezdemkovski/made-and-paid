import { useTranslation } from "react-i18next";

import { ButtonLink } from "@/components/common/button-link";
import { StampIcon, TriangleAlertIcon } from "@/components/icons";
import { Alert, AlertAction, AlertDescription, AlertTitle } from "@/components/ui/alert";
import { useTaxNumberDue, useTaxNumberDueIssue } from "@/features/settings/lib/tax-number-due";

export function TaxNumberDue({ className }: { className?: string }) {
  const { t } = useTranslation("settings");
  const { due, context, canFix } = useTaxNumberDue();
  if (!due) return null;
  return (
    <div className={className}>
      <Alert>
        <StampIcon />
        <AlertTitle>{t("billing.taxNumberDueTitle", { context })}</AlertTitle>
        <AlertDescription>
          {canFix
            ? t("billing.taxNumberDue", { context })
            : t("billing.taxNumberDueAsk", { context })}
        </AlertDescription>
        {canFix && (
          <AlertAction placement="trailing">
            <ButtonLink variant="secondary" size="sm" href="/settings/company">
              {t("billing.taxNumberDueAction")}
            </ButtonLink>
          </AlertAction>
        )}
      </Alert>
    </div>
  );
}

export function TaxNumberDueIssue({ className }: { className?: string }) {
  const warning = useTaxNumberDueIssue();
  if (!warning) return null;
  return (
    <Alert className={className}>
      <TriangleAlertIcon />
      <AlertDescription>{warning}</AlertDescription>
    </Alert>
  );
}
