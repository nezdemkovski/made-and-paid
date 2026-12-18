import { DraftKind } from "@/types/drafts";
import type { DocumentLine } from "@/types/documents";

export const worthSaving = (v: { contact_id: number | null; lines: DocumentLine[] }) =>
  v.contact_id !== null || v.lines.some((l) => l.name.trim() !== "");

export const draftPath = (kind: DraftKind) =>
  kind === DraftKind.Estimate ? "estimates" : "invoices";
