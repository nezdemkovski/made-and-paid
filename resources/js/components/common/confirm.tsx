import { CircleHelpIcon, TriangleAlertIcon } from "@/components/icons";
import { createContext, useContext, useState } from "react";
import type { ReactNode } from "react";
import { useTranslation } from "react-i18next";

import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogMedia,
  AlertDialogTitle,
} from "@/components/ui/alert-dialog";

export type Confirmation = {
  title: string;
  description?: ReactNode;
  confirm?: string;
  destructive?: boolean;
  verifyPassword?: boolean;
  onConfirm: () => void | Promise<unknown>;
};

export const ConfirmationContext = createContext<((question: Confirmation) => void) | null>(null);

export function useConfirm() {
  const { t } = useTranslation();
  const inline = useContext(ConfirmationContext);
  const [req, setReq] = useState<Confirmation | null>(null);
  const [open, setOpen] = useState(false);
  if (inline) return [inline, null] as const;
  const ask = (question: Confirmation) => {
    setReq(question);
    setOpen(true);
  };
  const dialog = (
    <AlertDialog
      open={open}
      onOpenChange={setOpen}
      onOpenChangeComplete={(next) => {
        if (!next) setReq(null);
      }}
    >
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogMedia>
            {req?.destructive ? <TriangleAlertIcon data-warning /> : <CircleHelpIcon />}
          </AlertDialogMedia>
          <AlertDialogTitle>{req?.title}</AlertDialogTitle>
          {req?.description && <AlertDialogDescription>{req.description}</AlertDialogDescription>}
        </AlertDialogHeader>
        <AlertDialogFooter>
          <AlertDialogCancel>{t("actions.cancel")}</AlertDialogCancel>
          <AlertDialogAction
            variant={req?.destructive ? "destructive" : "default"}
            onClick={async () => {
              await req?.onConfirm();
              setOpen(false);
            }}
          >
            {req?.confirm ?? t("actions.confirm")}
          </AlertDialogAction>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  );
  return [ask, dialog] as const;
}
