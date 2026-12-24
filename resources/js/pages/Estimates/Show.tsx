import { isZero } from "@/lib/amount";
import { DocumentDesk } from "@/features/documents/components/document-desk";
import { ListKind } from "@/types/lists";
import { Link, router, useForm } from "@inertiajs/react";
import { useTranslation } from "react-i18next";
import {
  BanIcon,
  CheckIcon,
  CopyIcon,
  FileDownIcon,
  FileTextIcon,
  PencilIcon,
  ReceiptIcon,
  SendIcon,
  Trash2Icon,
  Undo2Icon,
  XIcon,
} from "@/components/icons";

import { useDocumentDialog } from "@/components/common/document-dialog";
import { DocumentDialog } from "@/types/documents";
import { PrivateNoteView } from "@/components/common/private-note";
import { VatSummary } from "@/components/common/vat-summary";
import { inner } from "@/components/layout/page";
import { Badge } from "@/components/ui/badge";
import {
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
} from "@/components/ui/dropdown-menu";
import { Separator } from "@/components/ui/separator";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import {
  ActionMenu,
  ActionTile,
  ActionTileAnchor,
  ActionTileLink,
  ActionTiles,
} from "@/features/documents/components/action-tiles";
import {
  ClientAddress,
  DocumentEvents,
  LocalCurrencyTotal,
  MetaRow,
} from "@/features/documents/components/document-details";
import { TrashAlert } from "@/features/documents/components/document-header";
import { DocumentEmailDialog } from "@/features/email/components/document-email-dialog";
import { estimatePdfUrl, webEstimatePath } from "@/features/estimates/lib/urls";
import { DocumentAttachments } from "@/features/files/components/document-attachments";
import { DocumentTags } from "@/features/tags/components/document-tags";
import { useToday } from "@/features/navigation/lib/shell-props";
import { date, money, number, relativeDateTime } from "@/lib/format";
import { cn } from "cn";
import type { EstimateActions, EstimateDetail } from "@/types/estimates";
import type { EventView } from "@/types/events";
import type { TagRef } from "@/types/tags";
import { EstimateDisplayStatus } from "@/types/estimates";
import { TagList } from "@/features/tags/lib/tags";

interface Props {
  estimate: EstimateDetail;
  dialog: DocumentDialog | null;
  tags: TagRef[];
  events: EventView[];
}

type StateAction = keyof Pick<EstimateActions, "order" | "reject" | "cancel_order" | "undo_reject">;

const STATE_ACTIONS: {
  action: StateAction;
  icon: typeof CheckIcon;
  path: string;
  undo: boolean;
}[] = [
  { action: "order", icon: CheckIcon, path: "order", undo: false },
  { action: "reject", icon: XIcon, path: "rejection", undo: false },
  { action: "cancel_order", icon: Undo2Icon, path: "order", undo: true },
  { action: "undo_reject", icon: BanIcon, path: "rejection", undo: true },
];

export default function Show({ estimate: e, tags, events, ...props }: Props) {
  const { t } = useTranslation("estimates");
  const { t: tc } = useTranslation();
  const stateChange = useForm({});
  const path = `/estimates/${e.id}`;
  const { dialog, open: setDialog, close: closeDialog } = useDocumentDialog(props.dialog, path);
  const deleted = !!e.deleted_at;
  const status = e.display_status;
  const can = e.actions;

  const act = ({ path: sub, undo }: (typeof STATE_ACTIONS)[number]) =>
    undo
      ? stateChange.delete(`${path}/${sub}`, { preserveScroll: true })
      : stateChange.post(`${path}/${sub}`, { preserveScroll: true });

  return (
    <DocumentDesk
      party={e.client.name}
      kind={ListKind.Estimates}
      amount={e.total}
      currency={e.currency}
      title={
        <>
          {t("detail.title")} <span className="inline-block">{e.number}</span>
        </>
      }
      actions={
        deleted ? (
          <TrashAlert
            message={t("detail.deleted")}
            restore={t("detail.restore")}
            href={`/trashed-estimates/${e.id}`}
          />
        ) : (
          <ActionTiles>
            {can.email && (
              <ActionTile
                primary={!can.invoice}
                icon={<SendIcon />}
                label={t("detail.send")}
                onClick={() => setDialog(DocumentDialog.Email)}
              />
            )}
            {can.invoice && (
              <ActionTileLink
                primary
                icon={<ReceiptIcon />}
                label={t("detail.issueInvoice")}
                href={`/invoices/create?estimate_id=${e.id}`}
              />
            )}

            {!e.draft && (
              <ActionTileAnchor
                icon={<FileTextIcon />}
                label={t("detail.webEstimate")}
                href={webEstimatePath(e)}
                target="_blank"
                rel="noreferrer"
              />
            )}
            <ActionTileAnchor
              icon={<FileDownIcon />}
              label={t("detail.pdf")}
              href={estimatePdfUrl(e.id, true)}
            />
            {STATE_ACTIONS.filter((a) => can[a.action]).map((a) => (
              <ActionTile
                key={a.action}
                icon={<a.icon />}
                label={t(`detail.actions.${a.action}`)}
                disabled={stateChange.processing}
                onClick={() => act(a)}
              />
            ))}
            <ActionTileLink
              icon={<PencilIcon />}
              label={tc("actions.edit")}
              href={`${path}/edit`}
            />
            <ActionMenu label={tc("actions.more")}>
              <DropdownMenuContent align="end" className="w-64">
                <DropdownMenuGroup>
                  {can.invoice && (
                    <DropdownMenuItem
                      render={<Link href={`/invoices/create?estimate_id=${e.id}&proforma=true`} />}
                    >
                      <ReceiptIcon />
                      {t("detail.issueProforma")}
                    </DropdownMenuItem>
                  )}
                  <DropdownMenuItem render={<Link href={`/estimates/create?from=${e.id}`} />}>
                    <CopyIcon />
                    {t("detail.duplicate")}
                  </DropdownMenuItem>
                  <DropdownMenuItem variant="destructive" onClick={() => router.delete(path)}>
                    <Trash2Icon />
                    {t("detail.delete")}
                  </DropdownMenuItem>
                </DropdownMenuGroup>
              </DropdownMenuContent>
            </ActionMenu>
          </ActionTiles>
        )
      }
      status={
        <>
          <div className="mt-2 flex flex-wrap items-center gap-2 text-sm">
            <Badge
              variant={
                status === EstimateDisplayStatus.Expired ||
                status === EstimateDisplayStatus.Rejected
                  ? "destructive"
                  : status === EstimateDisplayStatus.Draft
                    ? "muted"
                    : "default"
              }
            >
              {t(`status.${status}`)}{" "}
              {status !== EstimateDisplayStatus.Draft && date(e.status_date)}
            </Badge>
            {status !== EstimateDisplayStatus.Open && status !== EstimateDisplayStatus.Draft && (
              <span>
                <span className="text-muted-foreground">{t("status.open")}</span>{" "}
                {date(e.issued_on)}
              </span>
            )}
            {(status === EstimateDisplayStatus.Open ||
              status === EstimateDisplayStatus.Sent ||
              status === EstimateDisplayStatus.Draft) && (
              <span>
                <span className="text-muted-foreground">{t("detail.validUntilLabel")}</span>{" "}
                {date(e.expires_on)}
              </span>
            )}
          </div>
        </>
      }
    >
      {dialog === DocumentDialog.Email && can.email && (
        <DocumentEmailDialog
          path={path}
          document={{ ...e, client_name: e.client.name }}
          canMarkAsSent={can.mark_as_sent}
          linkMissing={t("message.linkMissing")}
          note={
            <p className="text-center text-sm text-muted-foreground">
              {t("message.defaultText")}{" "}
              <Link href="/settings/emails">{t("message.defaultTextLink")}</Link>
            </p>
          }
          onClose={closeDialog}
        />
      )}

      {!deleted && (
        <div className={cn(inner, "mt-2 md:my-3")}>
          <DocumentTags
            key={e.tags.map((tag) => tag.id).join()}
            title={t("detail.tags")}
            tags={e.tags}
            all={tags}
            list={TagList.Estimates}
            url={`${path}/tags`}
          />
        </div>
      )}

      <div className={cn(inner, "pt-4 pb-8")}>
        <section className="mb-6">
          <h2 className="text-lg">
            {e.contact_id ? (
              <Link href={`/contacts/${e.contact_id}`}>{e.client.name}</Link>
            ) : (
              e.client.name || "—"
            )}
          </h2>
          <div className="mt-2 flex flex-col flex-wrap md:flex-row">
            <div className="mb-4 md:w-1/2 lg:w-1/3">
              <ClientAddress client={e.client} />
            </div>
            <div className="mb-4 md:w-1/2 lg:w-1/3">
              {e.order_number && <MetaRow label={t("form.orderNumber")} value={e.order_number} />}
              <MetaRow
                label={t("detail.issuedBy")}
                value={e.supplier.full_name || e.supplier.name}
              />
            </div>
          </div>
        </section>
        {e.note && <p className="mb-2 text-sm text-muted-foreground italic">{e.note}</p>}
        <h2 className="sr-only">{t("detail.lines")}</h2>
        <EstimateLines e={e} />
        <section className="ml-auto flex w-full max-w-md flex-col gap-2 text-sm">
          <VatSummary rows={e.vat_rows} currency={e.currency} />
          {!isZero(e.rounding) && (
            <div className="flex justify-between">
              <span className="text-xs text-muted-foreground uppercase">
                {t("detail.rounding")}
              </span>
              <span className="tabular-nums">{money(e.rounding, e.currency)}</span>
            </div>
          )}
          <div className="flex items-baseline justify-between border-t-2 border-primary pt-2">
            <span className="text-xs text-muted-foreground uppercase">{t("detail.total")}</span>
            <span className="text-2xl font-bold tabular-nums">{money(e.total, e.currency)}</span>
          </div>
          <LocalCurrencyTotal document={e} text={(values) => t("detail.exchange", values)} />
        </section>
      </div>

      {e.related.length > 0 && (
        <>
          <Separator />
          <section id="related" className={cn(inner, "py-6")}>
            <h2 className="mb-2 text-lg">{t("detail.related")}</h2>
            <ul className="border-y">
              <RelatedRow
                when={e.issued_on}
                kind={t("detail.title")}
                number={e.number}
                description={e.lines[0]?.name ?? ""}
                subtotal={e.subtotal}
                total={e.total}
                currency={e.currency}
              />
              {e.related.map((r) => (
                <RelatedRow
                  key={r.id}
                  when={r.issued_on}
                  kind={t(`detail.relatedType.${r.document_type}`)}
                  number={r.number}
                  invoiceId={r.id}
                  description={r.description}
                  subtotal={r.subtotal}
                  total={r.total}
                  currency={r.currency}
                />
              ))}
            </ul>
          </section>
        </>
      )}

      <Separator />
      <div className="flex flex-col flex-wrap md:flex-row">
        {e.private_note && <PrivateNoteView note={e.private_note} />}
        {!deleted && (
          <div className="w-full lg:w-1/2">
            <DocumentAttachments
              title={tc("attachments.forClient")}
              files={e.attachments}
              locked={false}
              url={`${path}/attachments`}
            />
          </div>
        )}
      </div>

      <DocumentEvents title={t("detail.events")} events={events} />
    </DocumentDesk>
  );
}

function RelatedRow({
  when,
  kind,
  number: no,
  invoiceId,
  description,
  subtotal,
  total,
  currency,
}: {
  when: string;
  kind: string;
  number: string | null;
  invoiceId?: number;
  description: string;
  subtotal: string;
  total: string;
  currency: string;
}) {
  const { t } = useTranslation("estimates");
  const today = useToday();
  const at = relativeDateTime(`${when}T12:00:00`, today);
  return (
    <li className="flex flex-col gap-1 border-b py-2 last:border-b-0 md:flex-row md:items-center md:gap-4">
      <span className="text-muted-foreground uppercase md:w-28">{at.date}</span>
      <span className="md:w-56">
        {kind} {invoiceId ? <Link href={`/invoices/${invoiceId}`}>{no}</Link> : no}
      </span>
      <span className="flex-1 truncate text-muted-foreground">{description}</span>
      <span className="text-right tabular-nums md:w-44">
        <span className="block">{money(subtotal, currency)}</span>
        <span className="block text-xs text-muted-foreground">
          {t("detail.withVat", { amount: money(total, currency) })}
        </span>
      </span>
    </li>
  );
}

function EstimateLines({ e }: { e: EstimateDetail }) {
  const { t: ti } = useTranslation("invoices");
  const { t } = useTranslation("estimates");
  return (
    <Table variant="receipt" className="mb-4">
      <TableHeader>
        <TableRow>
          <TableHead className="w-24">{ti("detail.table.quantity")}</TableHead>
          <TableHead variant="document">{t("detail.table.item")}</TableHead>
          <TableHead variant="document" className="text-right">
            {t("detail.table.vat")}
          </TableHead>
          <TableHead variant="document" className="w-36 text-right">
            {t("detail.table.price")}
          </TableHead>
        </TableRow>
      </TableHeader>
      <TableBody>
        {e.lines.map((l, i) => (
          <TableRow key={i}>
            <TableCell caption={ti("detail.table.quantity")} className="align-top">
              {number(l.quantity, 3)} {l.unit_name}
            </TableCell>
            <TableCell entry="title" className="align-top whitespace-pre-wrap">
              {l.name}
            </TableCell>
            <TableCell caption={t("detail.table.vat")} className="text-right align-top">
              {l.vat_rate} %
            </TableCell>
            <TableCell
              entry="amount"
              caption={t("detail.table.price")}
              className="text-right align-top"
            >
              {e.line_summaries[i] && money(e.line_summaries[i].base, e.currency)}
            </TableCell>
          </TableRow>
        ))}
      </TableBody>
    </Table>
  );
}
