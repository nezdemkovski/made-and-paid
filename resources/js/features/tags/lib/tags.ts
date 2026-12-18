export const NEW_TAG_COLOR = "#B6BFC5";

export const TagList = {
  Invoices: "/invoices",
  Estimates: "/estimates",
  Expenses: "/expenses",
} as const;
export type TagList = (typeof TagList)[keyof typeof TagList];

export const tagListUrl = (list: TagList, tagId: number) => `${list}?tag_id=${tagId}`;

function linearChannel(byte: number) {
  const c = byte / 255;
  return c <= 0.04045 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4;
}

export const textOn = (hex: string) => {
  const n = Number.parseInt(hex.replace("#", ""), 16);
  const luminance =
    0.2126 * linearChannel((n >> 16) & 255) +
    0.7152 * linearChannel((n >> 8) & 255) +
    0.0722 * linearChannel(n & 255);
  const contrastWithWhite = 1.05 / (luminance + 0.05);
  return contrastWithWhite >= 4.5 ? "var(--white)" : "var(--black)";
};

export const withTyped = (value: string[], typed: string) => {
  const has = (name: string) => value.some((v) => v.toLowerCase() === name.toLowerCase());
  const names = typed
    .split(",")
    .map((n) => n.trim())
    .filter((n, i, all) => n && !has(n) && all.indexOf(n) === i);
  return [...value, ...names];
};
