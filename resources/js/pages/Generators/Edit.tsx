import { useForm } from "@inertiajs/react";
import { cn } from "cn";

import { inner, PageHeader, Panel } from "@/components/layout/page";
import { TaxNumberDue } from "@/features/settings/components/tax-number-due";
import { GeneratorEditor } from "@/features/templates/components/generator-editor";
import type { GeneratorFormProps, GeneratorValues, GeneratorView } from "@/types/generators";

export default function Edit({
  generator,
  values,
  ...props
}: GeneratorFormProps & { generator: GeneratorView; values: GeneratorValues }) {
  const form = useForm(values);

  return (
    <Panel>
      <TaxNumberDue className={cn(inner, "pt-panel")} />
      <GeneratorEditor
        key={generator.id}
        form={form}
        options={props}
        generator={generator}
        header={(title) => <PageHeader title={title} />}
      />
    </Panel>
  );
}
