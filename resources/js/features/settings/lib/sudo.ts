import { router } from "@inertiajs/react";
import { useTranslation } from "react-i18next";

import { useConfirm, type Confirmation } from "@/components/common/confirm";
import { useShellProps } from "@/features/navigation/lib/shell-props";

export const usePasswordConfirmed = () => useShellProps().auth.password_confirmed;

export function whenPasswordConfirmed(then: () => void, expired?: () => void) {
  router.reload({
    only: ["auth"],
    onSuccess: (page) => {
      if (page.props.auth.password_confirmed) then();
      else expired?.();
    },
  });
}

export function useProtectedSettings() {
  const { t } = useTranslation("settings");
  const [ask, dialog] = useConfirm();
  const confirm = (question: Confirmation) =>
    ask({
      ...question,
      verifyPassword: true,
      onConfirm: () => whenPasswordConfirmed(question.onConfirm, () => confirm(question)),
    });
  const save = (label: string, submit: () => void) =>
    whenPasswordConfirmed(submit, () =>
      confirm({ title: t("confirmLeave"), confirm: label, onConfirm: submit }),
    );
  return { confirm, save, dialog };
}
