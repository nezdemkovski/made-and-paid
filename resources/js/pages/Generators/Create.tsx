import { useForm } from "@inertiajs/react";

import { PageHeader, Panel } from "@/components/layout/page";
import { GeneratorEditor } from "@/features/templates/components/generator-editor";
import type { GeneratorFormProps, GeneratorValues } from "@/types/generators";

export default function Create({
  values,
  ...props
}: GeneratorFormProps & { values: GeneratorValues }) {
  const form = useForm(values);

  return (
    <Panel>
      <GeneratorEditor
        form={form}
        options={props}
        header={(title) => <PageHeader title={title} />}
      />
    </Panel>
  );
}
