import { CountryFeature } from "@/types/shared";
import { useAccess } from "@/features/navigation/lib/shell-props";
import { usePage } from "@inertiajs/react";
import { useTranslation } from "react-i18next";
import { Button } from "@/components/ui/button";
import { useLookup } from "@/lib/lookups";

interface Details {
  number: string;
  iban: string;
  swift_bic: string;
  valid: boolean;
}

export function BankSuggestion({
  number,
  apply,
}: {
  number: string | null;
  apply: (values: { iban: string; swift_bic: string }) => void;
}) {
  const { t } = useTranslation("common");
  const account = useAccess().supports(CountryFeature.DomesticBankLookup)
    ? (number?.trim() ?? "")
    : "";
  useLookup("bankDetails", /\/\d{4}$/.test(account) ? { domestic_account: account } : null);
  const details = usePage().props.bankDetails as Details | null | undefined;
  if (!account || !details || details.number !== account) return null;
  return (
    <div className="flex flex-wrap items-center gap-2">
      {!details.valid && (
        <span role="status" className="text-sm text-destructive">
          {t("bankSuggestion.invalid")}
        </span>
      )}
      <Button
        type="button"
        variant="link"
        onClick={() => apply({ iban: details.iban, swift_bic: details.swift_bic })}
      >
        {details.swift_bic ? t("bankSuggestion.fill") : t("bankSuggestion.iban")}
      </Button>
    </div>
  );
}
