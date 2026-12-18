export const ExpenseSubmitNext = {
  Detail: "detail",
  Another: "another",
  Payment: "payment",
} as const;
export type ExpenseSubmitNext = (typeof ExpenseSubmitNext)[keyof typeof ExpenseSubmitNext];
