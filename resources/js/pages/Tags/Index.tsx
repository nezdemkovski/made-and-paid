import { SettingsGroup } from "@/types/settings";
import type { FlashData } from "@/types/flash";
import type { CSSProperties } from "react";
import { router, useForm } from "@inertiajs/react";
import { FileTextIcon, ReceiptIcon, Trash2Icon } from "@/components/icons";
import { useTranslation } from "react-i18next";

import { ButtonLink } from "@/components/common/button-link";
import { CatSpot } from "@/components/common/cat-spot";
import { useConfirm } from "@/components/common/confirm";
import { Cat } from "@/components/layout/cats";
import { PageHeader } from "@/components/layout/page";
import { Button } from "@/components/ui/button";
import { Field, FieldError, FieldLabel } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { useAccess } from "@/features/navigation/lib/shell-props";
import { SettingsArt } from "@/features/settings/components/settings-art";
import { SettingsForm } from "@/features/settings/components/settings-form";
import { SettingsDetail, SettingsSplit } from "@/features/settings/components/settings-split";
import { useCanLeave, useRecordEditor } from "@/features/settings/lib/pending-changes";
import { ColorPicker } from "@/features/tags/components/color-picker";
import { TagChip } from "@/features/tags/components/tag-chip";
import { TagList, tagListUrl } from "@/features/tags/lib/tags";
import { Section } from "@/types/shared";
import type { TagUsage } from "@/types/tags";

interface Props {
  tags: TagUsage[];
  colors: string[];
}

export default function Index({ tags, colors }: Props) {
  const { t } = useTranslation("tags");
  const { t: tc } = useTranslation();
  const editor = useRecordEditor(tags);
  const tag = editor.current;
  const access = useAccess();
  const canLeave = useCanLeave();
  const [confirm, dialog] = useConfirm();
  const usage = (item: TagUsage) =>
    [
      {
        section: Section.Invoices,
        href: tagListUrl(TagList.Invoices, item.id),
        label: tc("count.invoices", { count: item.invoice_count }),
        icon: FileTextIcon,
      },
      {
        section: Section.Expenses,
        href: tagListUrl(TagList.Expenses, item.id),
        label: tc("count.expenses", { count: item.expense_count }),
        icon: ReceiptIcon,
      },
    ].filter((link) => access.sees(link.section));
  return (
    <>
      <PageHeader title={t("settings.title")} />
      {dialog}
      <SettingsSplit
        label={t("settings.list")}
        pageSize={6}
        selected={tag?.id}
        empty={{
          art: <CatSpot src={Cat.Tags} />,
          title: t("settings.empty"),
          description: t("settings.usage"),
        }}
        items={tags.map((item) => ({
          id: item.id,
          title: item.name,
          detail: usage(item)
            .map(({ label }) => label)
            .join(" · "),
          icon: (
            <span
              className="size-4 shrink-0 rounded-full border border-ink/40 bg-(--tag-color)"
              style={{ "--tag-color": item.color } as CSSProperties}
            />
          ),
          onSelect: () => editor.pick(item.id),
        }))}
        add={{ label: t("settings.new"), active: editor.creating, onClick: editor.start }}
      >
        <SettingsDetail
          title={t(tag ? "settings.editTitle" : "settings.add")}
          icon={<SettingsArt group={SettingsGroup.Workflow} />}
          hint={t("settings.usage")}
        >
          <TagEditor
            key={tag?.id ?? "new"}
            tag={tag}
            colors={colors}
            index={tags.length}
            onDismiss={tag ? undefined : editor.cancel}
            onSaved={editor.saved}
          />
          {tag && (
            <div className="flex flex-wrap items-center gap-3 pt-5">
              {usage(tag).map(({ href, label, icon: Icon }) => (
                <ButtonLink
                  key={href}
                  href={href}
                  variant="outline"
                  onBefore={() => canLeave(() => router.visit(href))}
                >
                  <Icon data-icon="inline-start" />
                  {label}
                </ButtonLink>
              ))}
              <div className="ml-auto">
                <Button
                  variant="destructive"
                  onClick={() =>
                    confirm({
                      title: t("settings.deleteTitle", { name: tag.name }),
                      description: t("settings.deleteDescription"),
                      confirm: tc("actions.delete"),
                      destructive: true,
                      onConfirm: () =>
                        router.delete(`/settings/tags/${tag.id}`, { preserveScroll: true }),
                    })
                  }
                >
                  <Trash2Icon data-icon="inline-start" />
                  {tc("actions.delete")}
                </Button>
              </div>
            </div>
          )}
        </SettingsDetail>
      </SettingsSplit>
    </>
  );
}

function TagEditor({
  tag,
  colors,
  index,
  onDismiss,
  onSaved,
}: {
  tag?: TagUsage;
  colors: string[];
  index: number;
  onDismiss?: () => void;
  onSaved: (flash: FlashData) => void;
}) {
  const { t } = useTranslation("tags");
  const form = useForm({
    name: tag?.name ?? "",
    color: tag?.color ?? colors[index % colors.length] ?? "",
  });
  return (
    <SettingsForm
      form={form}
      className="flex flex-col gap-5"
      onDismiss={onDismiss}
      label={tag ? undefined : t("settings.submit")}
      onSave={(done) => {
        if (tag) {
          form.put(`/settings/tags/${tag.id}`, { preserveScroll: true, onSuccess: done });
        } else {
          form.post("/settings/tags", {
            preserveScroll: true,
            onFlash: onSaved,
            onSuccess: done,
          });
        }
      }}
    >
      <div className="flex min-h-26 items-center justify-center py-4">
        <TagChip
          tag={{ name: form.data.name.trim() || t("placeholder"), color: form.data.color }}
          className="px-4 py-2 text-lg"
        />
      </div>
      <Field data-invalid={!!form.errors.name}>
        <FieldLabel htmlFor="new-tag">{t(tag ? "settings.name" : "settings.new")}</FieldLabel>
        <Input
          id="new-tag"
          required
          maxLength={50}
          aria-invalid={!!form.errors.name}
          value={form.data.name}
          onChange={(e) => form.setData("name", e.target.value)}
        />
        {form.errors.name && <FieldError>{form.errors.name}</FieldError>}
      </Field>
      <Field data-invalid={!!form.errors.color}>
        <span className="text-sm font-semibold">{t("settings.color")}</span>
        <ColorPicker
          colors={colors}
          value={form.data.color}
          onChange={(color) => form.setData("color", color)}
        />
        {form.errors.color && <FieldError>{form.errors.color}</FieldError>}
      </Field>
    </SettingsForm>
  );
}
