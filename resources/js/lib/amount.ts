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

const amountParts = (text: string) => {
  const negative = text.startsWith("-");
  const [whole, fraction = ""] = (negative ? text.slice(1) : text).split(".");
  return { negative: negative && /[1-9]/.test(text), whole, fraction };
};

const compareAmounts = (left: string, right: string) => {
  const a = amountParts(left);
  const b = amountParts(right);
  if (a.negative !== b.negative) return a.negative ? -1 : 1;
  const scale = Math.max(a.fraction.length, b.fraction.length);
  const x = a.whole + a.fraction.padEnd(scale, "0");
  const y = b.whole + b.fraction.padEnd(scale, "0");
  const magnitude =
    x.length !== y.length ? Math.sign(x.length - y.length) : x === y ? 0 : x > y ? 1 : -1;
  return a.negative ? -magnitude : magnitude;
};

export const coversAmount = (amount: string, remaining: string) => {
  const paid = canonicalAmount(amount);
  const due = canonicalAmount(remaining);
  if (!paid || !due) return false;
  const order = compareAmounts(paid, due);
  return due.startsWith("-") ? order <= 0 : order >= 0;
};
