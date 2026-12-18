import { useForm } from "@inertiajs/react";
import { useTranslation } from "react-i18next";

import { DateInput } from "@/components/common/date-input";
import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { Field, FieldError, FieldLabel } from "@/components/ui/field";
import { Spinner } from "@/components/ui/spinner";

export function ResumeDialog({
  action,
  resumeOn,
  onClose,
}: {
  action: string;
  resumeOn: string;
  onClose: () => void;
}) {
  const { t } = useTranslation();
  const form = useForm({ next_occurrence_on: resumeOn });
  const submit = () => form.delete(action, { preserveScroll: true, onSuccess: onClose });

  return (
    <Dialog open onOpenChange={(open) => !open && onClose()}>
      <DialogContent className="sm:max-w-md">
        <form
          className="grid gap-4"
          onSubmit={(e) => {
            e.preventDefault();
            submit();
          }}
        >
          <DialogHeader>
            <DialogTitle>{t("resume.title")}</DialogTitle>
            <DialogDescription>{t("resume.hint")}</DialogDescription>
          </DialogHeader>
          <Field>
            <FieldLabel htmlFor="resumeOn">{t("resume.nextOn")}</FieldLabel>
            <DateInput
              id="resumeOn"
              className="w-44"
              value={form.data.next_occurrence_on}
              onChange={(e) => form.setData("next_occurrence_on", e.target.value)}
            />
            {form.errors.next_occurrence_on && (
              <FieldError>{form.errors.next_occurrence_on}</FieldError>
            )}
          </Field>
          <DialogFooter>
            <Button type="button" variant="ghost" onClick={onClose}>
              {t("actions.cancel")}
            </Button>
            <Button type="submit" disabled={form.processing}>
              {form.processing && <Spinner data-icon="inline-start" />}
              {t("resume.confirm")}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  );
}
