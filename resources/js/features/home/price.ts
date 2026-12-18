import { currentLanguage, intlLocale, Language } from "@/i18n";

const crownsPerEuro = 25;

const local = () => currentLanguage() === Language.Czech;

export const localAmount = (euros: number) => (local() ? euros * crownsPerEuro : euros);

export function price(euros: number) {
  return new Intl.NumberFormat(intlLocale(), {
    style: "currency",
    currency: local() ? "CZK" : "EUR",
    maximumFractionDigits: 0,
  }).format(localAmount(euros));
}

export const currencySign = () => (local() ? "Kč" : "€");
