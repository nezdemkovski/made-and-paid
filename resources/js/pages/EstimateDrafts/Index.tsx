import { DraftsPage } from "@/features/drafts/components/drafts-page";
import { DraftKind } from "@/types/drafts";
import type { Drafts } from "@/types/drafts";

export default function Index({ drafts }: { drafts: Drafts }) {
  return <DraftsPage kind={DraftKind.Estimate} drafts={drafts} />;
}
