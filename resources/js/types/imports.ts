export const CsvSeparator = {
  Comma: "comma",
  Semicolon: "semicolon",
} as const;
export type CsvSeparator = (typeof CsvSeparator)[keyof typeof CsvSeparator];

export interface ImportError {
  row: number;
  field: string;
  code: string;
}
