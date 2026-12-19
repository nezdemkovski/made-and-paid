export const InboxFileStatus = {
  New: "new",
  InProgress: "in_progress",
} as const;
export type InboxFileStatus = (typeof InboxFileStatus)[keyof typeof InboxFileStatus];

export interface InboxFile {
  id: number;
  name: string;
  mime_type: string;
  size: number;
  status: InboxFileStatus;
  structured: boolean;
  note: string | null;
  created_at: string;
}

export interface InboxLimits {
  max_files: number;
  remaining_files: number;
  max_file_bytes: number;
}
