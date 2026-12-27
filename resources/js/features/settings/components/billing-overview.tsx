import { passwordProtected } from "@/features/settings/lib/password-confirmation";
import { useState } from "react";
import { useForm } from "@inertiajs/react";
import { CalendarRangeIcon, FilesIcon, PencilIcon, SearchIcon } from "@/components/icons";
import { useTranslation } from "react-i18next";

import { ButtonLink } from "@/components/common/button-link";
import { useConfirm } from "@/components/common/confirm";
import { DateInput } from "@/components/common/date-input";
import { Alert, AlertDescription } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Field, FieldLabel } from "@/components/ui/field";
import { Spinner } from "@/components/ui/spinner";
import { BillingWorkspace, type BillingCard } from "@/features/settings/components/billing-address";
import { useShellProps } from "@/features/navigation/lib/shell-props";
import { date, number } from "@/lib/format";

interface Counts {
  invoices: number;
  proformas: number;
  corrections: number;
  estimates: number;
  total: number;
  locked: number;
  other_vat: number;
}

interface Props {
  supplier: BillingCard;
  since: string;
  counts: Counts | null;
}

const KINDS = ["invoices", "proformas", "corrections", "estimates"] as const;
const PATH = "/settings/company/documents";

export function BillingOverview({ supplier, since, counts }: Props) {
  const { t } = useTranslation("settings");
  const { account } = useShellProps();
  const { t: auth } = useTranslation("auth");
  const form = useForm({ since });
  const [confirm, dialog] = useConfirm();
  const [invalid, setInvalid] = useState(false);
  const review = !invalid && form.data.since === since ? counts : null;
  const apply = () => {
    if (!review?.total || form.processing) return;
    confirm({
      title: t("billing.propagate.apply", { count: review.total }),
      description: t("billing.propagate.confirm", { name: supplier.name, date: date(since) }),
      confirm: t("billing.propagate.commit"),
      onConfirm: () => form.put(PATH, passwordProtected),
    });
  };
  return (
    <BillingWorkspace company={supplier}>
      <div className="flex flex-col gap-7 lg:pt-8">
        <section aria-labelledby="billing-new" className="flex flex-col items-start gap-3">
          <h2 id="billing-new" className="text-title font-extrabold tracking-tight">
            {t("billing.newDocuments")}
          </h2>
          <p className="max-w-prose leading-relaxed text-muted-foreground">{t("billing.use")}</p>
          {account && (
            <dl className="flex flex-wrap gap-x-6 gap-y-2 text-sm">
              <div>
                <dt className="text-muted-foreground">{auth("signup.currency")}</dt>
                <dd className="font-semibold">{account.local_currency}</dd>
              </div>
              <div>
                <dt className="text-muted-foreground">{auth("signup.timeZone")}</dt>
                <dd className="font-semibold">{account.time_zone.replaceAll("_", " ")}</dd>
              </div>
            </dl>
          )}
          <ButtonLink variant={review ? "outline" : "secondary"} href="/settings/company/edit">
            <PencilIcon data-icon="inline-start" />
            {t("billing.edit")}
          </ButtonLink>
        </section>
        <section aria-labelledby="billing-issued" className="flex flex-col gap-3 pt-5">
          <h2
            id="billing-issued"
            className="flex items-center gap-2 text-xl font-bold tracking-tight"
          >
            <FilesIcon className="size-5 shrink-0" />
            {t("billing.propagate.title")}
          </h2>
          <p className="text-sm leading-relaxed text-muted-foreground">
            {t("billing.propagate.text")}
          </p>
          <form
            className="flex flex-wrap items-end gap-3"
            onSubmit={(event) => {
              event.preventDefault();
              if (invalid || form.processing) return;
              form.get(`${PATH}/edit`, {
                preserveScroll: true,
                replace: true,
                onSuccess: () => {
                  requestAnimationFrame(() =>
                    document.getElementById("billing-review")?.scrollIntoView({ block: "nearest" }),
                  );
                },
              });
            }}
          >
            <div className="min-w-36 flex-1 @sm/billing:max-w-52">
              <Field data-invalid={invalid}>
                <FieldLabel htmlFor="issued-since">{t("billing.propagate.since")}</FieldLabel>
                <DateInput
                  id="issued-since"
                  value={form.data.since}
                  onChange={(e) => form.setData("since", e.target.value)}
                  onInvalidChange={setInvalid}
                  required
                  disabled={form.processing}
                />
              </Field>
            </div>
            <Button type="submit" variant="outline" disabled={form.processing}>
              {form.processing ? (
                <Spinner data-icon="inline-start" />
              ) : (
                <SearchIcon data-icon="inline-start" />
              )}
              {t("billing.propagate.next")}
            </Button>
          </form>
          {invalid && (
            <p role="alert" className="text-sm text-destructive">
              {t("billing.propagate.invalid")}
            </p>
          )}
          {review && (
            <div
              id="billing-review"
              role="status"
              className="mt-1 flex scroll-mb-5 flex-col gap-4 pt-4"
            >
              <h3 className="flex items-center gap-2 text-base font-semibold">
                <CalendarRangeIcon className="size-5 shrink-0" />
                {t("billing.propagate.affects", { date: date(since) })}
              </h3>
              {review.total > 0 ? (
                <dl className="grid gap-x-6 gap-y-2 text-sm @sm/billing:grid-cols-2">
                  {KINDS.map((kind) => (
                    <div key={kind} className="flex items-baseline justify-between gap-2 pb-2">
                      <dt>{t(`billing.propagate.${kind}`)}</dt>
                      <dd className="font-bold tabular-nums">{number(review[kind], 0)}</dd>
                    </div>
                  ))}
                </dl>
              ) : (
                <p className="text-sm text-muted-foreground">{t("billing.propagate.none")}</p>
              )}
              {(review.locked > 0 || review.other_vat > 0) && (
                <Alert>
                  <AlertDescription>
                    {review.locked > 0 && (
                      <p>{t("billing.propagate.locked", { count: review.locked })}</p>
                    )}
                    {review.other_vat > 0 && (
                      <p>{t("billing.propagate.otherVat", { count: review.other_vat })}</p>
                    )}
                  </AlertDescription>
                </Alert>
              )}
              {review.total > 0 && (
                <div>
                  <Button variant="secondary" disabled={form.processing} onClick={apply}>
                    {t("billing.propagate.apply", { count: review.total })}
                  </Button>
                </div>
              )}
            </div>
          )}
        </section>
      </div>
      {dialog}
    </BillingWorkspace>
  );
}
