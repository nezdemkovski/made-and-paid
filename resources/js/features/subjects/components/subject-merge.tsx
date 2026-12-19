import { vatIdLabel } from "@/lib/labels";
import { identityLabel } from "@/lib/identities";
import { Fragment, useLayoutEffect, useRef, useState } from "react";
import { Link, useForm } from "@inertiajs/react";
import { MergeIcon } from "@/components/icons";
import { useTranslation } from "react-i18next";

import { DecisionBar } from "@/components/common/decision-bar";
import { Button } from "@/components/ui/button";
import { Dialog, DialogContent, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { FieldError } from "@/components/ui/field";
import { Spinner } from "@/components/ui/spinner";
import { countryName } from "@/lib/format";
import type { ContactDetailProps } from "@/types/contact-details";
import type { ContactWithCounts } from "@/types/contacts";

const line = (label: string, value?: string | number | null) =>
  value || value === 0 ? (
    <div className="flex gap-3">
      <span className="w-28 flex-none text-muted-foreground">{label}</span>
      <span className="min-w-0 break-words">{value}</span>
    </div>
  ) : null;

function SubjectCard({ s, children }: { s: ContactWithCounts; children?: React.ReactNode }) {
  const { t } = useTranslation("subjects");
  return (
    <article
      className="flex min-w-0 flex-col gap-1 wrap-anywhere rounded-xl border bg-surface p-4 text-sm"
      data-testid="merge-card"
    >
      <h3 className="text-lg">
        <Link href={`/contacts/${s.id}`}>{s.name}</Link>
      </h3>
      <div className="mb-2 text-xs text-muted-foreground uppercase">
        {t(`type.${s.type}`)} • ID {s.id}
      </div>
      {line(
        t("fields.street"),
        [s.street, [s.zip, s.city].filter(Boolean).join(" ")].filter(Boolean).join(", "),
      )}
      {line(t("fields.country"), countryName(s.country))}
      {s.identities.map((identity) => (
        <Fragment key={identity.type}>{line(identityLabel(identity.type), identity.code)}</Fragment>
      ))}
      {line(vatIdLabel(s.country), s.vat_no)}
      {s.email && <a href={`mailto:${s.email}`}>{s.email}</a>}
      {line(t("detail.bankAccount"), s.bank_account)}
      {s.web && (
        <a href={s.web} target="_blank" rel="noopener">
          {s.web}
        </a>
      )}
      <dl className="mt-2 flex flex-wrap gap-x-6 gap-y-1">
        {(
          [
            ["merge.invoicesLabel", s.invoice_count],
            ["merge.expensesLabel", s.expense_count],
            ["merge.recurringLabel", s.recurring_count],
          ] as const
        ).map(([label, n]) => (
          <div key={label} className="flex gap-1">
            <dt className="text-muted-foreground">{t(label)}</dt>
            <dd>{n}</dd>
          </div>
        ))}
      </dl>
      {children}
    </article>
  );
}

export function SubjectMergeDialog({
  contactId,
  merge: loaded,
  open,
  onOpenChange,
}: {
  contactId: number;
  merge: ContactDetailProps["merge"];
  open: boolean;
  onOpenChange: (open: boolean) => void;
}) {
  const { t } = useTranslation("subjects");
  const [selected, setSelected] = useState<number | null>(null);
  const source = useRef<HTMLButtonElement>(null);
  useLayoutEffect(() => {
    if (selected === null) {
      source.current?.focus();
      source.current = null;
    }
  }, [selected]);
  const form = useForm({ other_id: 0 });
  const [merge, setMerge] = useState(loaded);
  if (loaded && loaded !== merge) setMerge(loaded);

  const candidate = merge?.candidates.find((c) => c.id === selected);
  const submit = (otherId: number) => {
    setSelected(null);
    form.transform(() => ({ other_id: otherId }));
    form.post(`/contacts/${contactId}/merges`, {
      preserveScroll: true,
      onSuccess: () => onOpenChange(false),
    });
  };

  return (
    <Dialog
      open={open}
      onOpenChange={(next, details) => {
        if (!next && candidate) {
          details.cancel();
          setSelected(null);
        } else onOpenChange(next);
      }}
    >
      <DialogContent
        showCloseButton={!candidate}
        className="flex flex-col gap-0 overflow-hidden p-0 sm:max-w-3xl"
      >
        <div inert={!!candidate} className="grid gap-5 overflow-y-auto p-5">
          <DialogHeader>
            <DialogTitle>{t("merge.title")}</DialogTitle>
          </DialogHeader>
          {!merge ? (
            <div className="flex justify-center py-10">
              <Spinner />
            </div>
          ) : (
            <div className="grid gap-6 md:grid-cols-2">
              <div>
                <SubjectCard s={merge.contact} />
              </div>
              <div>
                {form.errors.other_id && (
                  <FieldError className="mb-3">{form.errors.other_id}</FieldError>
                )}
                {merge.candidates.length === 0 ? (
                  <p className="text-muted-foreground">
                    {t("merge.none", { context: merge.contact.country })}
                  </p>
                ) : (
                  <div className="flex flex-col gap-4">
                    {merge.candidates.map((c) => (
                      <SubjectCard key={c.id} s={c}>
                        <p className="mt-3 text-muted-foreground">{t("merge.explain")}</p>
                        <div className="mt-2">
                          <Button
                            variant="secondary"
                            disabled={form.processing}
                            onClick={(event) => {
                              source.current = event.currentTarget;
                              setSelected(c.id);
                            }}
                          >
                            <MergeIcon data-icon="inline-start" />
                            {t("merge.submit")}
                          </Button>
                        </div>
                      </SubjectCard>
                    ))}
                  </div>
                )}
              </div>
            </div>
          )}
        </div>
        {merge && candidate && (
          <DecisionBar
            question={{
              title: t("merge.confirmTitle"),
              description: (
                <>
                  <strong className="block text-foreground">
                    {candidate.name} · ID {candidate.id} → {merge.contact.name} · ID{" "}
                    {merge.contact.id}
                  </strong>
                  {t("merge.explain")}
                </>
              ),
              destructive: true,
              confirm: t("merge.submit"),
            }}
            onCancel={() => setSelected(null)}
            onConfirm={() => submit(candidate.id)}
          />
        )}
      </DialogContent>
    </Dialog>
  );
}
