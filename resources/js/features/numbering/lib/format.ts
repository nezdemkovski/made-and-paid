export const NumberYear = {
  Full: "yyyy",
  Short: "yy",
  None: "none",
} as const;
export type NumberYear = (typeof NumberYear)[keyof typeof NumberYear];
export const NumberPosition = {
  Start: "start",
  End: "end",
} as const;
export type NumberPosition = (typeof NumberPosition)[keyof typeof NumberPosition];

export type SimpleFormat = {
  year: NumberYear;
  month: boolean;
  position: NumberPosition;
  digits: number;
  separator: "-" | "";
  prefix: string;
};

export const DIGIT_OPTIONS = [2, 3, 4, 5, 6] as const;

export const LITERAL = /^[-0-9A-Z]*$/;

export const buildFormat = (f: SimpleFormat) => {
  const year = f.year === NumberYear.None ? null : `#${f.year}#`;
  const month = f.month ? "#mm#" : null;
  const seq = `#${"d".repeat(f.digits)}#`;
  const parts = f.position === NumberPosition.End ? [year, month, seq] : [seq, year, month];
  return f.prefix + parts.filter(Boolean).join(f.separator);
};

export const parseSimple = (format: string): SimpleFormat | null => {
  let best: SimpleFormat | null = null;
  for (const year of ["yyyy", "yy", "none"] as const)
    for (const month of [true, false])
      for (const position of ["end", "start"] as const)
        for (const digits of DIGIT_OPTIONS)
          for (const separator of ["-", ""] as const) {
            const body = buildFormat({ year, month, position, digits, separator, prefix: "" });
            if (!format.endsWith(body)) continue;
            const prefix = format.slice(0, format.length - body.length);
            if (!LITERAL.test(prefix) || prefix.includes("#")) continue;
            if (!best || prefix.length < best.prefix.length) {
              best = { year, month, position, digits, separator, prefix };
            }
          }
  return best;
};
