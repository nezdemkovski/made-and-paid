import { Trash2Icon } from "@/components/icons";
import { useTranslation } from "react-i18next";

import { ButtonLink } from "@/components/common/button-link";
import type { ListKind } from "@/types/lists";

export function ListTrashLink({ kind }: { kind: ListKind }) {
  const { t } = useTranslation();
  return (
    <ButtonLink variant="outline-muted" size="toolbar" href={`/trashed-${kind}`}>
      <Trash2Icon data-icon="inline-start" />
      {t("trash.link")}
    </ButtonLink>
  );
}
