import { CountryFeature } from "@/types/shared";
import { useAccess } from "@/features/navigation/lib/shell-props";
import { useEffect, useState } from "react";
import { useTranslation } from "react-i18next";
import { Button } from "@/components/ui/button";
import { reloadLookup } from "@/lib/lookups";
import { useDebounced } from "@/lib/use-debounced";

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
  const query = useDebounced(account, 300);
  const [result, setResult] = useState<{ account: string; details: Details | null }>();
  useEffect(() => {
    if (!query) return;
    let active = true;
    reloadLookup("bankDetails", { domestic_account: query }, (props) => {
      if (active)
        setResult({ account: query, details: (props.bankDetails as Details | null) ?? null });
    });
    return () => {
      active = false;
    };
  }, [query]);
  const details = result?.account === account ? result.details : null;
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
