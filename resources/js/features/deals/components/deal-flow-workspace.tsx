import { Link, router } from "@inertiajs/react";
import { KanbanIcon, PlusIcon } from "@/components/icons";
import { Trans, useTranslation } from "react-i18next";

import { PageHeader } from "@/components/layout/page";
import { Alert, AlertDescription } from "@/components/ui/alert";
import { ButtonLink } from "@/components/common/button-link";
import { DealFlowForm } from "@/features/deals/components/deal-flow-form";
import { SettingsIllustration } from "@/types/settings";
import { SettingsArt } from "@/features/settings/components/settings-art";
import { SettingsDetail, SettingsSplit } from "@/features/settings/components/settings-split";
import { useCanLeave } from "@/features/settings/lib/pending-changes";
import type { DealFlow, DealFlowPrefill } from "@/types/deals";
import { FormMethod } from "@/types/shared";

interface Props {
  flows: DealFlow[];
  values?: DealFlowPrefill;
  flow?: DealFlow;
}

const createUrl = "/settings/deal-flows/create";
const add = () => router.visit(createUrl);
const dismiss = () => router.visit("/settings/deal-flows", { replace: true });

const defaultStages = ["reach", "proposal", "negotiation", "closing"] as const;

export function DealFlowWorkspace({ flows, flow: selected, values }: Props) {
  const { t } = useTranslation("deals");
  const { t: ts } = useTranslation("settings");
  const canLeave = useCanLeave();
  return (
    <>
      <PageHeader title={ts("menu.dealFlows.title")} />
      <SettingsSplit
        label={t("flows.title")}
        selected={selected && String(selected.id)}
        empty={{
          art: <SettingsArt group={SettingsIllustration.Pipeline} large />,
          title: t("flows.introTitle"),
          description: t("flows.intro"),
        }}
        items={flows.map((item) => ({
          id: String(item.id),
          href: `/settings/deal-flows/${item.id}/edit`,
          title: item.name,
          icon: <KanbanIcon className="size-5 shrink-0" />,
          detail: item.stages.map((s) => s.name).join(" → "),
        }))}
        add={{ label: t("flows.add"), active: !!values, onClick: add }}
      >
        {selected ? (
          <SettingsDetail
            title={t("flows.edit")}
            icon={<SettingsArt group={SettingsIllustration.Pipeline} />}
          >
            {selected.deal_count > 0 && (
              <Alert>
                <AlertDescription>
                  <p>{t("flows.inUse", { count: selected.deal_count })}</p>
                  <p>
                    <Trans
                      t={t}
                      i18nKey="flows.inUseAdvice"
                      components={{ new: <Link href={createUrl} onBefore={() => canLeave(add)} /> }}
                    />
                  </p>
                </AlertDescription>
              </Alert>
            )}
            <DealFlowForm
              key={selected.id}
              initial={{ name: selected.name, stages: selected.stages }}
              method={FormMethod.Put}
              url={`/settings/deal-flows/${selected.id}`}
            />
          </SettingsDetail>
        ) : values ? (
          <SettingsDetail
            title={t("flows.new")}
            hint={t("flows.intro")}
            icon={<SettingsArt group={SettingsIllustration.Pipeline} />}
          >
            <DealFlowForm
              initial={{
                name: t("flows.defaultName", { n: values.number }),
                stages: defaultStages.map((stage) => ({ name: t(`flows.defaultStages.${stage}`) })),
              }}
              method={FormMethod.Post}
              url="/settings/deal-flows"
              onDismiss={dismiss}
            />
          </SettingsDetail>
        ) : (
          <SettingsDetail
            title={t("flows.introTitle")}
            hint={t("flows.intro")}
            icon={<SettingsArt group={SettingsIllustration.Pipeline} />}
          >
            <div>
              <ButtonLink variant="secondary" size="action" href={createUrl}>
                <PlusIcon data-icon="inline-start" />
                {t("flows.add")}
              </ButtonLink>
            </div>
          </SettingsDetail>
        )}
      </SettingsSplit>
    </>
  );
}
