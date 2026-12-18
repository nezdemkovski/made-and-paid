export const FilterMode = {
  Single: "single",
  Multiple: "multiple",
  Radio: "radio",
} as const;
export type FilterMode = (typeof FilterMode)[keyof typeof FilterMode];
