import type { ReactNode } from "react";

import { Dialog, DialogContent } from "@/components/ui/dialog";

export function DocumentDialogShell({
  onClose,
  dismissible = true,
  children,
}: {
  onClose: () => void;
  dismissible?: boolean;
  children: ReactNode;
}) {
  return (
    <Dialog open onOpenChange={(open) => !open && dismissible && onClose()}>
      <DialogContent
        showCloseButton={dismissible}
        className="max-h-dialog overflow-y-auto sm:max-w-2xl"
      >
        {children}
      </DialogContent>
    </Dialog>
  );
}
