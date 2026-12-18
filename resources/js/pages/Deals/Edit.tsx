import { useForm } from "@inertiajs/react";
import { useTranslation } from "react-i18next";

import { PageHeader, Panel } from "@/components/layout/page";
import { DealForm } from "@/features/deals/components/deal-form";
import { dealValues, toDealInput } from "@/features/deals/lib/deal-values";
import { useLocalCurrency } from "@/features/navigation/lib/shell-props";
import type { Deal, DealFlow } from "@/types/deals";
import type { ContactOption } from "@/types/invoices";

interface Props {
  deal: Deal;
  flows: DealFlow[];
  currencies: string[];
  contacts: ContactOption[];
}

export default function Edit({ deal, flows, currencies, contacts }: Props) {
  const { t } = useTranslation("deals");
  const localCurrency = useLocalCurrency(deal.currency);
  const form = useForm(dealValues(deal));
  return (
    <Panel>
      <PageHeader title={t("editTitle")} />
      <DealForm
        form={form}
        flows={flows}
        contacts={contacts}
        currencies={currencies}
        localCurrency={localCurrency}
        submitLabel={t("form.save")}
        onSubmit={() => {
          form.transform((data) => toDealInput(data, localCurrency, false));
          form.put(`/deals/${deal.id}`);
        }}
      />
    </Panel>
  );
}
