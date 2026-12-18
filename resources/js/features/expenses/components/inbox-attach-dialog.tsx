import { useState } from "react";
import { Link, useForm } from "@inertiajs/react";
import { SearchIcon } from "@/components/icons";
import { useTranslation } from "react-i18next";

import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { InputGroup, InputGroupAddon, InputGroupInput } from "@/components/ui/input-group";
import { useCandidates } from "@/lib/lookups";
import { date, fileSize, money } from "@/lib/format";
import type { ExpenseView } from "@/types/expenses";
import type { InboxFile } from "@/types/inbox";

export function InboxAttachDialog({ file, onClose }: { file: InboxFile; onClose: () => void }) {
  const { t } = useTranslation("expenses");
  const [q, setQ] = useState("");
  const attaching = useForm({});
  const term = q.trim();
  const found = useCandidates<ExpenseView[]>(term || null, 300);
  const attach = (expense: ExpenseView) => {
    attaching.transform(() => ({ expense_id: expense.id }));
    attaching.post(`/inbox/files/${file.id}/attachment`, { onSuccess: onClose });
  };
  return (
    <Dialog open onOpenChange={(open) => !open && onClose()}>
      <DialogContent className="sm:max-w-xl">
        <DialogHeader>
          <DialogTitle>{t("inbox.attachTitle")}</DialogTitle>
          <DialogDescription>
            {file.name} · {fileSize(file.size)} · {date(file.created_at.slice(0, 10))}
          </DialogDescription>
        </DialogHeader>
        <div className="flex flex-col gap-2">
          <p className="font-medium">{t("inbox.attachFind")}</p>
          <InputGroup>
            <InputGroupAddon>
              <SearchIcon />
            </InputGroupAddon>
            <InputGroupInput
              type="search"
              autoFocus
              aria-label={t("inbox.attachFind")}
              value={q}
              onChange={(e) => setQ(e.target.value)}
            />
          </InputGroup>
          <p className="text-sm text-muted-foreground">{t("inbox.attachHint")}</p>
        </div>
        {found && found.length === 0 && (
          <div role="alert" className="flex flex-col gap-1">
            <p className="font-medium">{t("inbox.attachNothing")}</p>
            <p className="text-sm">
              {t("inbox.attachHint")}{" "}
              <Link href={`/expenses/create?inbox_file_id=${file.id}`} prefetch={false}>
                {t("inbox.attachCreate")}
              </Link>
            </p>
          </div>
        )}
        {!!found?.length && (
          <ul className="max-h-80 divide-y overflow-y-auto border-y">
            {found.map((e) => (
              <li key={e.id} className="flex items-center gap-3 py-2">
                <div className="min-w-0 flex-1">
                  <div className="truncate">
                    {t("detail.title", { number: e.number ?? "" })} · {e.supplier_name}
                  </div>
                  <div className="text-sm text-muted-foreground">
                    {date(e.issued_on)} · {money(e.total, e.currency)}
                  </div>
                </div>
                <Button
                  size="sm"
                  variant="outline"
                  disabled={attaching.processing}
                  onClick={() => attach(e)}
                >
                  {t("inbox.attachTo")}
                </Button>
              </li>
            ))}
          </ul>
        )}
      </DialogContent>
    </Dialog>
  );
}
