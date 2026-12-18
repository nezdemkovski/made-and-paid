import { useForm } from "@inertiajs/react";

import { PageHeader, Panel } from "@/components/layout/page";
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
