import { ChevronDownIcon, EllipsisIcon } from "@/components/icons";
import { useTranslation } from "react-i18next";

import { Button } from "@/components/ui/button";
import { ButtonGroup } from "@/components/ui/button-group";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import { Spinner } from "@/components/ui/spinner";
import { TaxNumberDueIssue } from "@/features/settings/components/tax-number-due";
import type { InvoiceNextStep } from "@/types/invoices";

export function InvoiceFormActions({
  submitLabel,
  pending,
  onSubmit,
  onDraft,
  onPreview,
  nextSteps,
  onSubmitAndContinue,
  taxNumberWarning,
}: {
  submitLabel: string;
  pending: boolean;
  onSubmit: () => void;
  onDraft?: () => void;
  onPreview?: () => void;
  nextSteps?: InvoiceNextStep[];
  onSubmitAndContinue?: (step: InvoiceNextStep) => void;
  taxNumberWarning?: boolean;
}) {
  const split = nextSteps && onSubmitAndContinue && nextSteps.length > 0;
  const { t } = useTranslation("invoices");
  return (
    <div className="flex flex-wrap items-center justify-between gap-2 sm:justify-end sm:gap-4">
      {taxNumberWarning && <TaxNumberDueIssue className="basis-full" />}
      {onDraft && (
        <Button
          type="button"
          variant="link-muted"
          size="inline"
          onClick={onDraft}
          disabled={pending}
        >
          {t("form.saveDraft")}
        </Button>
      )}
      {onPreview && (
        <Button
          type="button"
          variant="link-muted"
          size="inline"
          onClick={onPreview}
          disabled={pending}
        >
          {t("form.preview")}
        </Button>
      )}
      <ButtonGroup shape="submit">
        <Button
          type="button"
          variant="secondary"
          size="submit"
          disabled={pending}
          onClick={onSubmit}
        >
          {pending && <Spinner data-icon="inline-start" />}
          {submitLabel}
        </Button>
        {split ? (
          <DropdownMenu>
            <DropdownMenuTrigger
              render={
                <Button
                  type="button"
                  variant="secondary"
                  size="submit"
                  aria-label={t("form.submitThen", { label: submitLabel })}
                  disabled={pending}
                />
              }
            >
              <ChevronDownIcon />
            </DropdownMenuTrigger>
            <DropdownMenuContent align="end">
              <DropdownMenuGroup>
                {nextSteps.map((step) => (
                  <DropdownMenuItem key={step} onClick={() => onSubmitAndContinue(step)}>
                    {t(`form.nextStep.${step}`)}
                  </DropdownMenuItem>
                ))}
              </DropdownMenuGroup>
            </DropdownMenuContent>
          </DropdownMenu>
        ) : (
          onDraft && (
            <DropdownMenu>
              <DropdownMenuTrigger
                render={
                  <Button
                    type="button"
                    variant="secondary"
                    size="submit"
                    aria-label={t("form.moreActions")}
                  />
                }
              >
                <EllipsisIcon />
              </DropdownMenuTrigger>
              <DropdownMenuContent align="end">
                <DropdownMenuGroup>
                  <DropdownMenuItem onClick={onDraft}>{t("form.saveDraft")}</DropdownMenuItem>
                </DropdownMenuGroup>
              </DropdownMenuContent>
            </DropdownMenu>
          )
        )}
      </ButtonGroup>
    </div>
  );
}
