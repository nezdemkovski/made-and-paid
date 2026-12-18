import { SettingsGroup } from "@/types/settings";
import { SettingsDetail } from "@/features/settings/components/settings-split";
import { SettingsArt } from "@/features/settings/components/settings-art";
import type { VisitOptions } from "@inertiajs/core";
import type { FlashData } from "@/types/flash";
import { useForm } from "@inertiajs/react";
import { useTranslation } from "react-i18next";

import { FormRow } from "@/components/common/form-row";
import { Segmented } from "@/components/common/segmented";
import { Alert, AlertDescription } from "@/components/ui/alert";

import { FieldError, FieldGroup } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { SettingsForm } from "@/features/settings/components/settings-form";
import { Switch } from "@/components/ui/switch";
import type { Member } from "@/types/members";
import type { Section } from "@/types/shared";
import { FormMethod, Role } from "@/types/shared";

interface Values {
  email: string;
  role: Role;
  sections: Section[];
}

const ACCOUNTANT: Role = Role.Accountant;
const WRITE: Role = Role.Write;

export function MemberForm({
  member,
  roles,
  sections: grantable,
  onDone,
  onClose,
}: {
  member?: Member;
  roles: Role[];
  sections: Section[];
  onDone: (flash: FlashData, email: string) => void;
  onClose: () => void;
}) {
  const { t } = useTranslation("auth");
  const form = useForm<Values>(FormMethod.Post, "/settings/members", {
    email: "",
    role: member?.role ?? roles.find((r) => r === Role.Read) ?? roles[0]!,
    sections: member ? member.sections : [...grantable],
  });
  const { data, errors } = form;
  const toggle = (s: Section, on: boolean) =>
    form.setData(
      "sections",
      on
        ? grantable.filter((x) => x === s || data.sections.includes(x))
        : data.sections.filter((x) => x !== s),
    );
  const fixed = data.role === WRITE ? t("members.access.write") : t("members.access.read");
  return (
    <SettingsForm
      onDismiss={member ? undefined : onClose}
      form={form}
      label={member ? t("members.save") : t("members.send")}
      className="min-w-0"
      onSave={(done) => {
        const options: VisitOptions = {
          preserveScroll: true,
          onSuccess: (page) => {
            onDone(page.flash, data.email);
            if (member || !page.flash.invitation || page.flash.invitation.emailed) done();
          },
        };
        if (member) {
          form.transform(({ role, sections }) => ({ role, sections }));
          form.put(`/settings/members/${member.id}`, options);
        } else {
          form.post("/settings/members", options);
        }
      }}
    >
      <SettingsDetail
        icon={<SettingsArt group={member ? SettingsGroup.Personal : SettingsGroup.Mail} />}
        title={member ? t("members.editFor", { email: member.email }) : t("members.invite")}
        hint={member ? undefined : t("members.inviteHint")}
      >
        <FieldGroup className="gap-4">
          {!member && (
            <FormRow label={t("members.email")} htmlFor="member-email" required>
              <Input
                id="member-email"
                type="email"
                required
                aria-invalid={!!errors.email}
                value={data.email}
                onChange={(e) => form.setData("email", e.target.value)}
                onBlur={() => {
                  if (data.email) form.validate("email");
                }}
              />
              {errors.email && <FieldError className="w-full">{errors.email}</FieldError>}
            </FormRow>
          )}
          <FormRow label={t("members.role")}>
            <Segmented
              aria-label={t("members.role")}
              value={data.role}
              onChange={(role) =>
                form.setData((d) => ({
                  ...d,
                  role,
                  sections:
                    role !== ACCOUNTANT && d.sections.length === 0 ? [...grantable] : d.sections,
                }))
              }
              options={roles.map((r) => ({ value: r, label: t(`members.roles.${r}`) }))}
            />
            {errors.role && <FieldError className="w-full">{errors.role}</FieldError>}
          </FormRow>
          {data.role === ACCOUNTANT ? (
            <Alert>
              <AlertDescription>{t("members.accountantNote")}</AlertDescription>
            </Alert>
          ) : (
            <FormRow label={t("members.forSection")}>
              <ul className="flex w-full flex-col gap-2">
                {grantable.map((s) => (
                  <li key={s} className="flex items-center justify-between gap-4">
                    <Label htmlFor={`section-${s}`}>{t(`members.sections.${s}`)}</Label>
                    <Switch
                      id={`section-${s}`}
                      aria-label={t(`members.sections.${s}`)}
                      checked={data.sections.includes(s)}
                      onCheckedChange={(on) => toggle(s, on)}
                    />
                  </li>
                ))}
                <li className="flex items-center justify-between gap-4">
                  <span>{t("members.sections.contacts")}</span>
                  <span className="font-bold">{fixed}</span>
                </li>
                <li className="flex items-center justify-between gap-4">
                  <span>{t("members.sections.settings")}</span>
                  <span className="font-bold">{fixed}</span>
                </li>
              </ul>
              {errors.sections && <FieldError className="w-full">{errors.sections}</FieldError>}
            </FormRow>
          )}
        </FieldGroup>
      </SettingsDetail>
    </SettingsForm>
  );
}
