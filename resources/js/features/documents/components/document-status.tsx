import {
  AlarmClockIcon,
  BanIcon,
  CheckIcon,
  Clock3Icon,
  FilePenLineIcon,
  FileCheck2Icon,
  MailIcon,
  XIcon,
} from "@/components/icons";
import type { ReactNode } from "react";
import { Badge } from "@/components/ui/badge";
import { DisplayStatus } from "@/types/invoices";
import { EstimateDisplayStatus } from "@/types/estimates";
import type { ExpenseDisplayStatus } from "@/types/expenses";

type Status = DisplayStatus | EstimateDisplayStatus | ExpenseDisplayStatus;

const marks = {
  [DisplayStatus.Open]: ["pending", Clock3Icon],
  [DisplayStatus.Sent]: ["sent", MailIcon],
  [DisplayStatus.Paid]: ["success", CheckIcon],
  [DisplayStatus.Overdue]: ["destructive", AlarmClockIcon],
  [DisplayStatus.Cancelled]: ["muted", BanIcon],
  [DisplayStatus.Uncollectible]: ["muted", XIcon],
  [DisplayStatus.Draft]: ["muted", FilePenLineIcon],
  [EstimateDisplayStatus.Ordered]: ["success", CheckIcon],
  [EstimateDisplayStatus.Invoiced]: ["success", FileCheck2Icon],
  [EstimateDisplayStatus.Rejected]: ["destructive", XIcon],
  [EstimateDisplayStatus.Expired]: ["destructive", AlarmClockIcon],
} as const;

export function DocumentStatus({ status, children }: { status: Status; children: ReactNode }) {
  const [tone, Icon] = marks[status];
  return (
    <Badge variant={tone} size="status">
      <Icon aria-hidden strokeWidth={2.25} />
      {children}
    </Badge>
  );
}
