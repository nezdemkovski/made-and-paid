import { SupplyNote } from "@/types/vat";

export const supplyNoteText = {
  [SupplyNote.None]: null,
  [SupplyNote.ReverseCharge]: { title: "vat.reverseChargeLong", detail: "vat.reverseChargeIssued" },
  [SupplyNote.ExemptExportGoods]: {
    title: "vat.exemptExportGoods",
    detail: "vat.exemptExportGoodsIssued",
  },
  [SupplyNote.ExemptMixedGoods]: {
    title: "vat.exemptMixedGoods",
    detail: "vat.exemptMixedGoodsIssued",
  },
  [SupplyNote.ExemptEuGoods]: { title: "vat.exemptEuGoods", detail: "vat.exemptEuGoodsIssued" },
  [SupplyNote.Triangulation]: { title: "vat.triangulation", detail: "vat.reverseChargeIssued" },
} as const;
