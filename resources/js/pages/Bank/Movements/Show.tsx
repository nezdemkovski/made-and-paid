import { FormMethod } from "@/types/shared";
import { router } from "@inertiajs/react";
import { CheckIcon } from "@/components/icons";
import { useTranslation } from "react-i18next";

import { useConfirm } from "@/components/common/confirm";
import { inner, PageHeader, Panel } from "@/components/layout/page";
import { Button } from "@/components/ui/button";
import { MovementForm } from "@/features/bank/components/movement-form";
import { MovementTable } from "@/features/bank/components/movement-table";
import { PairingCandidates } from "@/features/bank/components/pairing-candidates";
import { cn } from "cn";
import type { Movement } from "@/types/bank";
import { MovementOrigin } from "@/types/bank";
import { BankAccountKind } from "@/types/bank";

interface Props {
  movement: Movement;
}

export default function Show({ movement: m }: Props) {
  const { t } = useTranslation("bank");
  const { t: tt } = useTranslation("todos");
  const [confirm, dialog] = useConfirm();
  const path = `/bank/movements/${m.id}`;
  return (
    <>
      {dialog}
      <Panel>
        <PageHeader title={t("movement.editTitle", { account: m.bank_account_name })} />
        {m.origin === MovementOrigin.Manual ? (
          <MovementForm
            account={m}
            initial={m}
            action={{ url: path, method: FormMethod.Put }}
            submitLabel={t("movement.update")}
            extra={
              <Button
                type="button"
                variant="link-destructive"
                onClick={() =>
                  confirm({
                    title: t("movement.confirmDelete"),
                    destructive: true,
                    onConfirm: () => router.delete(path),
                  })
                }
              >
                {t("movement.delete")}
              </Button>
            }
          />
        ) : (
          <>
            <div className={cn(inner, "py-6")}>
              <MovementTable movements={[m]} showVs={m.kind === BankAccountKind.Bank} />
            </div>
            {m.unpaired ? (
              <div className={cn(inner, "flex flex-col gap-4 border-t py-6")}>
                <PairingCandidates key={m.id} movement={m} />
                <div>
                  <Button
                    variant="outline"
                    size="sm"
                    onClick={() => router.post(`${path}/dismissal`, {}, { preserveScroll: true })}
                  >
                    <CheckIcon data-icon="inline-start" />
                    {tt("complete")}
                  </Button>
                </div>
              </div>
            ) : (
              <p className={cn(inner, "pb-8 text-muted-foreground")}>{t("movement.manualOnly")}</p>
            )}
          </>
        )}
      </Panel>
    </>
  );
}
