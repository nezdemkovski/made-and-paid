import { CountryCode } from "@/types/countries";
import { VatMode } from "@/types/documents";
import { intlLocale, t } from "@/i18n";
import { countryName, languageName } from "@/lib/format";

export const vatIdLabel = (country: string | null | undefined) =>
  t("identifiers.vatId", { context: country ?? "" });

export const vatModeLabel = (
  mode: VatMode,
  country: string | null | undefined,
  smallBusiness: boolean,
) =>
  mode === VatMode.NonVatPayer && smallBusiness
    ? t("smallBusiness", { context: country ?? "" })
    : t(`vatMode.${mode}`);

export const invoiceFormatLabel = (format: string) =>
  t(`invoiceFormat.${format}` as "invoiceFormat.isdoc", { defaultValue: format });

export const statusLabel = (s: string) => t(`status.${s}` as "status.paid");

export const eventLabel = (e: string) => t(`event.${e}` as "event.invoice_created");

export const paymentMethodLabel = (m: string) => t(`paymentMethod.${m}` as "paymentMethod.bank");

export const expenseDocumentTypeOptions = (types: string[]) =>
  types.map((value) => ({
    value,
    label: t(`expenses:documentType.${value}` as "expenses:documentType.invoice"),
  }));

const DUE_PRESETS = ["0", "7", "10", "14", "30"] as const;
export const dueOptions = () => DUE_PRESETS.map((value) => ({ value, label: t(`due.${value}`) }));
export const dueLabel = (days: number) =>
  (DUE_PRESETS as readonly string[]).includes(String(days))
    ? t(`due.${String(days) as (typeof DUE_PRESETS)[number]}`)
    : t("count.days", { count: days });

export const languageOptions = (codes: string[]) =>
  codes.map((value) => ({ value, label: languageName(value) }));

const countryOption = (code: CountryCode) => ({ code, name: countryName(code) });
const countryLists = new Map<string, { code: string; name: string }[]>();
export const countryOptions = (preferred: readonly CountryCode[] = []) => {
  const language = intlLocale();
  const key = [language, ...preferred].join(" ");
  let list = countryLists.get(key);
  if (!list) {
    const rest = Object.values(CountryCode)
      .filter((code) => !preferred.includes(code))
      .map(countryOption);
    list = [
      ...preferred.map(countryOption),
      ...rest.toSorted((a, b) => a.name.localeCompare(b.name, language)),
    ];
    countryLists.set(key, list);
  }
  return list;
};

export { flag } from "@/lib/flag";
