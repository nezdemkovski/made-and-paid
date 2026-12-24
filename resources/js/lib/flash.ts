import { VisitMethod } from "@/types/shared";
import { http, router } from "@inertiajs/react";

import { languageSettled, t } from "@/i18n";
import { notify, notifyError } from "@/lib/notify";
import { rememberProblem } from "@/lib/validation";
import type { FlashData } from "@/types/flash";

const inlineRecipientErrors = new Set(["EMAIL_REQUIRED", "EMAIL_INVALID", "EMAIL_TOO_MANY"]);

export const showFlash = ({ toast, error }: FlashData) => {
  if (toast) {
    void languageSettled().then(() =>
      notify(t(`toast.${toast.code}`, { ...toast.params, defaultValue: toast.code }), toast.id),
    );
  }
  if (error) {
    rememberProblem(error.code, error.message);
    if (inlineRecipientErrors.has(error.code)) return;
    notifyError(
      t(`errors.${error.code}`, { context: error.context, defaultValue: error.message }),
      `${error.code}:${error.message}`,
    );
  }
};

export function listenForFlash() {
  const writes = new Map<string, PromiseWithResolvers<void>>();
  router.on("start", ({ detail: { visit } }) => {
    if (visit.method !== VisitMethod.Get) writes.set(visit.id, Promise.withResolvers());
  });
  router.on("finish", ({ detail: { visit } }) => {
    writes.get(visit.id)?.resolve();
    writes.delete(visit.id);
  });
  http.onRequest(async (config) => {
    if (
      writes.size &&
      config.method === VisitMethod.Get &&
      config.headers?.["X-Inertia-Partial-Component"]
    ) {
      await Promise.all([...writes.values()].map((write) => write.promise));
    }
    return config;
  });
  router.on("flash", (event) => showFlash(event.detail.flash));
  router.on("httpException", (event) => {
    const { status, data } = event.detail.response;
    if (status === 409 && typeof data === "object" && data?.code === "ACCOUNT_CHANGED") {
      event.preventDefault();
      notifyError(t("errors.ACCOUNT_CHANGED"), "ACCOUNT_CHANGED");
    }
  });
}
