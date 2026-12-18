import { useTranslation } from "react-i18next";
import { PageHeader } from "@/components/layout/page";
import { SeriesEditor } from "@/features/numbering/components/series-editor";
import { SettingsSplit } from "@/features/settings/components/settings-split";
import { useRecordEditor } from "@/features/settings/lib/pending-changes";
import { NumberSeriesType } from "@/types/documents";
import type { FormatPreview, SeriesView } from "@/types/numbering";

interface Props {
  series: SeriesView[];
  types: NumberSeriesType[];
  formatPreview?: FormatPreview | null;
}

export default function Index({ series, types, formatPreview }: Props) {
  const { t } = useTranslation("settings");
  const ordered = types.flatMap((type) => series.filter((item) => item.type === type));
  const editor = useRecordEditor(
    ordered,
    series.find((item) => item.type === NumberSeriesType.Invoice && item.is_default),
  );
  const current = editor.current;
  return (
    <>
      <PageHeader title={t("numbering.title")} />
      <SettingsSplit
        label={t("numbering.documents")}
        selected={current?.id}
        items={ordered.map((item) => ({
          id: item.id,
          title: t(`numbering.types.${item.type}`),
          detail: item.first,
          keywords: [item.format, item.second, item.last].join(" "),
          star:
            item.is_default &&
            series.some((other) => other.type === item.type && other.id !== item.id)
              ? t("numbering.isDefault")
              : undefined,
          onSelect: () => editor.pick(item.id),
        }))}
        add={{ label: t("numbering.new"), active: editor.creating, onClick: editor.start }}
      >
        <SeriesEditor
          key={current ? `${current.id}-${current.format}-${current.is_default}` : "new"}
          type={editor.selected?.type ?? NumberSeriesType.Invoice}
          types={types}
          series={current}
          preview={formatPreview}
          onClose={editor.cancel}
          onSaved={editor.saved}
        />
      </SettingsSplit>
    </>
  );
}
