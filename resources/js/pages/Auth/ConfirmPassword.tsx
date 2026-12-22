import { useTranslation } from "react-i18next";
import { PageHeader } from "@/components/layout/page";
import { PasswordCheck } from "@/features/settings/components/sudo-gate";

export default function ConfirmPassword({ returnPath }: { returnPath: string }) {
  const { t } = useTranslation("settings");
  const { t: ta } = useTranslation("auth");
  const api = returnPath === "/settings/user/api-credentials";
  return (
    <>
      <PageHeader title={api ? ta("apiCredentials.title") : t("groups.security")} />
      <PasswordCheck
        description={api ? t("sudo.api") : t("sudo.text")}
        destination={api ? returnPath : undefined}
        replace
      />
    </>
  );
}
