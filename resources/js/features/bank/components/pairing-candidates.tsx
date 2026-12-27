import { usePaymentReference } from "@/features/payments/lib/use-payment-reference";
import { useState } from "react";
import { useForm } from "@inertiajs/react";
import { SearchIcon } from "@/components/icons";
import { useTranslation } from "react-i18next";

import { Input } from "@/components/ui/input";
import { FormRow } from "@/components/common/form-row";
import { FieldError } from "@/components/ui/field";
import { useLocalCurrency } from "@/features/navigation/lib/shell-props";
import { decimalString } from "@/lib/amount";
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
  const localCurrency = useLocalCurrency(m.currency);
  const { t: payment } = useTranslation("invoices");
  const pairing = useForm({ local_amount: "" });
  const candidates = useCandidates<Lookup<PairingCandidate[]>>(q, 200);
  const problem = lookupError(candidates);
  const data = lookupValue(candidates);
  const pair = (c: PairingCandidate) => {
    pairing.transform(({ local_amount }) => ({
      ...(c.type === PaymentDocumentType.Invoice ? { invoice_id: c.id } : { expense_id: c.id }),
      ...(local_amount ? { local_amount: decimalString(local_amount, local_amount) } : {}),
    }));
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
      {m.currency !== localCurrency && (
        <FormRow
          htmlFor="pairing-local-amount"
          label={payment("payment.localAmount", { currency: localCurrency })}
        >
          <Input
            id="pairing-local-amount"
            inputMode="decimal"
            placeholder={payment("payment.automaticRate")}
            value={pairing.data.local_amount}
            aria-invalid={!!pairing.errors.local_amount}
            onChange={(e) => pairing.setData("local_amount", e.target.value)}
          />
          {pairing.errors.local_amount && <FieldError>{pairing.errors.local_amount}</FieldError>}
        </FormRow>
      )}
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
