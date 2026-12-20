import { useForm } from "@inertiajs/react";
import { cn } from "cn";

import { inner, PageHeader, Panel } from "@/components/layout/page";
import { TaxNumberDue } from "@/features/settings/components/tax-number-due";
import { GeneratorEditor } from "@/features/templates/components/generator-editor";
import type { GeneratorFormProps, GeneratorValues } from "@/types/generators";

export default function Create({
  values,
  ...props
}: GeneratorFormProps & { values: GeneratorValues }) {
  const form = useForm(values);

  return (
    <Panel>
      <TaxNumberDue className={cn(inner, "pt-panel")} />
      <GeneratorEditor
        form={form}
        options={props}
        header={(title) => <PageHeader title={title} />}
      />
    </Panel>
  );
}
