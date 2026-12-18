export const ContentWidth = {
  Page: "page",
  Full: "full",
} as const;
export type ContentWidth = (typeof ContentWidth)[keyof typeof ContentWidth];
