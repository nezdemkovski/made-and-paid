import { t } from "@/i18n";
import { problemMessage } from "@/lib/lookups";
import { dismissToast, notifyError, notifyLoading } from "@/lib/notify";

export type Refusal = { format: string; codes: string[]; context?: string };

type Problem = { code?: string; faults?: string[]; message?: string; context?: string };

const inFlight = new Set<string>();

const fileName = (res: Response) =>
  /filename="([^"]+)"/.exec(res.headers.get("Content-Disposition") ?? "")?.[1] ?? "invoice";

async function save(res: Response) {
  const href = URL.createObjectURL(await res.blob());
  const link = document.createElement("a");
  link.href = href;
  link.download = fileName(res);
  document.body.append(link);
  link.click();
  link.remove();
  setTimeout(() => URL.revokeObjectURL(href), 1000);
}

export async function downloadExport(url: string, format: string): Promise<Refusal | null> {
  if (inFlight.has(url)) return null;
  inFlight.add(url);
  const preparing = notifyLoading(t("invoices:eInvoice.preparing", { format }));
  try {
    const res = await fetch(url, {
      headers: { Accept: "application/json" },
      credentials: "same-origin",
    });
    if (res.ok) {
      await save(res);
      return null;
    }
    const body = (await res.json().catch(() => null)) as Problem | null;
    if (body?.code === "DOCUMENT_INVALID") {
      return { format, codes: body.faults ?? ["DOCUMENT_INVALID"], context: body.context };
    }
    notifyError(problemMessage({ code: body?.code ?? "generic", message: body?.message ?? "" }));
  } catch {
    notifyError(t("errors.generic"));
  } finally {
    dismissToast(preparing);
    inFlight.delete(url);
  }
  return null;
}
