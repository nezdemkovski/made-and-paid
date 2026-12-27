export interface DraftRow {
  id: number;
  contact_id: number | null;
  contact_name: string | null;
  description: string | null;
  saved_at: string;
  autosaved: boolean;
}

export const DraftKind = { Invoice: "invoice", Estimate: "estimate" } as const;
export type DraftKind = (typeof DraftKind)[keyof typeof DraftKind];

export type RecentDraft = DraftRow & { kind: DraftKind; expires_at?: string };
export interface Drafts {
  manual: DraftRow[];
  autosaved: DraftRow[];
}

export interface Conflict {
  message: string;
  latest: string;
}
