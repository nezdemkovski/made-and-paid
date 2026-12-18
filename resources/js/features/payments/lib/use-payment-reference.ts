import { CountryFeature } from "@/types/shared";
import { useTranslation } from "react-i18next";
import { useAccess } from "@/features/navigation/lib/shell-props";

export function usePaymentReference() {
  const { t } = useTranslation("bank");
  const automatic = useAccess().supports(CountryFeature.AutomaticPaymentReference);
  return {
    automatic,
    label: t(automatic ? "movement.paymentReference" : "reference.label"),
    short: t(automatic ? "columns.vs" : "reference.short"),
  };
}
