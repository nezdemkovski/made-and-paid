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

export const coversAmount = (amount: string, remaining: string) => {
  const paid = canonicalAmount(amount);
  const due = canonicalAmount(remaining);
  if (!paid || !due || paid.startsWith("-") !== due.startsWith("-")) return false;
  const [pw, pf = ""] = paid.split(".");
  const [dw, df = ""] = due.split(".");
  const scale = Math.max(pf.length, df.length);
  const x = pw + pf.padEnd(scale, "0");
  const y = dw + df.padEnd(scale, "0");
  return x.length !== y.length ? x.length > y.length : x >= y;
};
