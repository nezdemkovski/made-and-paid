import {
  AnnualTurnover,
  type AnnualProgress,
} from "@/features/vat-threshold/components/annual-progress";
import { lazy, Suspense, useState } from "react";

import { ArrangeWidgetsIcon } from "@/components/icons";
import { useTranslation } from "react-i18next";

import { EmptyNotice } from "@/components/common/empty-notice";
import { Cat } from "@/components/layout/cats";
import { PageHeader } from "@/components/layout/page";
import { Tooltip, TooltipContent, TooltipTrigger } from "@/components/ui/tooltip";
import { Button } from "@/components/ui/button";
import { EetCertificateAlert } from "@/features/fiscalization/eet/components/eet-certificate-alert";

import { Widget } from "@/features/dashboard/components/dashboard-widget";
import { DashboardGrid } from "@/features/dashboard/components/dashboard-grid";
import { useAccess, useLocalCurrency } from "@/features/navigation/lib/shell-props";
import { visibleDashboard } from "@/features/dashboard/lib/registry";
import { slotsOf } from "@/features/dashboard/lib/grid";
import { useLinkCatalog } from "@/features/dashboard/lib/use-link-catalog";
import type { DashboardProps } from "@/types/dashboard";

import { DashboardPanel } from "@/types/dashboard";

import { Fiscalization } from "@/types/shared";

export type Props = DashboardProps & { annualTurnover?: AnnualProgress };

const LayoutEditor = lazy(() => import("@/features/dashboard/components/layout-editor"));

export default function Dashboard(page: Props) {
  const props = visibleDashboard(page);
  const { t } = useTranslation("dashboard");
  const currency = useLocalCurrency();
  const access = useAccess();
  const [editing, setEditing] = useState(false);
  const defaults = props.defaultWidgets;
  const { hasVisibleLinks } = useLinkCatalog();
  const widgets = props.layout.widgets.filter(
    (widget) => widget.content !== DashboardPanel.QuickLinks || hasVisibleLinks(widget.links),
  );
  const slots = slotsOf(widgets, props.widgetSizes);
  const firstChart = slots.find((s) => s.widget.content === DashboardPanel.Chart);
  const start = () => setEditing(true);
  const grid = (
    <DashboardGrid slots={slots} catalog={props.widgetSizes}>
      {(slot, _, size) => (
        <Widget
          widget={slot.widget}
          size={size}
          dashboard={props}
          first={slot === firstChart}
          currency={currency}
        />
      )}
    </DashboardGrid>
  );
  return (
    <>
      <PageHeader />
      <div className="@container flex flex-col gap-5 px-3 md:px-0">
        {access.supports({ fiscalization: Fiscalization.Eet }) && props.eetCertificate && (
          <EetCertificateAlert certificate={props.eetCertificate} />
        )}
        {page.annualTurnover && <AnnualTurnover progress={page.annualTurnover} />}
        {defaults && (
          <div className="-mt-4 -mb-5 h-11 md:-mt-5">
            {!editing && (
              <div className="mx-auto flex max-w-xs items-center justify-center gap-3 before:h-px before:flex-1 before:bg-linear-to-l before:from-control before:to-transparent after:h-px after:flex-1 after:bg-linear-to-r after:from-control after:to-transparent">
                <Tooltip>
                  <TooltipTrigger
                    render={
                      <Button
                        variant="gridHandle"
                        size="gridHandle"
                        aria-label={t("configure")}
                        onClick={start}
                      />
                    }
                  >
                    <ArrangeWidgetsIcon className="size-5" />
                  </TooltipTrigger>
                  <TooltipContent>{t("configure")}</TooltipContent>
                </Tooltip>
              </div>
            )}
          </div>
        )}
        {editing && defaults ? (
          <Suspense fallback={grid}>
            <LayoutEditor dashboard={props} defaults={defaults} onClose={() => setEditing(false)}>
              {(widget, data, first, size) => (
                <Widget
                  widget={widget}
                  size={size}
                  dashboard={data}
                  first={first}
                  currency={currency}
                />
              )}
            </LayoutEditor>
          </Suspense>
        ) : (
          <>
            {!widgets.length && <EmptyNotice cat={Cat.Repair} title={t("noPanels")} />}
            {grid}
          </>
        )}
      </div>
    </>
  );
}
