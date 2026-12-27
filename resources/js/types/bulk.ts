export const BulkAction = {
  Send: "send",
  Remind: "remind",
  Pay: "pay",
  Lock: "lock",
  Unlock: "unlock",
  Delete: "delete",
  Tags: "tags",
} as const;
export type BulkAction = (typeof BulkAction)[keyof typeof BulkAction];

export interface BulkSkip {
  id: number;
  number: string | null;
  reason: string;
  message: string;
}

export interface BulkResult {
  done: number[];
  skipped: BulkSkip[];
}
