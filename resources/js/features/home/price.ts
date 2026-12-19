import { intlLocale, t } from "@/i18n";

const sampleFormat = (maximumFractionDigits?: number) =>
  new Intl.NumberFormat(intlLocale(), {
    style: "currency",
    currency: t("home:prices.currency"),
    maximumFractionDigits,
  });

export const localAmount = (euros: number) => euros * Number(t("home:prices.perEuro"));

export const price = (euros: number) => sampleFormat(0).format(localAmount(euros));

export const currencySign = () =>
  sampleFormat()
    .formatToParts(0)
    .find((part) => part.type === "currency")?.value;
