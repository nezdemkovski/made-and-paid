export const Activity = { Tasks: "/todos", Events: "/events" } as const;
export type Activity = (typeof Activity)[keyof typeof Activity];
