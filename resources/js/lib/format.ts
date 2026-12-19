import { CountryCode } from "@/types/countries";
import { DocumentLanguage } from "@/types/documents";
import { currentLanguage, intlLocale, Language, Locale, t } from "@/i18n";

const cache = new Map<string, unknown>();
const cached = <T>(key: string, make: () => T): T => {
  const full = `${intlLocale()}|${key}`;
  let value = cache.get(full) as T | undefined;
  if (value === undefined) {
    value = make();
    cache.set(full, value);
  }
  return value;
};

const currencyDigits = JSON.parse(
  document.getElementById("currency-digits")!.textContent!,
) as Record<string, number>;

export const currencyPrecision = (currency: string) => currencyDigits[currency] ?? 2;

export const money = (
  amount: number | string,
  currency: string,
  { locale = intlLocale(), maximumFractionDigits = currencyPrecision(currency) } = {},
) => {
  const f = cached(
    `money:${currency}:${maximumFractionDigits}:${locale}`,
    () =>
      new Intl.NumberFormat(locale, {
        style: "currency",
        currency,
        minimumFractionDigits: currencyPrecision(currency),
        maximumFractionDigits,
      }),
  );
  return f.format(amount as Intl.StringNumericLiteral);
};

export const currencySymbol = (currency: string) =>
  cached(
    `symbol:${currency}`,
    () =>
      new Intl.NumberFormat(intlLocale(), { style: "currency", currency })
        .formatToParts(0)
        .find((p) => p.type === "currency")?.value ?? currency,
  );

export const number = (n: number | string, digits = 2, locale = intlLocale()) =>
  cached(
    `number:${digits}:${locale}`,
    () => new Intl.NumberFormat(locale, { maximumFractionDigits: digits }),
  ).format(n as Intl.StringNumericLiteral);

export const decimalInput = (n: string, digits = 6, minimum = 0) =>
  cached(
    `decimalInput:${digits}:${minimum}`,
    () =>
      new Intl.NumberFormat(intlLocale(), {
        minimumFractionDigits: minimum,
        maximumFractionDigits: digits,
        useGrouping: false,
      }),
  ).format(n as Intl.StringNumericLiteral);

export const storedDecimalInput = (n: string) => {
  const kept = Math.min(n.split(".")[1]?.length ?? 0, 20);
  return decimalInput(n, Math.max(kept, 6), kept);
};

const parts = (d: string) => d.slice(0, 10).split("-");

export const date = (d: string | null | undefined, locale = intlLocale()) => {
  if (!d) return "";
  const [y, m, day] = parts(d);
  if (locale === Locale.English) {
    return cached(
      "date",
      () =>
        new Intl.DateTimeFormat(Locale.English, {
          day: "numeric",
          month: "short",
          year: "numeric",
          timeZone: "UTC",
        }),
    ).format(new Date(Date.UTC(Number(y), Number(m) - 1, Number(day))));
  }
  if (locale === Locale.Czech) return `${day}. ${m}. ${y}`;
  return `${day}.${m}.${y}`;
};

export const shortDate = (d: string | null | undefined) => {
  if (!d) return "";
  const [y, m, day] = parts(d);
  switch (currentLanguage()) {
    case Language.English:
      return `${day}/${m}/${y!.slice(2)}`;
    case Language.Czech:
      return `${day}. ${m}. ${y!.slice(2)}`;
    default:
      return `${day}.${m}.${y!.slice(2)}`;
  }
};

const pad = (n: number) => String(n).padStart(2, "0");

export const isoDay = (d: Date) =>
  `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`;

export const parseIsoDay = (iso: string | null | undefined) => {
  const [y, m, d] = (iso ?? "").split("-").map(Number);
  return y && m && d ? new Date(y, m - 1, d) : undefined;
};

const clockParts = (iso: string, timeZone?: string) => {
  const clock = cached(
    `clock:${timeZone}`,
    () =>
      new Intl.DateTimeFormat(Locale.English, {
        timeZone,
        year: "numeric",
        month: "2-digit",
        day: "2-digit",
        hour: "2-digit",
        minute: "2-digit",
        hourCycle: "h23",
      }),
  );
  const fields = Object.fromEntries(
    clock.formatToParts(new Date(iso)).map(({ type, value }) => [type, value]),
  );
  return {
    day: `${fields.year}-${fields.month}-${fields.day}`,
    time: `${fields.hour}:${fields.minute}`,
  };
};

export const zonedDay = (iso: string, timeZone?: string) => clockParts(iso, timeZone).day;

export const dateTime = (iso: string, timeZone?: string) => {
  const { day, time } = clockParts(iso, timeZone);
  return { date: date(day), time };
};

export const relativeDateTime = (iso: string, today: string, timeZone?: string) => {
  const { day, time } = clockParts(iso, timeZone);
  const label =
    day === today
      ? t("common:relative.today")
      : day === addDays(today, -1)
        ? t("common:relative.yesterday")
        : date(day);
  return { date: label, time };
};

export const addDays = (d: string, days: number) => {
  const [y, m, day] = d.split("-").map(Number);
  return new Date(Date.UTC(y!, m! - 1, day! + days)).toISOString().slice(0, 10);
};

const capitalize = (s: string) => s.charAt(0).toLocaleUpperCase(intlLocale()) + s.slice(1);

export const monthName = (month: number, style: "long" | "short" = "long") =>
  capitalize(
    cached(
      `month:${style}`,
      () => new Intl.DateTimeFormat(intlLocale(), { month: style, timeZone: "UTC" }),
    ).format(new Date(Date.UTC(2026, month - 1, 1))),
  );

export const countryName = (code: string | null | undefined, locale = intlLocale()) => {
  if (!code) return "";
  try {
    return (
      cached(`region:${locale}`, () => new Intl.DisplayNames(locale, { type: "region" })).of(
        code,
      ) ?? code
    );
  } catch {
    return code;
  }
};

export const languageName = (code: string) => {
  const iso = code === DocumentLanguage.Cz ? "cs" : code;
  try {
    const names = cached(
      "language",
      () => new Intl.DisplayNames(intlLocale(), { type: "language" }),
    );
    return capitalize(names.of(iso) ?? code);
  } catch {
    return code;
  }
};

export const fileSize = (bytes: number) => {
  if (bytes < 1024) return `${bytes} B`;
  if (bytes < 1024 * 1024) return `${number(bytes / 1024, 0)} kB`;
  return `${number(bytes / (1024 * 1024), 1)} MB`;
};

export const zipCode = (zip: string | null | undefined, country?: string | null) => {
  if (!zip) return "";
  const digits = zip.replace(/\s/g, "");
  return (country === CountryCode.Czechia || country === CountryCode.Slovakia) &&
    /^\d{5}$/.test(digits)
    ? `${digits.slice(0, 3)} ${digits.slice(3)}`
    : zip;
};

export const mapUrl = (s: {
  street?: string | null;
  city?: string | null;
  zip?: string | null;
  country?: string | null;
}) => {
  const q = [s.street, [s.zip?.replace(/\s/g, ""), s.city].filter(Boolean).join(" "), s.country]
    .filter(Boolean)
    .join(", ");
  return `https://www.google.com/maps?q=${encodeURIComponent(q)}`;
};
