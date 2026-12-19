import { useTranslation } from "react-i18next";
import { PageHeader } from "@/components/layout/page";

import type { TaxTab } from "@/types/taxes";

export function TaxHeader({ tab }: { tab?: TaxTab }) {
  const { t } = useTranslation("settings");
  return <PageHeader title={t(`menu.${tab ?? "taxes"}.title`)} />;
}
