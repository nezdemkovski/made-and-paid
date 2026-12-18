export const HeaderDivider = { None: "none", Mobile: "mobile", Always: "always" } as const;
export type HeaderDivider = (typeof HeaderDivider)[keyof typeof HeaderDivider];
