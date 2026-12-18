import { useShellProps } from "@/features/navigation/lib/shell-props";
import { Link, router, useForm } from "@inertiajs/react";
import { Cat } from "@/components/layout/cats";
import { BellIcon, WalletCardsIcon, SettingsIcon } from "@/components/icons";
import { Trans, useTranslation } from "react-i18next";

import { SettingsForm } from "@/features/settings/components/settings-form";
import { useCanLeave } from "@/features/settings/lib/pending-changes";
import { PageHeader } from "@/components/layout/page";
import { Label } from "@/components/ui/label";
import { Switch } from "@/components/ui/switch";

import { NotificationCategory, type NotificationSettings } from "@/types/notifications";

const symbols = {
  [NotificationCategory.UnpairedPayments]: WalletCardsIcon,
  [NotificationCategory.Reminders]: BellIcon,
  [NotificationCategory.Others]: SettingsIcon,
};

interface Props {
  settings: NotificationSettings;
}

export default function Show({ settings }: Props) {
  const { t } = useTranslation("settings");
  const { account } = useShellProps();
  const canLeave = useCanLeave();
  const all = settings.categories.flatMap((c) => c.groups);
  const form = useForm({ enabled: Object.fromEntries(all.map((g) => [g.group, g.email])) });
  const save = (done: () => void) => {
    const changes = all
      .filter((g) => g.email !== form.data.enabled[g.group])
      .map(({ group }) => ({ group, email: form.data.enabled[group] }));
    if (!changes.length) return;
    form.transform(() => ({ changes }));
    form.put("/settings/notifications", { preserveScroll: true, onSuccess: done });
  };
  return (
    <>
      <PageHeader title={t("notifications.title")} />
      <SettingsForm form={form} onSave={save}>
        <div className="flex items-center justify-between gap-4">
          <div className="flex min-w-0 flex-col gap-1 wrap-anywhere">
            <strong className="text-xl tracking-tight">{account?.name}</strong>
            <p>{t("notifications.intro", { email: settings.email })}</p>
            <p className="text-sm">
              <Trans
                t={t}
                i18nKey="notifications.extra"
                components={{
                  stats: (
                    <Link
                      href="/settings/user#user-personal"
                      onBefore={() => canLeave(() => router.visit("/settings/user#user-personal"))}
                    />
                  ),
                }}
              />
            </p>
          </div>
          <img
            src={Cat.Inbox}
            width="540"
            height="360"
            alt=""
            className="-my-3 hidden w-36 shrink-0 sm:block"
          />
        </div>
        <div className="grid items-start gap-7 md:grid-cols-2 md:gap-x-10">
          {settings.categories.map(({ category, groups }) => {
            const Icon = symbols[category];
            return (
              <fieldset
                key={category}
                className="min-w-0 md:last:col-start-2 md:last:row-span-2 md:last:row-start-1"
              >
                <legend className="float-left mb-2 flex w-full items-center gap-3 font-heading text-xl font-bold tracking-tight">
                  <span className="settings-mark">
                    <Icon className="size-4.5" />
                  </span>
                  {t(`notifications.categories.${category}`)}
                </legend>
                <ul className="clear-both">
                  {groups.map(({ group }) => {
                    const label = t(`notifications.groups.${group}`);

                    return (
                      <li key={group} className="settings-row flex items-center gap-2">
                        <Label
                          className="min-h-11 flex-1 cursor-pointer"
                          htmlFor={`email-${group}`}
                        >
                          <span className="py-2">{label}</span>
                        </Label>
                        <span className="flex flex-none">
                          <Switch
                            id={`email-${group}`}
                            aria-label={t("notifications.switchLabel", { label })}
                            checked={form.data.enabled[group] ?? false}
                            disabled={form.processing}
                            onCheckedChange={(checked) =>
                              form.setData("enabled", { ...form.data.enabled, [group]: checked })
                            }
                          />
                        </span>
                      </li>
                    );
                  })}
                </ul>
              </fieldset>
            );
          })}
        </div>
      </SettingsForm>
    </>
  );
}
