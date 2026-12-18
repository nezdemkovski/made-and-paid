import { ShortcutScope } from "@/components/common/shortcut-scope";
import { useState } from "react";
import type { ReactNode } from "react";
import { createPortal } from "react-dom";
import { useTranslation } from "react-i18next";
import { PrinterIcon, XIcon } from "@/components/icons";

import { Alert, AlertDescription } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";

export function PrintPage({
  locale,
  controls,
  children,
  onClose,
}: {
  locale: string;
  controls?: ReactNode;
  children: ReactNode;
  onClose: () => void;
}) {
  const { t } = useTranslation("printouts");
  const [hidden, setHidden] = useState(false);
  return createPortal(
    <div
      data-printout
      role="dialog"
      aria-modal="true"
      className="fixed inset-0 z-50 min-h-screen overflow-auto bg-white text-black"
    >
      <ShortcutScope />
      {hidden ? (
        <Button
          variant="link-muted"
          size="xs"
          className="fixed top-2 right-2 print:hidden"
          onClick={() => setHidden(false)}
        >
          {t("show")}
        </Button>
      ) : (
        <div className="mx-auto flex max-w-a4 flex-col gap-3 p-4 print:hidden">
          <div className="flex flex-wrap items-center gap-3">
            <Button variant="secondary" onClick={() => window.print()}>
              <PrinterIcon data-icon="inline-start" />
              {t("print")}
            </Button>
            <Button variant="outline" onClick={() => setHidden(true)}>
              {t("hide")}
            </Button>
            <Button variant="link" onClick={onClose}>
              <XIcon /> {t("closePreview")}
            </Button>
            {controls}
          </div>
          <Alert>
            <AlertDescription>
              {t("notice")} {t("printerHint")}
            </AlertDescription>
          </Alert>
        </div>
      )}
      <div
        className="mx-auto max-w-a4 p-a4-margin text-sm leading-snug outline-none print:p-0"
        lang={locale}
        contentEditable
        suppressContentEditableWarning
      >
        {children}
      </div>
    </div>,
    document.body,
  );
}
