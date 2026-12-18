import { t } from "@/i18n";
import { monthName } from "@/lib/format";

export const bucketLabel = (key: string, full = false) => {
  const quarter = /^(\d{4})-Q(\d)$/.exec(key);
  if (quarter) {
    return full
      ? t("reports:bucket.quarter", { q: quarter[2], year: quarter[1] })
      : t("reports:bucket.quarterShort", { q: quarter[2] });
  }
  if (/^\d{4}-\d{2}$/.test(key)) {
    const month = Number(key.slice(5, 7));
    return full ? `${monthName(month)} ${key.slice(0, 4)}` : monthName(month, "short");
  }
  return key;
};

export const bucketTitle = (key: string) =>
  /^\d{4}-\d{2}$/.test(key) ? monthName(Number(key.slice(5, 7))) : bucketLabel(key);
