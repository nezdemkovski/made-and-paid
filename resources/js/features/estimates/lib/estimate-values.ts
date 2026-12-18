import { previewQuery } from "@/features/documents/lib/preview";
import type { EstimateValues } from "@/types/estimates";

export const toEstimateInput = ({ attachments, ...v }: EstimateValues, draft = false) => ({
  ...v,
  attachment_ids: attachments.map((f) => f.id),
  draft,
  number: v.number?.trim() || null,
  order_number: v.order_number ?? "",
  note: v.note ?? "",
  footer_note: v.footer_note ?? "",
});

export const estimatePreviewQuery = (v: EstimateValues) => previewQuery(toEstimateInput(v, true));
