import { useCompanyClock } from "@/features/navigation/lib/use-company-clock";
import { LocalInvoiceFormat } from "@/types/shared";
import { useAccess } from "@/features/navigation/lib/shell-props";
import { useRef, useState } from "react";
import { Link, router, useForm } from "@inertiajs/react";
import {
  DownloadIcon,
  EllipsisIcon,
  FileCodeIcon,
  FileIcon,
  FilePlusIcon,
  NotebookPenIcon,
  PaperclipIcon,
  Trash2Icon,
  UploadIcon,
} from "@/components/icons";
import { useTranslation } from "react-i18next";

import { ButtonAnchor, ButtonLink } from "@/components/common/button-link";
import { useConfirm } from "@/components/common/confirm";
import { Cat } from "@/components/layout/cats";
import { inner, Panel, SectionTitle } from "@/components/layout/page";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import { Input } from "@/components/ui/input";
import { Spinner } from "@/components/ui/spinner";
import { Textarea } from "@/components/ui/textarea";
import { InboxAttachDialog } from "@/features/expenses/components/inbox-attach-dialog";
import { useFileUpload } from "@/features/files/lib/files";
import { date, fileSize, money } from "@/lib/format";
import { notifyError, notifyWarning } from "@/lib/notify";
import { cn } from "cn";
import type { ExpenseView } from "@/types/expenses";
import type { InboxFile, InboxLimits } from "@/types/inbox";
import { InboxFileStatus } from "@/types/inbox";

interface Props {
  files: InboxFile[];
  drafts: ExpenseView[];
  limits: InboxLimits;
}

const UploadState = {
  Uploading: "uploading",
  Done: "done",
  Failed: "failed",
} as const;
type UploadState = (typeof UploadState)[keyof typeof UploadState];
type Upload = { name: string; state: UploadState };

const inboxFileUrl = (id: number) => `/inbox/files/${id}`;

export default function Show({ files, drafts, limits }: Props) {
  const { t } = useTranslation("expenses");
  const { t: tc } = useTranslation();
  const [confirm, dialog] = useConfirm();
  const input = useRef<HTMLInputElement>(null);
  const [dragging, setDragging] = useState(false);
  const isdoc = useAccess().supports({ localInvoiceFormat: LocalInvoiceFormat.Isdoc });
  const [uploads, setUploads] = useState<Upload[]>([]);
  const { upload, uploading } = useFileUpload("/inbox/files");
  const [attaching, setAttaching] = useState<InboxFile | null>(null);

  const add = (picked: File[]) => {
    const tooBig = picked.filter((f) => f.size > limits.max_file_bytes);
    if (tooBig.length) notifyWarning(t("inbox.tooLarge", { name: tooBig[0]!.name }));
    const accepted = picked
      .filter((f) => f.size <= limits.max_file_bytes)
      .slice(0, limits.remaining_files);
    if (!accepted.length) return;
    const mark = (file: File, state: UploadState) =>
      setUploads((u) => u.map((x, i) => (accepted[i] === file ? { ...x, state } : x)));
    setUploads(accepted.map((f) => ({ name: f.name, state: UploadState.Uploading })));
    upload(accepted, {
      uploaded: (_, file) => mark(file, UploadState.Done),
      failed: (message, file) => {
        mark(file, UploadState.Failed);
        notifyError(message || tc("errors.generic"));
      },
    });
  };

  return (
    <>
      {dialog}
      <Panel>
        <section className={cn(inner, "py-6")}>
          <div
            onDragOver={(e) => {
              e.preventDefault();
              setDragging(true);
            }}
            onDragLeave={() => setDragging(false)}
            onDrop={(e) => {
              e.preventDefault();
              setDragging(false);
              add([...e.dataTransfer.files]);
            }}
            className={cn(
              "flex flex-col items-center gap-3 rounded-2xl border-2 border-dashed p-5 text-center transition-colors md:flex-row md:justify-center md:gap-9 md:p-8 md:text-left",
              dragging ? "border-primary bg-primary-soft" : "border-input bg-surface",
            )}
          >
            <img
              src={Cat.Inbox}
              alt=""
              draggable={false}
              width="540"
              height="360"
              className={cn(
                "cat-spot pointer-events-none w-36 -rotate-3 md:w-48 motion-safe:transition-transform",
                dragging && "rotate-3 scale-105",
              )}
            />
            <div className="flex max-w-lg flex-col items-center gap-3 md:items-start">
              <p className="font-heading text-xl leading-snug font-bold tracking-tight text-balance">
                {t("inbox.dropHint")}
              </p>
              <p className="max-w-xl text-sm text-muted-foreground">
                {t(isdoc ? "inbox.dropText" : "inbox.uploadHint")}
              </p>
              <Input
                ref={input}
                type="file"
                multiple
                className="sr-only"
                aria-label={t("inbox.upload")}
                onChange={(e) => {
                  const picked = [...(e.target.files ?? [])];
                  e.target.value = "";
                  if (picked.length) add(picked);
                }}
              />
              <Button
                variant="secondary"
                disabled={uploading || limits.remaining_files === 0}
                onClick={() => input.current?.click()}
              >
                {uploading ? (
                  <Spinner data-icon="inline-start" />
                ) : (
                  <UploadIcon data-icon="inline-start" />
                )}
                {t("inbox.upload")}
              </Button>
              <p className="text-xs text-muted-foreground">
                {t("inbox.space", {
                  count: limits.remaining_files,
                  size: fileSize(limits.max_file_bytes),
                })}
              </p>
            </div>
          </div>
          {uploads.length > 0 && (
            <ul aria-label={t("inbox.progress")} className="mt-4 flex flex-col gap-1 text-sm">
              {uploads.map((u, i) => (
                <li key={`${u.name}-${i}`} className="flex items-center gap-2">
                  {u.state === UploadState.Uploading && <Spinner />}
                  <span className="truncate">{u.name}</span>
                  <span
                    className={cn(
                      "text-muted-foreground",
                      u.state === UploadState.Failed && "text-destructive",
                    )}
                  >
                    {t(`inbox.uploadState.${u.state}`)}
                  </span>
                </li>
              ))}
            </ul>
          )}
        </section>

        <div className="flex items-center justify-between">
          <SectionTitle>{t("inbox.files", { count: files.length })}</SectionTitle>
          {files.length > 0 && (
            <Button
              variant="link-muted"
              size="sm"
              className="mr-2 md:mr-8 lg:mr-16"
              onClick={() =>
                confirm({
                  title: t("inbox.confirmDeleteAll"),
                  description: t("inbox.confirmDeleteAllText"),
                  destructive: true,
                  onConfirm: () => router.delete("/inbox", { preserveScroll: true }),
                })
              }
            >
              {t("inbox.deleteAll")}
            </Button>
          )}
        </div>
        {files.length === 0 ? (
          <p className={cn(inner, "pb-6 text-muted-foreground")}>{t("inbox.empty")}</p>
        ) : (
          <ul className="border-y">
            {files.map((f) => (
              <InboxFileRow key={f.id} file={f} onAttach={() => setAttaching(f)} />
            ))}
          </ul>
        )}
        {files.length > 0 && (
          <div className={cn(inner, "flex flex-wrap items-center gap-4 py-4")}>
            <ButtonAnchor variant="outline" size="sm" href="/inbox/archive">
              <DownloadIcon data-icon="inline-start" />
              {t("inbox.exportAll")}
            </ButtonAnchor>
          </div>
        )}
        {attaching && <InboxAttachDialog file={attaching} onClose={() => setAttaching(null)} />}

        <SectionTitle className="pt-8">{t("inbox.drafts", { count: drafts.length })}</SectionTitle>
        {drafts.length === 0 ? (
          <p className={cn(inner, "pb-8 text-muted-foreground")}>{t("inbox.noDrafts")}</p>
        ) : (
          <ul className="border-y">
            {drafts.map((d) => (
              <li
                key={d.id}
                className={cn(
                  inner,
                  "flex flex-wrap items-center gap-3 border-b py-3 last:border-b-0",
                )}
              >
                <Badge variant="muted">{t("recurring.createAs.draft")}</Badge>
                <Link href={`/expenses/${d.id}`} className="min-w-0 flex-1 truncate">
                  {d.supplier_name || d.description || t("draft.title")}
                  <span className="ml-2 text-sm text-muted-foreground">{date(d.issued_on)}</span>
                </Link>
                <span className="tabular-nums">{money(d.total, d.currency)}</span>
                <ButtonLink variant="outline" size="sm" href={`/expenses/${d.id}/edit`}>
                  {t("draft.edit")}
                </ButtonLink>
                <Button
                  variant="ghost"
                  size="icon-sm"
                  aria-label={tc("actions.delete")}
                  onClick={() => router.delete(`/expenses/${d.id}`)}
                >
                  <Trash2Icon />
                </Button>
              </li>
            ))}
          </ul>
        )}
        <p className={cn(inner, "py-6 text-sm text-muted-foreground")}>
          {t("inbox.recurringDrafts")}{" "}
          <Link href="/expense-generators">{t("inbox.recurringDraftsLink")}</Link>
        </p>
      </Panel>
    </>
  );
}

function InboxFileRow({ file: f, onAttach }: { file: InboxFile; onAttach: () => void }) {
  const { t } = useTranslation("expenses");
  const { t: tc } = useTranslation();
  const [editing, setEditing] = useState(false);
  const form = useForm({ note: f.note ?? "" });
  const { dateTime } = useCompanyClock();
  const at = dateTime(f.created_at);
  const isdoc = useAccess().supports({ localInvoiceFormat: LocalInvoiceFormat.Isdoc }) && f.isdoc;
  const Icon = isdoc ? FileCodeIcon : FileIcon;
  const saveNote = () => {
    form.transform((data) => ({ note: data.note || null }));
    form.put(inboxFileUrl(f.id), {
      preserveScroll: true,
      onSuccess: () => setEditing(false),
      onError: (errors) => notifyError(errors.note ?? tc("errors.generic")),
    });
  };
  return (
    <li className={cn(inner, "flex flex-col gap-2 border-b py-3 last:border-b-0")}>
      <div className="flex flex-wrap items-center gap-3">
        <Icon className="size-5 flex-none text-muted-foreground" />
        <div className="min-w-0 flex-1">
          <a href={inboxFileUrl(f.id)} target="_blank" rel="noreferrer" className="truncate">
            {f.name}
          </a>
          <div className="text-sm text-muted-foreground">
            {t("inbox.uploadedAt", { date: at.date })} ·{" "}
            {t("inbox.size", { size: fileSize(f.size) })}
          </div>
        </div>
        {isdoc && <Badge variant="outline">ISDOC</Badge>}
        <Badge variant={f.status === InboxFileStatus.New ? "secondary" : "muted"}>
          {t(`inbox.status.${f.status}`)}
        </Badge>
        <ButtonLink
          variant="outline"
          size="sm"
          href={`/expenses/create?inbox_file_id=${f.id}`}
          prefetch={false}
        >
          <FilePlusIcon data-icon="inline-start" />
          {t("inbox.createExpense")}
        </ButtonLink>
        <DropdownMenu>
          <DropdownMenuTrigger
            render={
              <Button
                variant="ghost"
                size="icon-sm"
                aria-label={t("inbox.moreActions", { name: f.name })}
              />
            }
          >
            <EllipsisIcon />
          </DropdownMenuTrigger>
          <DropdownMenuContent align="end">
            <DropdownMenuGroup>
              <DropdownMenuItem
                onClick={() => {
                  form.setData("note", f.note ?? "");
                  setEditing(true);
                }}
              >
                <NotebookPenIcon />
                {f.note ? t("inbox.editNote") : t("inbox.addNote")}
              </DropdownMenuItem>
              <DropdownMenuItem onClick={onAttach}>
                <PaperclipIcon />
                {t("inbox.attach")}
              </DropdownMenuItem>
            </DropdownMenuGroup>
            <DropdownMenuSeparator />
            <DropdownMenuGroup>
              <DropdownMenuItem
                variant="destructive"
                onClick={() => router.delete(inboxFileUrl(f.id), { preserveScroll: true })}
              >
                <Trash2Icon />
                {t("inbox.deleteFile", { name: f.name })}
              </DropdownMenuItem>
            </DropdownMenuGroup>
          </DropdownMenuContent>
        </DropdownMenu>
      </div>
      {editing ? (
        <form
          className="flex flex-col items-start gap-2 pl-8"
          onSubmit={(e) => {
            e.preventDefault();
            saveNote();
          }}
        >
          <Textarea
            autoFocus
            aria-label={t("inbox.note")}
            value={form.data.note}
            onChange={(e) => form.setData("note", e.target.value)}
            rows={2}
          />
          <div className="flex gap-2">
            <Button type="submit" variant="secondary" size="sm" disabled={form.processing}>
              {tc("actions.save")}
            </Button>
            <Button type="button" variant="ghost" size="sm" onClick={() => setEditing(false)}>
              {tc("actions.cancel")}
            </Button>
          </div>
        </form>
      ) : (
        f.note && (
          <p className="pl-8 text-sm whitespace-pre-wrap text-muted-foreground">
            <span className="sr-only">{t("inbox.note")}: </span>
            {f.note}
          </p>
        )
      )}
    </li>
  );
}
