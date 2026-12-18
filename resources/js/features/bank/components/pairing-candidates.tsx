import { usePaymentReference } from "@/features/payments/lib/use-payment-reference";
import { useState } from "react";
import { useForm } from "@inertiajs/react";
import { SearchIcon } from "@/components/icons";
import { useTranslation } from "react-i18next";

import { Cat } from "@/components/layout/cats";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { InputGroup, InputGroupAddon, InputGroupInput } from "@/components/ui/input-group";
import { Spinner } from "@/components/ui/spinner";
import { lookupError, lookupValue, problemMessage, useCandidates } from "@/lib/lookups";
import { date, money } from "@/lib/format";
import type { Movement, PairingCandidate } from "@/types/bank";
import type { Lookup } from "@/types/shared";
import { PaymentDocumentType } from "@/types/bank";

export function PairingCandidates({ movement: m }: { movement: Movement }) {
  const reference = usePaymentReference();
  const { t } = useTranslation("bank");
  const [q, setQ] = useState("");
  const pairing = useForm({});
  const candidates = useCandidates<Lookup<PairingCandidate[]>>(q, 200);
  const problem = lookupError(candidates);
  const data = lookupValue(candidates);
  const pair = (c: PairingCandidate) => {
    pairing.transform(() =>
      c.type === PaymentDocumentType.Invoice ? { invoice_id: c.id } : { expense_id: c.id },
    );
    pairing.post(`/bank/movements/${m.id}/pairing`, { preserveScroll: true });
  };
  return (
    <section className="flex flex-col gap-4">
      <h2 className="text-xl">
        {t("unpaired.dialogTitle", { amount: money(m.amount, m.currency) })}
      </h2>
      <p className="text-sm text-muted-foreground">
        {date(m.paid_on)} · {m.counterparty ?? "—"}
        {m.payment_reference && ` · ${reference.short} ${m.payment_reference}`}
      </p>
      <InputGroup>
        <InputGroupAddon>
          <SearchIcon />
        </InputGroupAddon>
        <InputGroupInput
          type="search"
          aria-label={t(reference.automatic ? "unpaired.search" : "reference.search")}
          placeholder={t(reference.automatic ? "unpaired.search" : "reference.search")}
          value={q}
          onChange={(e) => setQ(e.target.value)}
        />
      </InputGroup>
      {problem ? (
        <p role="alert" className="py-4 text-destructive">
          {problemMessage(problem)}
        </p>
      ) : !data ? (
        <Spinner />
      ) : data.length === 0 ? (
        <div className="flex flex-col items-center gap-3 py-4 text-center text-muted-foreground sm:flex-row sm:text-left">
          {!q.trim() && (
            <img src={Cat.Pairing} alt="" draggable={false} className="cat-spot w-36 shrink-0" />
          )}
          <p>{t("unpaired.noCandidates")}</p>
        </div>
      ) : (
        <ul className="max-h-96 overflow-y-auto border-y">
          {data.map((c) => (
            <li
              key={`${c.type}-${c.id}`}
              className="flex flex-wrap items-center gap-3 border-b py-2 last:border-b-0"
            >
              <div className="min-w-0 flex-1">
                <div>
                  {c.number} <span className="text-muted-foreground">· {c.counterparty}</span>
                </div>
                <div className="text-sm text-muted-foreground">
                  {c.payment_reference && `${reference.short} ${c.payment_reference} · `}
                  {date(c.due_on)} ·{" "}
                  {t("unpaired.remaining", { amount: money(c.remaining, c.currency) })}
                </div>
              </div>
              {c.exact && (
                <Badge>{t(reference.automatic ? "unpaired.exact" : "reference.exact")}</Badge>
              )}
              <Button
                size="sm"
                variant="outline"
                aria-label={`${t("unpaired.choose")} ${c.number}`}
                disabled={pairing.processing}
                onClick={() => pair(c)}
              >
                {t("unpaired.choose")}
              </Button>
            </li>
          ))}
        </ul>
      )}
    </section>
  );
}
