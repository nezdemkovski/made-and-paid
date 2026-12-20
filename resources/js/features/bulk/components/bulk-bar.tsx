import { Fragment, useState } from "react";
import type { ReactNode } from "react";
import {
  BellIcon,
  CircleCheckIcon,
  DownloadIcon,
  EllipsisIcon,
  LockIcon,
  LockOpenIcon,
  PrinterIcon,
  SendIcon,
  TagIcon,
  Trash2Icon,
  XIcon,
} from "@/components/icons";
import { useTranslation } from "react-i18next";

import { useConfirm } from "@/components/common/confirm";
import { FormRow } from "@/components/common/form-row";
import { inner } from "@/components/layout/page";
import { Alert, AlertDescription } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Checkbox } from "@/components/ui/checkbox";
import {
  Dialog,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import { FieldGroup } from "@/components/ui/field";
import { TagPicker } from "@/features/tags/components/tag-picker";
import { cn } from "cn";
import { DateInput } from "@/components/common/date-input";
import { BulkActionKey } from "@/features/bulk/lib/bulk-actions";
import type { PayOptions, TagOptions } from "@/features/bulk/lib/bulk-actions";
import type { TagRef } from "@/types/tags";
import { useToday } from "@/features/navigation/lib/shell-props";
import { TaxNumberDueIssue } from "@/features/settings/components/tax-number-due";

const BULK_ICONS: Record<BulkActionKey, ReactNode> = {
  [BulkActionKey.Remind]: <BellIcon />,
  [BulkActionKey.Send]: <SendIcon />,
  [BulkActionKey.Pay]: <CircleCheckIcon />,
  [BulkActionKey.Print]: <PrinterIcon />,
  [BulkActionKey.Tags]: <TagIcon />,
  [BulkActionKey.Export]: <DownloadIcon />,
  [BulkActionKey.Lock]: <LockIcon />,
  [BulkActionKey.Unlock]: <LockOpenIcon />,
  [BulkActionKey.Delete]: <Trash2Icon />,
};

type BulkDialog = typeof BulkActionKey.Pay | typeof BulkActionKey.Tags;

export function BulkBar({
  count,
  total,
  actions,
  pending,
  onSelectAll,
  onClear,
  onAction,
  extra,
  tags,
  floating,
  menuActions = [],
  amount,
  taxNumberWarning,
}: {
  tags: TagRef[];
  count: number;
  total: number;
  actions: BulkActionKey[];
  pending: boolean;
  onSelectAll: () => void;
  onClear: () => void;
  onAction: (action: BulkActionKey, opts?: PayOptions | TagOptions) => void;
  extra?: ReactNode;
  floating?: boolean;
  menuActions?: BulkActionKey[];
  amount?: string;
  taxNumberWarning?: boolean;
}) {
  const { t } = useTranslation("bulk");
  const [confirm, confirmDialog] = useConfirm();
  const [dialog, setDialog] = useState<BulkDialog | null>(null);
  const run = (a: BulkActionKey) => {
    if (a === BulkActionKey.Pay || a === BulkActionKey.Tags) return setDialog(a);
    if (
      a === BulkActionKey.Send ||
      a === BulkActionKey.Remind ||
      a === BulkActionKey.Delete ||
      a === BulkActionKey.Lock ||
      a === BulkActionKey.Unlock
    ) {
      return confirm({
        title: t(`confirm.${a}`),
        description:
          a === BulkActionKey.Lock || a === BulkActionKey.Unlock
            ? undefined
            : t(`confirm.${a}Text`),
        confirm: t(`actions.${a}`),
        destructive: a === BulkActionKey.Delete,
        onConfirm: () => onAction(a),
      });
    }
    onAction(a);
  };
  const dialogs = (
    <>
      {confirmDialog}
      <PayDialog
        open={dialog === BulkActionKey.Pay}
        taxNumberWarning={taxNumberWarning}
        onClose={() => setDialog(null)}
        onSubmit={(o) => {
          setDialog(null);
          onAction(BulkActionKey.Pay, o);
        }}
      />
      <TagsDialog
        tags={tags}
        open={dialog === BulkActionKey.Tags}
        onClose={() => setDialog(null)}
        onSubmit={(o) => {
          setDialog(null);
          onAction(BulkActionKey.Tags, o);
        }}
      />
    </>
  );
  if (floating) {
    return (
      <div
        role="toolbar"
        aria-label={t("selected", { count })}
        className="pointer-events-none fixed inset-x-0 bottom-3 z-40 flex justify-center px-2 lg:bottom-6 lg:px-5 desk:left-62 2xl:left-68"
      >
        {dialogs}
        <div className="pointer-events-auto flex w-full max-w-lg flex-col gap-1.5 rounded-2xl border border-paper/30 bg-ink px-2 py-2 text-sm text-paper shadow-dialog lg:w-auto lg:max-w-full lg:flex-row lg:flex-wrap lg:items-center lg:justify-center lg:gap-2">
          <div className="flex items-center gap-2 pl-2">
            <div className="mr-auto flex min-w-0 flex-col lg:flex-row lg:items-center lg:gap-3">
              <span className="font-bold text-secondary">{t("floating.selected", { count })}</span>
              {amount && (
                <span className="text-xs font-semibold tabular-nums wrap-anywhere lg:text-sm">
                  {amount}
                </span>
              )}
            </div>
            {count < total && (
              <Button variant="inverse" size="sm" onClick={onSelectAll}>
                {t("selectAll", { count: total })}
              </Button>
            )}
            <div className="lg:hidden">
              <Button variant="inverse" size="icon" aria-label={t("clear")} onClick={onClear}>
                <XIcon />
              </Button>
            </div>
          </div>
          <div className="flex items-center justify-between border-t border-paper/20 pt-1.5 lg:border-t-0 lg:border-l lg:pt-0 lg:pl-2">
            {actions.map((a) => (
              <Button
                key={a}
                variant="inverse"
                size="bulk"
                disabled={pending}
                onClick={() => run(a)}
              >
                {BULK_ICONS[a]}
                {t(`floating.actions.${a}`, { defaultValue: t(`actions.${a}`) })}
              </Button>
            ))}
            {menuActions.length > 0 && (
              <DropdownMenu>
                <DropdownMenuTrigger
                  render={<Button variant="inverse" size="bulk" aria-label={t("floating.more")} />}
                >
                  <EllipsisIcon />
                  <span className="lg:hidden">{t("floating.shortMore")}</span>
                </DropdownMenuTrigger>
                <DropdownMenuContent side="top" align="end" sideOffset={10} className="w-48">
                  {menuActions.map((a) => (
                    <Fragment key={a}>
                      {a === BulkActionKey.Delete && <DropdownMenuSeparator />}
                      <DropdownMenuItem
                        variant={a === BulkActionKey.Delete ? "destructive" : "default"}
                        disabled={pending}
                        onClick={() => run(a)}
                      >
                        {BULK_ICONS[a]}
                        {t(`actions.${a}`)}
                      </DropdownMenuItem>
                    </Fragment>
                  ))}
                </DropdownMenuContent>
              </DropdownMenu>
            )}
          </div>
          <div className="hidden border-l border-paper/20 pl-1 lg:flex">
            <Button variant="inverse" size="icon-lg" aria-label={t("clear")} onClick={onClear}>
              <XIcon />
            </Button>
          </div>
        </div>
      </div>
    );
  }
  return (
    <div
      className={cn(
        inner,
        "sticky top-15 z-10 desk:top-0 flex flex-wrap items-center gap-2 border-y bg-card py-2 text-sm",
      )}
      role="toolbar"
      aria-label={t("selected", { count })}
    >
      {dialogs}
      <span className="font-medium">{t("selected", { count })}</span>
      {count < total && (
        <Button variant="link" size="sm" onClick={onSelectAll}>
          {t("selectAll", { count: total })}
        </Button>
      )}
      <Button variant="link-muted" size="sm" onClick={onClear}>
        {t("clear")}
      </Button>
      <span className="flex-1" />
      {actions.map((a) => (
        <Button key={a} variant="outline" size="sm" disabled={pending} onClick={() => run(a)}>
          {t(`actions.${a}`)}
        </Button>
      ))}
      {extra}
    </div>
  );
}

function PayDialog({
  open,
  taxNumberWarning,
  onClose,
  onSubmit,
}: {
  open: boolean;
  taxNumberWarning?: boolean;
  onClose: () => void;
  onSubmit: (o: PayOptions) => void;
}) {
  const today = useToday();
  const { t } = useTranslation("bulk");
  const [paidOn, setPaidOn] = useState(today);
  const [onDue, setOnDue] = useState(false);
  return (
    <Dialog open={open} onOpenChange={(o) => !o && onClose()}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>{t("pay.title")}</DialogTitle>
        </DialogHeader>
        <form
          className="contents"
          onSubmit={(event) => {
            event.preventDefault();
            onSubmit(onDue ? { pay_on_due_date: true } : { paid_on: paidOn });
          }}
        >
          <FieldGroup className="gap-4">
            <FormRow label={t("pay.paidOn")} htmlFor="bulkPaidOn">
              <DateInput
                id="bulkPaidOn"
                required
                validate
                className="w-44"
                disabled={onDue}
                value={paidOn}
                onChange={(e) => setPaidOn(e.target.value)}
              />
            </FormRow>
            <FormRow label={t("pay.onDueDate")} htmlFor="bulkOnDue">
              <Checkbox id="bulkOnDue" checked={onDue} onCheckedChange={(c) => setOnDue(!!c)} />
            </FormRow>
            <Alert>
              <AlertDescription>{t("pay.tip")}</AlertDescription>
            </Alert>
            {taxNumberWarning && <TaxNumberDueIssue />}
          </FieldGroup>
          <DialogFooter>
            <Button type="submit" variant="secondary">
              {t("pay.submit")}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  );
}

function TagsDialog({
  tags,
  open,
  onClose,
  onSubmit,
}: {
  tags: TagRef[];
  open: boolean;
  onClose: () => void;
  onSubmit: (o: TagOptions) => void;
}) {
  const { t } = useTranslation("bulk");
  const [add, setAdd] = useState<string[]>([]);
  const [remove, setRemove] = useState<string[]>([]);
  return (
    <Dialog open={open} onOpenChange={(o) => !o && onClose()}>
      <DialogContent className="sm:max-w-xl">
        <DialogHeader>
          <DialogTitle>{t("tagsDialog.title")}</DialogTitle>
        </DialogHeader>
        <FieldGroup className="gap-4">
          <FormRow label={t("tagsDialog.add")}>
            <TagPicker all={tags} value={add} onChange={setAdd} alwaysOpen />
          </FormRow>
          <FormRow label={t("tagsDialog.remove")}>
            <TagPicker all={tags} value={remove} onChange={setRemove} alwaysOpen />
          </FormRow>
        </FieldGroup>
        <DialogFooter>
          <Button
            variant="secondary"
            disabled={!add.length && !remove.length}
            onClick={() => onSubmit({ add_tags: add, remove_tags: remove })}
          >
            {t("tagsDialog.submit")}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
