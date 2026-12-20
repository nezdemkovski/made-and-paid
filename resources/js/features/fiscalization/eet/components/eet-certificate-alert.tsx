import { Link } from "@inertiajs/react";
import { useTranslation } from "react-i18next";

import { Alert, AlertDescription } from "@/components/ui/alert";
import { date } from "@/lib/format";
import type { EetCertificateWarning } from "@/types/eet";

export function EetCertificateAlert({ certificate }: { certificate: EetCertificateWarning }) {
  const { t } = useTranslation("eet");
  return (
    <Alert variant="destructive">
      <AlertDescription>
        {t("dashboard.certificate", { date: date(certificate.expires_at) })}{" "}
        <Link href="/settings/eet/edit">{t("dashboard.open")}</Link>
      </AlertDescription>
    </Alert>
  );
}
