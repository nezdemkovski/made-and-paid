import { CountryFeature } from "@/types/shared";
import { useAccess } from "@/features/navigation/lib/shell-props";
import { useTranslation } from "react-i18next";
import { Button } from "@/components/ui/button";
import { useLookupResult } from "@/lib/lookups";

interface Details {
  name?: string;
  number: string;
  iban: string;
  swift_bic: string;
  valid: boolean;
}

export function BankSuggestion({
  number,
  iban = false,
  apply,
}: {
  number: string | null;
  iban?: boolean;
  apply: (values: { iban: string; swift_bic: string }, name?: string) => void;
}) {
  const { t } = useTranslation("common");
  const account = useAccess().supports(
    iban ? CountryFeature.IBANBankLookup : CountryFeature.DomesticBankLookup,
  )
    ? (number?.trim() ?? "")
    : "";
  const details = useLookupResult<Details | null>(
    "bankDetails",
    account ? { domestic_account: account } : null,
    300,
  );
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
        className="h-auto min-h-10 max-w-full text-left whitespace-normal wrap-anywhere"
        onClick={() => apply({ iban: details.iban, swift_bic: details.swift_bic }, details.name)}
      >
        {details.name && `${details.name} · ${details.swift_bic} · `}
        {details.swift_bic ? t("bankSuggestion.fill") : t("bankSuggestion.iban")}
      </Button>
    </div>
  );
}
