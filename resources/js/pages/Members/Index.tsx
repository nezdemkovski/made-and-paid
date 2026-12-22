import { SettingsGroup } from "@/types/settings";
import { Switch } from "@/components/ui/switch";
import { SettingsSplit, SettingsDetail } from "@/features/settings/components/settings-split";
import { SettingsArt } from "@/features/settings/components/settings-art";
import { useRecordEditor } from "@/features/settings/lib/pending-changes";
import { Initials } from "@/components/common/initials";
import type { FlashData } from "@/types/flash";
import { router } from "@inertiajs/react";
import { useState } from "react";
import { ArrowRightLeftIcon, Trash2Icon } from "@/components/icons";
import { useTranslation } from "react-i18next";

import { ButtonLink } from "@/components/common/button-link";
import { useConfirm } from "@/components/common/confirm";
import { PageHeader } from "@/components/layout/page";
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { MemberForm } from "@/features/members/components/member-form";
import { notify } from "@/lib/notify";
import { copyText } from "@/lib/copy-text";
import type { Member } from "@/types/members";
import type { Section } from "@/types/shared";
import { Role } from "@/types/shared";

interface Props {
  companyId: number;
  assistantAccess: boolean;
  companyName: string;
  members: Member[];
  roles: Role[];
  sections: Section[];
}

function TwoFactorBadge() {
  const { t } = useTranslation("auth");
  return (
    <Badge variant="soft" title={t("twoFactorSetup.chipOn")}>
      2FA
    </Badge>
  );
}

function InvitationLink({ url, onClose }: { url: string; onClose: () => void }) {
  const { t } = useTranslation("auth");
  return (
    <div className="flex flex-col gap-4 py-4">
      <Alert>
        <AlertTitle>{t("members.linkTitle")}</AlertTitle>
        <AlertDescription>{t("members.linkText")}</AlertDescription>
      </Alert>
      <Input
        readOnly
        value={url}
        aria-label={t("members.link")}
        onFocus={(e) => e.target.select()}
      />
      <div className="flex justify-center gap-2">
        <Button
          variant="secondary"
          onClick={async () => {
            await copyText(url);
            notify(t("members.copied"));
          }}
        >
          {t("members.copy")}
        </Button>
        <Button variant="outline" onClick={onClose}>
          {t("members.done")}
        </Button>
      </div>
    </div>
  );
}

function AssistantAccess({
  companyId,
  companyName,
  assistantAccess,
}: Pick<Props, "companyId" | "companyName" | "assistantAccess">) {
  const { t } = useTranslation("settings", { keyPrefix: "connections" });
  const [confirm, dialog] = useConfirm();
  const [saving, setSaving] = useState(false);
  function change(enabled: boolean) {
    const apply = () =>
      new Promise<void>((resolve) => {
        setSaving(true);
        router.patch(
          "/settings/assistant-access/" + companyId,
          { enabled },
          {
            preserveScroll: true,
            onFinish: () => {
              setSaving(false);
              resolve();
            },
          },
        );
      });
    if (enabled) void apply();
    else
      confirm({
        title: t("disableTitle", { company: companyName }),
        description: t("disableText"),
        confirm: t("disable"),
        destructive: true,
        onConfirm: apply,
      });
  }
  return (
    <section className="pt-4">
      {dialog}
      <label className="flex items-center justify-between gap-3 font-bold">
        {t("companyAccess")}
        <Switch checked={assistantAccess} disabled={saving} onCheckedChange={change} />
      </label>
      <p className="mt-2 text-sm text-muted-foreground">{t("companyHint")}</p>
    </section>
  );
}
export default function Index({ members, roles, sections, ...company }: Props) {
  const { t } = useTranslation("auth");
  const [confirm, dialog] = useConfirm();
  const editor = useRecordEditor(
    members,
    members.find((m) => m.role === Role.Owner),
  );
  const member = editor.current;
  const [link, setLink] = useState<string>();
  const saved = (flash: FlashData, email: string) => {
    if (!editor.creating) return;
    editor.saved(flash);
    if (flash.invitation && !flash.invitation.emailed) {
      setLink(flash.invitation.url);
      return;
    }
    notify(t("members.invited", { email }));
  };
  return (
    <>
      <PageHeader title={t("members.title")} />
      {dialog}
      <SettingsSplit
        label={t("members.list")}
        selected={member?.id}
        items={members.map((m) => ({
          id: m.id,
          title: m.name || m.email,
          detail: [t(`members.roles.${m.role}`), m.pending && t("members.pending")]
            .filter(Boolean)
            .join(" · "),
          keywords: m.email,
          icon: <Initials name={m.name || m.email} />,
          onSelect: () => editor.pick(m.id),
        }))}
        add={{ label: t("members.invite"), active: editor.creating, onClick: editor.start }}
      >
        {link && <InvitationLink url={link} onClose={() => setLink(undefined)} />}
        {member && (
          <div className="mb-3 flex flex-wrap items-center gap-2">
            {member.two_factor_enabled && <TwoFactorBadge />}
            {member.pending && <Badge variant="secondary">{t("members.pending")}</Badge>}
          </div>
        )}
        {member?.role === Role.Owner ? (
          <SettingsDetail
            title={member.name || member.email}
            icon={<SettingsArt group={SettingsGroup.Personal} />}
            hint={member.name ? member.email : undefined}
          >
            <div>
              <Badge variant="soft">{t("members.roles.owner")}</Badge>
            </div>
            <AssistantAccess {...company} />
            <section aria-labelledby="ownership" className="mt-3 pt-4">
              <h2 id="ownership" className="mb-3 text-xl">
                {t("members.ownership.title")}
              </h2>
              <p className="mb-5 max-w-2xl text-sm text-muted-foreground">
                {t("members.ownership.text")}
              </p>
              <div className="flex flex-wrap gap-3">
                <ButtonLink variant="outline" href="/settings/ownership-transfers/create">
                  <ArrowRightLeftIcon data-icon="inline-start" className="text-primary" />
                  {t("members.ownership.transfer")}
                </ButtonLink>
              </div>
            </section>
          </SettingsDetail>
        ) : (
          <>
            <MemberForm
              key={member?.id ?? "new"}
              member={member}
              roles={roles}
              sections={sections}
              onDone={saved}
              onClose={editor.cancel}
            />
            {member && (
              <div className="mt-6 flex justify-end pt-4">
                <Button
                  variant="link-destructive"
                  size="inline"
                  aria-label={`${t("members.remove")} – ${member.email}`}
                  onClick={() =>
                    confirm({
                      title: t("members.removeTitle", { email: member.email }),
                      description: t("members.removeText"),
                      confirm: t("members.remove"),
                      destructive: true,
                      onConfirm: () =>
                        router.delete(`/settings/members/${member.id}`, { preserveScroll: true }),
                    })
                  }
                >
                  <Trash2Icon />
                  {t("members.remove")}
                </Button>
              </div>
            )}
          </>
        )}
      </SettingsSplit>
    </>
  );
}
