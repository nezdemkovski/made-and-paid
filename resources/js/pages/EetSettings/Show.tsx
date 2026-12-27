import { passwordProtected } from "@/features/settings/lib/password-confirmation";
import { SettingsGroup } from "@/types/settings";
import type { ReactNode } from "react";
import { Link, router } from "@inertiajs/react";
import { useTranslation } from "react-i18next";

import { ButtonLink } from "@/components/common/button-link";
import { useConfirm } from "@/components/common/confirm";
import { StampIcon } from "@/components/icons";
import { PageHeader } from "@/components/layout/page";
import { Alert, AlertDescription } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { EetSalesTable } from "@/features/fiscalization/eet/components/eet-sales-table";
import { SettingsArt } from "@/features/settings/components/settings-art";
import { SettingsEmpty } from "@/features/settings/components/settings-split";
import { date } from "@/lib/format";
import { useCatchUp } from "@/lib/live";
import { EetEnvironment, EetSaleStatus } from "@/types/eet";
import type { EetSaleView, EetSettings } from "@/types/eet";

interface Props {
  settings: EetSettings;
  sales: EetSaleView[];
}

const switchOff = () =>
  new Promise<void>((resolve) =>
    router.delete("/settings/eet", {
      ...passwordProtected,
      preserveScroll: true,
      onFinish: () => resolve(),
    }),
  );

function Row({ label, children }: { label: string; children: ReactNode }) {
  return (
    <div className="flex flex-col gap-1 py-2 md:flex-row md:gap-4">
      <dt className="text-muted-foreground md:w-2/5 md:text-right">{label}</dt>
      <dd className="md:flex-1">{children}</dd>
    </div>
  );
}

export default function Show({ settings, sales }: Props) {
  const { t } = useTranslation("eet");
  useCatchUp(
    sales.some((item) => item.status === EetSaleStatus.Pending),
    ["sales"],
  );
  const { t: ts } = useTranslation("settings");
  const [confirm, dialog] = useConfirm();
  const environment = settings.playground ? EetEnvironment.Playground : EetEnvironment.Production;
  const disable = () =>
    confirm({
      title: t("overview.disableTitle"),
      description: t("overview.disableText"),
      confirm: t("overview.disable"),
      destructive: true,
      onConfirm: switchOff,
    });

  return (
    <>
      <PageHeader title={ts("menu.eet.title")} />
      {!settings.configured && (
        <SettingsEmpty
          art={<SettingsArt group={SettingsGroup.Tax} large />}
          title={t("overview.notSet")}
          description={t("overview.prepare")}
        >
          <ButtonLink variant="secondary" size="lg" href="/settings/eet/edit">
            <StampIcon data-icon="inline-start" />
            {t("overview.setUp")}
          </ButtonLink>
        </SettingsEmpty>
      )}
      {(settings.configured || sales.length > 0) && (
        <div className="settings-stack">
          {settings.configured && (
            <section aria-labelledby="eet-settings" className="wrap-anywhere">
              <h2 id="eet-settings" className="mb-3 text-xl">
                {t("overview.settings")}
              </h2>
              {settings.renewal_error && (
                <Alert variant="destructive" className="mb-4">
                  <AlertDescription>
                    {t("overview.renewalFailed", { reason: settings.renewal_error })}
                  </AlertDescription>
                </Alert>
              )}
              <dl>
                <Row label={t("overview.eic")}>{settings.eic}</Row>
                <Row label={t("overview.unit")}>{settings.unit_number}</Row>
                <Row label={t("overview.register")}>{settings.cash_register}</Row>
                <Row label={t("overview.invoiceDefault")}>
                  {settings.invoice_default ? t("overview.yes") : t("overview.no")}
                </Row>
                {settings.playground_available && (
                  <Row label={t("overview.environment")}>{t(`environment.${environment}`)}</Row>
                )}
                <Row label={t("overview.certificate")}>
                  {t("overview.certificateValid", {
                    subject: settings.certificate_subject,
                    date: date(settings.certificate_expires_at),
                  })}
                </Row>
              </dl>
              <div className="mt-4 flex flex-wrap gap-3">
                <ButtonLink variant="secondary" href="/settings/eet/edit">
                  {t("overview.edit")}
                </ButtonLink>
                <Button variant="outline" onClick={disable}>
                  {t("overview.disable")}
                </Button>
              </div>
            </section>
          )}
          <section aria-labelledby="eet-sales">
            <h2 id="eet-sales" className="mb-3 text-xl">
              {t("overview.sales")}
            </h2>
            {sales.length === 0 ? (
              <p className="text-muted-foreground">{t("overview.noSales")}</p>
            ) : (
              <>
                <EetSalesTable sales={sales} />
                <p className="mt-3">
                  <Link href="/bank/eet-sales">{t("overview.allSales")}</Link>
                </p>
              </>
            )}
          </section>
        </div>
      )}
      {dialog}
    </>
  );
}
