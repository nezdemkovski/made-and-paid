import { useForm } from "@inertiajs/react";
import { useTranslation } from "react-i18next";

import { PageHeader, Panel } from "@/components/layout/page";
import { DealForm } from "@/features/deals/components/deal-form";
import { dealValues, toDealInput } from "@/features/deals/lib/deal-values";
import type { DealPrefill } from "@/types/deals";
import type { DealFlow } from "@/types/deals";
import type { ContactOption } from "@/types/invoices";

interface Props {
  values: DealPrefill;
  flows: DealFlow[];
  currencies: string[];
  contacts: ContactOption[];
}

export default function Create({ values, flows, currencies, contacts }: Props) {
  const { t } = useTranslation("deals");
  const form = useForm(
    dealValues({ ...values, deal_flow_id: values.deal_flow_id ?? flows[0]?.id ?? null }),
  );
  return (
    <Panel>
      <PageHeader title={t("newTitle")} />
      <DealForm
        form={form}
        flows={flows}
        contacts={contacts}
        currencies={currencies}
        localCurrency={values.local_currency}
        withNote
        submitLabel={t("form.create")}
        onSubmit={() => {
          form.transform((data) => toDealInput(data, values.local_currency, true));
          form.post("/deals");
        }}
      />
    </Panel>
  );
}
