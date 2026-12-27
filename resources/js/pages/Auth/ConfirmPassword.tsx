import { useTranslation } from "react-i18next";
import { PageHeader } from "@/components/layout/page";
import { PasswordCheck } from "@/features/settings/components/sudo-gate";

export default function ConfirmPassword() {
  const { t } = useTranslation("settings");
  return (
    <>
      <PageHeader title={t("groups.security")} />
      <PasswordCheck description={t("sudo.text")} standalone />
    </>
  );
}
