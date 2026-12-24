import { useState } from "react";
import type { ReactNode } from "react";
import { Link, useForm } from "@inertiajs/react";
import { Trans, useTranslation } from "react-i18next";

import { FormRow } from "@/components/common/form-row";
import { Button } from "@/components/ui/button";
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from "@/components/ui/collapsible";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { FieldError, FieldGroup } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { Spinner } from "@/components/ui/spinner";
import { useLocalCurrency } from "@/features/navigation/lib/shell-props";
import { money } from "@/lib/format";
import { cn } from "cn";
import type { Turnover } from "@/types/reports";
import { VatThresholdList } from "@/types/reports";

const whole = (n: string, currency: string) => money(n, currency).replace(/[.,]00(?=\D*$)/, "");

const plain = (n: string) => n.replace(/\.0+$/, "");

interface LimitValues {
  vat_turnover_limit: string;
  vat_turnover_hard_limit: string;
}

function LimitsDialog({ turnover, onClose }: { turnover: Turnover; onClose: () => void }) {
  const { t } = useTranslation("reports");
  const { t: tc } = useTranslation();
  const form = useForm<LimitValues>({
    vat_turnover_limit: plain(turnover.limit),
    vat_turnover_hard_limit: plain(turnover.hard_limit),
  });
  const error = (key: keyof LimitValues) =>
    form.errors[key] && <FieldError className="w-full">{form.errors[key]}</FieldError>;
  return (
    <Dialog open onOpenChange={(open) => !open && onClose()}>
      <DialogContent className="sm:max-w-md">
        <DialogHeader>
          <DialogTitle>{t("vat.limitsTitle")}</DialogTitle>
          <DialogDescription>{t("vat.limitsHint")}</DialogDescription>
        </DialogHeader>
        <form
          onSubmit={(e) => {
            e.preventDefault();
            form.put("/settings/reports", { preserveScroll: true, onSuccess: onClose });
          }}
        >
          <FieldGroup className="gap-4">
            <FormRow label={t("vat.limitLabel")} htmlFor="vat-limit">
              <Input
                id="vat-limit"
                type="number"
                min={0}
                step={1000}
                required
                aria-invalid={!!form.errors.vat_turnover_limit}
                value={form.data.vat_turnover_limit}
                onChange={(e) => form.setData("vat_turnover_limit", e.target.value)}
              />
              {error("vat_turnover_limit")}
            </FormRow>
            <FormRow label={t("vat.hardLimitLabel")} htmlFor="vat-hard-limit">
              <Input
                id="vat-hard-limit"
                type="number"
                min={0}
                step={1000}
                required
                aria-invalid={!!form.errors.vat_turnover_hard_limit}
                value={form.data.vat_turnover_hard_limit}
                onChange={(e) => form.setData("vat_turnover_hard_limit", e.target.value)}
              />
              {error("vat_turnover_hard_limit")}
            </FormRow>
          </FieldGroup>
          <DialogFooter className="mt-6">
            <Button type="submit" variant="secondary" disabled={form.processing}>
              {form.processing && <Spinner data-icon="inline-start" />}
              {tc("actions.save")}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  );
}

function Highlight({ over, children }: { over: boolean; children?: ReactNode }) {
  return (
    <strong
      className={cn(
        "inline-block rounded-sm px-1",
        over ? "bg-destructive-soft text-destructive" : "bg-primary-soft",
      )}
    >
      {children}
    </strong>
  );
}

function ListLink({
  list,
  year,
  children,
}: {
  list: VatThresholdList;
  year: number;
  children: ReactNode;
}) {
  return <Link href={`/reports/vat-threshold?year=${year}&list=${list}`}>{children}</Link>;
}

export function TurnoverBox({ turnover, year }: { turnover: Turnover; year: number }) {
  const localCurrency = useLocalCurrency();
  const { t } = useTranslation("reports");
  const [editing, setEditing] = useState(false);
  return (
    <section className="mt-8" aria-labelledby="vat-threshold">
      <div className="flex flex-wrap items-baseline justify-between gap-3">
        <h2 id="vat-threshold" className="text-2xl">
          {t("vat.title")}
        </h2>
        <Button variant="link-muted" size="sm" onClick={() => setEditing(true)}>
          {t("vat.editLimits")}
        </Button>
      </div>
      <p className="mt-2 mb-2">
        <Trans
          t={t}
          i18nKey={turnover.unreviewed_count > 0 ? "vat.estimated" : "vat.turnover"}
          values={{ amount: money(turnover.amount, localCurrency) }}
          components={{ strong: <Highlight over={turnover.exceeded} /> }}
        />
      </p>
      {turnover.unreviewed_count > 0 && (
        <p className="mb-2">
          {t("vat.confirmed", { amount: money(turnover.confirmed, localCurrency) })}{" "}
          <ListLink list={VatThresholdList.Unreviewed} year={year}>
            {t("vat.review", {
              documents: turnover.unreviewed_count,
              amount: money(turnover.unreviewed, localCurrency),
            })}
          </ListLink>
        </p>
      )}
      <p className="text-muted-foreground">
        <Trans
          t={t}
          i18nKey="vat.limit"
          values={{
            limit: whole(turnover.limit, localCurrency),
            hardLimit: whole(turnover.hard_limit, localCurrency),
          }}
          components={{ em: <em /> }}
        />
      </p>
      <Collapsible className="mt-3">
        <CollapsibleTrigger
          render={<Button variant="outline" size="sm" className="w-full md:w-auto" />}
        >
          {t("vat.how")}
        </CollapsibleTrigger>
        <CollapsibleContent>
          <table className="mt-3 w-full text-sm md:text-base lg:w-3/4">
            <tbody>
              <tr className="border-b">
                <th className="py-1 text-left align-top font-normal">{t("vat.total")}</th>
                <td className="py-1 text-right align-top whitespace-nowrap md:w-44">
                  <ListLink list={VatThresholdList.TotalInvoices} year={year}>
                    {money(turnover.total, localCurrency)}
                  </ListLink>
                </td>
              </tr>
              <tr className="border-b">
                <th className="py-1 text-left align-top font-normal">{t("vat.provisional")}</th>
                <td className="py-1 text-right align-top whitespace-nowrap">
                  {money(turnover.provisional, localCurrency)}
                </td>
              </tr>
              {turnover.adjustment_available && (
                <tr className="border-b">
                  <th className="py-1 text-left align-top font-normal">{t("vat.adjustment")}</th>
                  <td className="py-1 text-right align-top whitespace-nowrap">
                    <ListLink list={VatThresholdList.CurrentPeriod} year={year}>
                      {turnover.adjustment
                        ? money(turnover.adjustment.amount, localCurrency)
                        : t("vat.adjustmentTitle", { year })}
                    </ListLink>
                  </td>
                </tr>
              )}
              <tr>
                <th className="py-1">{t("vat.counted")}</th>
                <td className="py-1 text-right align-top font-bold whitespace-nowrap">
                  <Highlight over={turnover.exceeded}>
                    <ListLink list={VatThresholdList.CurrentPeriod} year={year}>
                      {money(turnover.amount, localCurrency)}
                    </ListLink>
                  </Highlight>
                </td>
              </tr>
              <tr className="text-muted-foreground">
                <th className="py-1 text-left align-top font-normal">
                  <p className="mb-2">{t("vat.abroad")}</p>
                  <p className="m-0 text-sm">{t("vat.abroadHint")}</p>
                </th>
                <td className="py-1 text-right align-top whitespace-nowrap">
                  {money(turnover.abroad, localCurrency)}
                </td>
              </tr>
              <tr>
                <td colSpan={2} className="pt-2 align-top text-sm text-muted-foreground">
                  {t("vat.dating")}
                </td>
              </tr>
            </tbody>
          </table>
        </CollapsibleContent>
      </Collapsible>
      {editing && <LimitsDialog turnover={turnover} onClose={() => setEditing(false)} />}
    </section>
  );
}
