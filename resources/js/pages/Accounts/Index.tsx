import { passwordProtected } from "@/features/settings/lib/password-confirmation";
import { SettingsGroup } from "@/types/settings";
import { identityText, registrationIdentity, useIdentityTypes } from "@/lib/identities";
import { SettingsSplit, SettingsDetail } from "@/features/settings/components/settings-split";
import { SettingsArt } from "@/features/settings/components/settings-art";
import { useRecordEditor } from "@/features/settings/lib/pending-changes";
import { Link, router, useForm } from "@inertiajs/react";
import { useWorkspacePage } from "@/lib/workspace";
import { ButtonLink } from "@/components/common/button-link";
import { useAccess } from "@/features/navigation/lib/shell-props";
import { TriangleAlertIcon, Building2Icon, ChevronDownIcon, UsersIcon } from "@/components/icons";
import { useTranslation } from "react-i18next";

import { useConfirm } from "@/components/common/confirm";
import { PageHeader } from "@/components/layout/page";

import { Button } from "@/components/ui/button";
import { Initials } from "@/components/common/initials";
import { Badge } from "@/components/ui/badge";
import {
  NewAccountForm,
  type NewAccountOptions,
} from "@/features/auth/components/new-account-form";

import type { AccountChoice } from "@/types/shared";
import { Role, Section } from "@/types/shared";

interface Props extends NewAccountOptions {
  accounts: AccountChoice[];
}

export default function Index({
  accounts,
  vatModes,
  countryVatModes,
  smallBusinessCountries,
  countries,
  countryDefaults,
}: Props) {
  const { t } = useTranslation("auth");
  const [confirm, dialog] = useConfirm();
  const { t: ts } = useTranslation("settings");
  const access = useAccess();
  const form = useForm<{ account_id?: number; default?: boolean }>({});
  const choose = (data: { account_id: number; default?: boolean }) => {
    form.transform(() => data);
    form.put("/settings/current-account", { preserveScroll: true });
  };
  const leave = (url: string, options = {}) => {
    form.transform(() => ({}));
    form.delete(url, { ...options, preserveScroll: true });
  };
  const { url } = useWorkspacePage();
  const fromShortcut = new URLSearchParams(url.split("?")[1]).get("add") === "1";
  const editor = useRecordEditor(
    accounts,
    accounts.find((a) => a.current),
    fromShortcut || accounts.length === 0,
  );
  const current = editor.current;
  const registration = registrationIdentity(
    useIdentityTypes(),
    current?.identities,
    current?.country,
  );
  const clearShortcut = () => {
    if (fromShortcut)
      router.replace({ url: "/settings/accounts", preserveState: true, preserveScroll: true });
  };
  const close = () => {
    editor.cancel();
    clearShortcut();
  };
  return (
    <>
      {dialog}
      <PageHeader title={t("accounts.title")} />
      <SettingsSplit
        label={t("accounts.manage")}
        selected={current?.id}
        items={accounts.map((a) => ({
          id: a.id,
          title: a.name,
          detail: a.current ? t("accounts.current") : t(`members.roles.${a.role}`),
          icon: <Initials name={a.name} />,
          keywords: a.identities.map((identity) => identity.code).join(" ") || undefined,
          star: a.default ? t("accounts.isDefault") : undefined,
          onSelect: () => {
            editor.pick(a.id);
            clearShortcut();
          },
        }))}
        add={{ label: t("accounts.addTitle"), active: editor.creating, onClick: editor.start }}
      >
        {!current ? (
          <NewAccountForm
            vatModes={vatModes}
            countryVatModes={countryVatModes}
            smallBusinessCountries={smallBusinessCountries}
            countries={countries}
            countryDefaults={countryDefaults}
            onClose={close}
          />
        ) : (
          <SettingsDetail
            title={current.name}
            icon={<SettingsArt group={SettingsGroup.Business} />}
            hint={registration && identityText(registration)}
          >
            <div className="flex flex-wrap items-center gap-2">
              <Badge variant="soft">{t(`members.roles.${current.role}`)}</Badge>
              {current.current && <Badge>{t("accounts.current")}</Badge>}
              {current.default && <Badge variant="outline">{t("accounts.isDefault")}</Badge>}
            </div>
            {current.current && (access.sees(Section.Settings) || access.manageMembers) && (
              <div className="flex flex-wrap gap-3">
                {access.sees(Section.Settings) && (
                  <ButtonLink variant="outline" href="/settings/company">
                    <Building2Icon />
                    {ts("menu.billing.title")}
                  </ButtonLink>
                )}
                {access.manageMembers && (
                  <ButtonLink variant="outline" href="/settings/members">
                    <UsersIcon />
                    {ts("menu.members.title")}
                  </ButtonLink>
                )}
              </div>
            )}
            {(!current.current || !current.default || current.role !== Role.Owner) && (
              <div className="flex flex-wrap items-center gap-3">
                {!current.current && (
                  <Button
                    variant="secondary"
                    disabled={form.processing}
                    onClick={() => choose({ account_id: current.id })}
                  >
                    {t("accounts.switch")}
                  </Button>
                )}
                {!current.default && (
                  <Button
                    variant="outline"
                    disabled={form.processing}
                    onClick={() => choose({ account_id: current.id, default: true })}
                  >
                    {t("accounts.makeDefault")}
                  </Button>
                )}
                {current.role !== Role.Owner && (
                  <Button
                    variant="link-destructive"
                    disabled={form.processing}
                    onClick={() =>
                      confirm({
                        title: t("accounts.leaveTitle", { name: current.name }),
                        description: t("accounts.leaveText"),
                        confirm: t("accounts.leave"),
                        destructive: true,
                        onConfirm: () => leave(`/settings/accounts/${current.id}/membership`),
                      })
                    }
                  >
                    {t("accounts.leave")}
                  </Button>
                )}
              </div>
            )}
            {current.current && current.role === Role.Owner && (
              <details className="group mt-3 border-t">
                <summary className="flex cursor-pointer items-center gap-2 pt-5 text-sm font-medium wrap-anywhere text-muted-foreground hover:text-foreground">
                  <TriangleAlertIcon className="size-4.5 shrink-0 text-destructive" />
                  {t("closeAccount.warningTitle", { name: current.name })}
                  <ChevronDownIcon className="ml-auto size-4 shrink-0 group-open:rotate-180" />
                </summary>
                <div className="mt-4 flex flex-col items-start gap-5 @xl/detail:flex-row @xl/detail:items-center">
                  <div className="min-w-0 flex-1 text-sm text-muted-foreground">
                    <ul className="max-w-xl list-disc space-y-0.5 pl-5">
                      <li>{t("closeAccount.deletesAll")}</li>
                      <li>{t("closeAccount.users")}</li>
                      <li>{t("closeAccount.otherAccounts")}</li>
                    </ul>
                    <p className="mt-3">
                      {t("closeAccount.exportFirst")}{" "}
                      <Link href="/exports">{t("closeAccount.exports")}</Link>
                    </p>
                  </div>
                  <Button
                    variant="destructive"
                    disabled={form.processing}
                    onClick={() =>
                      confirm({
                        title: t("closeAccount.confirmTitle", { name: current.name }),
                        description: t("closeAccount.confirmText"),
                        confirm: t("closeAccount.submit"),
                        destructive: true,
                        onConfirm: () => leave("/settings/current-account", passwordProtected),
                      })
                    }
                  >
                    {t("closeAccount.submit")}
                  </Button>
                </div>
              </details>
            )}
          </SettingsDetail>
        )}
      </SettingsSplit>
    </>
  );
}
