import { saveAttachment } from "@/lib/save-attachment";
import { languageHeader, t } from "@/i18n";
import { dismissToast, notifyError, notifyLoading } from "@/lib/notify";

export type Refusal = { format: string; codes: string[]; context?: string };

type Problem = { code?: string; faults?: string[]; message?: string; context?: string };

const inFlight = new Set<string>();

export async function downloadExport(url: string, format: string): Promise<Refusal | null> {
  if (inFlight.has(url)) return null;
  inFlight.add(url);
  const preparing = notifyLoading(t("invoices:eInvoice.preparing", { format }));
  try {
    const res = await fetch(url, {
      headers: { Accept: "application/json", ...languageHeader() },
      credentials: "same-origin",
    });
    if (res.ok) {
      await saveAttachment(res, "invoice");
      return null;
    }
    const body = (await res.json().catch(() => null)) as Problem | null;
    if (body?.code === "DOCUMENT_INVALID") {
      return { format, codes: body.faults ?? ["DOCUMENT_INVALID"], context: body.context };
    }
    notifyError((body?.code && body.message) || t("errors.generic"));
  } catch {
    notifyError(t("errors.generic"));
  } finally {
    dismissToast(preparing);
    inFlight.delete(url);
  }
  return null;
}
