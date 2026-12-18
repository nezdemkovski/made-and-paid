import { t as translate } from "@/i18n";
import { notifyWarning } from "@/lib/notify";

import { BulkAction, type BulkResult } from "@/types/bulk";

export const BulkActionKey = {
  ...BulkAction,
  Print: "print",
  Export: "export",
} as const;
export type BulkActionKey = (typeof BulkActionKey)[keyof typeof BulkActionKey];

export type PayOptions = { paid_on?: string; pay_on_due_date?: boolean };
export type TagOptions = { add_tags: string[]; remove_tags: string[] };

export const reportBulk = (result?: BulkResult) => {
  if (result?.skipped?.length) {
    const list = result.skipped
      .map((s) => {
        const key = `bulk:reason.${s.reason}`;
        const reason = translate(key as "bulk:reason.INVOICE_ALREADY_PAID", {
          defaultValue: translate(`errors.${s.reason}` as "errors.generic", {
            defaultValue: s.reason,
          }),
        });
        return `${s.number ?? `#${s.id}`} ${reason}`;
      })
      .join(", ");
    notifyWarning(translate("bulk:result.skipped", { list }));
  }
};
