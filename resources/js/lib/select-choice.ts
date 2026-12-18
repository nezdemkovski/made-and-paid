export const SelectChoice = {
  Custom: "custom",
} as const;
export type SelectChoice = (typeof SelectChoice)[keyof typeof SelectChoice];
