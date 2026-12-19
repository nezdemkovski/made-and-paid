import { CircleAlertIcon, ClockIcon, ReceiptTextIcon, Undo2Icon } from "@/components/icons";
import type { IconComponent } from "@/components/icons";
import { useTranslation } from "react-i18next";

import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Popover, PopoverContent, PopoverTrigger } from "@/components/ui/popover";
import { EetSaleStatus } from "@/types/eet";
import type { InvoiceEet } from "@/types/eet";

const ICONS: Record<EetSaleStatus, IconComponent> = {
  [EetSaleStatus.Pending]: ClockIcon,
  [EetSaleStatus.WaitingForCertificate]: ClockIcon,
  [EetSaleStatus.Recorded]: ReceiptTextIcon,
  [EetSaleStatus.RecordedWithWarning]: ReceiptTextIcon,
  [EetSaleStatus.Rejected]: CircleAlertIcon,
  [EetSaleStatus.Cancelled]: Undo2Icon,
};

export function EetStatusBadge({ status }: { status: EetSaleStatus }) {
  const { t } = useTranslation("eet");
  const Icon = ICONS[status];
  return (
    <Badge variant={status === EetSaleStatus.Rejected ? "destructive" : "outline"}>
      <Icon data-icon="inline-start" />
      {t(`status.${status}`)}
    </Badge>
  );
}

export function EetStatusIcon({ status }: { status: EetSaleStatus }) {
  const { t } = useTranslation("eet");
  const Icon = ICONS[status];
  return (
    <Icon className="size-3.5 text-muted-foreground" aria-label={t(`status.${status}`)}>
      <title>{t(`status.${status}`)}</title>
    </Icon>
  );
}

export function InvoiceEetStatus({ sale }: { sale: InvoiceEet }) {
  const { t } = useTranslation("eet");
  const Icon = ICONS[sale.status];
  return (
    <Popover>
      <PopoverTrigger render={<Button type="button" variant="outline" size="sm" />}>
        <Icon data-icon="inline-start" />
        {t(`status.${sale.status}`)}
      </PopoverTrigger>
      <PopoverContent align="start" className="w-96">
        <p className="text-sm text-muted-foreground">{t(`status.${sale.status}`)}</p>
        {sale.pok && (
          <p className="font-mono text-sm break-all">
            {t("invoice.pok")}: {sale.pok}
          </p>
        )}
        {sale.error && <p className="text-sm break-words">{sale.error}</p>}
      </PopoverContent>
    </Popover>
  );
}
