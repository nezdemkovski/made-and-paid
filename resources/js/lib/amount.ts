export const decimalString = (text: string, fallback = text.trim() || "0") => {
  const s = text.replace(/\s/g, "").replace(",", ".").replace(/\.$/, "");
  return /^-?\d+(\.\d+)?$/.test(s) ? s : fallback;
};

const canonicalAmount = (text: string) =>
  decimalString(text, "")
    .replace(/^(-?)0+(?=\d)/, "$1")
    .replace(/(\.\d*?)0+$/, "$1")
    .replace(/\.$/, "");

export const sameAmount = (left: string, right: string) =>
  canonicalAmount(left) === canonicalAmount(right);

export const isZero = (amount: string) => /^-?0*(\.0*)?$/.test(amount.trim());

export const isPositive = (amount: string) => {
  const value = canonicalAmount(amount);
  return value !== "" && !value.startsWith("-") && value !== "0";
};
