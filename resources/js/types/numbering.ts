import type { NumberSeriesType } from "@/types/documents";

export interface SeriesView {
  id: number;
  type: NumberSeriesType;
  format: string;
  is_default: boolean;
  next: string;
  first: string;
  second: string;
  last: string;
}

export const FormatProblem = {
  Token: "token",
  Literal: "literal",
  Sequence: "sequence",
} as const;
export type FormatProblem = (typeof FormatProblem)[keyof typeof FormatProblem];

export interface FormatPreview {
  problem: FormatProblem | null;
  examples: string[];
}
