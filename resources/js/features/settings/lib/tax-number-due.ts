import { useTranslation } from "react-i18next";

import { useAccess, useShellProps } from "@/features/navigation/lib/shell-props";
import { Section } from "@/types/shared";

export function useTaxNumberDue() {
  const { writes } = useAccess();
  const account = useShellProps().account;
  return {
    due: !!account?.tax_number_due,
    context: account?.tax_number_due_context,
    canFix: writes(Section.Settings),
  };
}

export function useTaxNumberDueIssue() {
  const { t } = useTranslation("settings");
  const { due, context } = useTaxNumberDue();
  return due ? t("billing.taxNumberDueIssue", { context }) : null;
}

export function useTaxNumberDueExport() {
  const { t } = useTranslation("settings");
  const { due, context, canFix } = useTaxNumberDue();
  if (!due) return null;
  return {
    reason: canFix
      ? t("billing.taxNumberDueExport", { context })
      : t("billing.taxNumberDueExportAsk", { context }),
    action: canFix ? t("billing.taxNumberDueAction") : null,
  };
}

export function useEInvoiceAfterIssue() {
  const { t } = useTranslation("invoices");
  const { t: ts } = useTranslation("settings");
  const { due, context, canFix } = useTaxNumberDue();
  if (!due) return { next: t("detail.actions.eInvoiceFromNowOn"), action: null };
  if (!canFix) return { next: t("detail.actions.eInvoiceAddNumberAsk", { context }), action: null };
  return {
    next: t("detail.actions.eInvoiceAddNumber", { context }),
    action: ts("billing.taxNumberDueAction"),
  };
}
