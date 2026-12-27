import type { StatementPreview } from "@/types/bank";
import type { BulkResult } from "@/types/bulk";
import type { Attachment } from "@/types/documents";
import type { Export } from "@/types/exports";
import type { ContactImportError, ImportError } from "@/types/imports";
import type { InventoryRemoved } from "@/types/inventory";
import type { SentInvitation } from "@/types/members";
import type { TransferLinks } from "@/types/ownership";
import type { Problem } from "@/types/shared";

export interface Toast {
  id?: string;
  code: string;
  params?: Record<string, unknown>;
}

export interface IssuedAPIToken {
  name: string;
  token: string;
}

export type UploadedFile = Attachment & { structured: boolean };

export interface FlashData {
  toast?: Toast;
  error?: Problem;
  draftId?: number;
  savedFlowId?: number;
  bulkResult?: BulkResult;
  createdExport?: Export;
  contactImportErrors?: ContactImportError[];
  createdContactId?: number;
  createdSettingId?: number;
  importErrors?: ImportError[];
  removed?: InventoryRemoved;
  invitation?: SentInvitation;
  issuedAPIToken?: IssuedAPIToken;
  ownershipTransferEmailed?: boolean;
  ownershipTransferLinks?: TransferLinks;
  recoveryCodes?: string[];
  statementPreview?: StatementPreview;
  uploadedFile?: UploadedFile;
}
