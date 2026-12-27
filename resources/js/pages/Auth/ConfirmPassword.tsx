import { useTranslation } from "react-i18next";
import { PageHeader } from "@/components/layout/page";
import { SecurityPanel } from "@/features/auth/components/security-panel";
import { StandalonePasswordForm } from "@/features/settings/components/password-confirmation";

export default function ConfirmPassword() {
  const { t } = useTranslation("settings");
  return (
    <>
      <PageHeader title={t("groups.security")} />
      <SecurityPanel title={t("sudo.title")} description={t("sudo.text")}>
        <StandalonePasswordForm />
      </SecurityPanel>
    </>
  );
}
