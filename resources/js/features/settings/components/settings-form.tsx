import { useSettingsControls } from "@/features/settings/lib/pending-changes";
import {
  createContext,
  useCallback,
  useContext,
  useState,
  useEffect,
  useLayoutEffect,
  useRef,
  useId,
} from "react";
import { createPortal } from "react-dom";
import type { ReactNode } from "react";
import { useTranslation } from "react-i18next";
import { CheckIcon, Undo2Icon } from "@/components/icons";
import type { IconComponent } from "@/components/icons";

import { Alert, AlertDescription } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { FieldGroup } from "@/components/ui/field";
import { Spinner } from "@/components/ui/spinner";

export function SettingsSection({
  id,
  title,
  icon: Icon,
  children,
}: {
  id?: string;
  title: string;
  icon: IconComponent;
  children: ReactNode;
}) {
  return (
    <section aria-labelledby={id} className="min-w-0 scroll-mt-5">
      <h2 id={id} className="mb-4 flex items-center gap-3 text-xl font-bold tracking-tight">
        <span className="settings-mark">
          <Icon className="size-4.5" />
        </span>
        {title}
      </h2>
      <FieldGroup className="gap-4">{children}</FieldGroup>
    </section>
  );
}

const EditingContext = createContext<((editing: boolean) => void) | null>(null);

export function LiveSettingsEditor({ value, children }: { value: unknown; children: ReactNode }) {
  const { t } = useTranslation("settings");
  const revision = JSON.stringify(value);
  const [original, setOriginal] = useState<string | null>(null);
  const track = useCallback(
    (editing: boolean) => {
      setOriginal((current) => (editing ? (current ?? revision) : null));
    },
    [revision],
  );
  return (
    <>
      {original !== null && original !== revision && (
        <Alert>
          <AlertDescription>{t("changedElsewhere")}</AlertDescription>
        </Alert>
      )}
      <EditingContext key={original ?? revision} value={track}>
        {children}
      </EditingContext>
    </>
  );
}

interface SaveForm {
  processing: boolean;
  hasErrors?: boolean;
  isDirty: boolean;
  reset: () => void;
  clearErrors: () => void;
}

export function SettingsForm({
  form,
  label,
  onSave,
  onReset,
  children,
  className = "settings-stack",
  onDismiss,
  disabled = false,
  allowUnchanged = false,
}: {
  form: SaveForm;
  label?: string;
  onSave: (done: () => void) => void;
  onReset?: () => void;
  disabled?: boolean;
  allowUnchanged?: boolean;
  onDismiss?: () => void;
  className?: string;
  children: ReactNode;
}) {
  const { t } = useTranslation();
  const { t: ts } = useTranslation("settings");
  const id = useId();
  const element = useRef<HTMLFormElement>(null);
  const controls = useSettingsControls();
  const { isDirty, processing } = form;
  const track = useContext(EditingContext);
  useLayoutEffect(() => {
    track?.(isDirty || processing);
  }, [isDirty, processing, track]);
  const canSave = !processing && !disabled && (isDirty || allowUnchanged);
  const reset = () => {
    form.reset();
    form.clearErrors();
    element.current?.querySelectorAll<HTMLInputElement>('input[type="file"]').forEach((input) => {
      input.value = "";
    });
    onReset?.();
  };
  const save = (after?: () => void) => {
    if (!element.current?.reportValidity() || !canSave) return;
    onSave(() => {
      if (after) requestAnimationFrame(after);
    });
  };
  useLayoutEffect(() => {
    if (!controls) return;
    const { editor } = controls;
    editor.current = { dirty: isDirty, label, dismiss: onDismiss, processing, save, reset };
    return () => {
      editor.current = null;
    };
  });
  useEffect(() => {
    if (!isDirty) return;
    const warn = (event: BeforeUnloadEvent) => {
      event.preventDefault();
      event.returnValue = true;
    };
    window.addEventListener("beforeunload", warn);
    return () => window.removeEventListener("beforeunload", warn);
  }, [isDirty]);
  useEffect(() => {
    if (processing || !form.hasErrors) return;
    element.current?.querySelector<HTMLElement>('[aria-invalid="true"]')?.focus();
  }, [processing, form.hasErrors]);
  const cancel = onDismiss && (
    <Button
      type="button"
      variant="ghost"
      disabled={processing}
      onClick={() => {
        if (!controls || controls.canLeave(onDismiss)) onDismiss();
      }}
    >
      {t("actions.cancel")}
    </Button>
  );
  const submit = (
    <Button form={id} type="submit" variant="secondary" size="submit" disabled={!canSave}>
      {processing ? <Spinner data-icon="inline-start" /> : <CheckIcon />}
      {label ?? t("actions.save")}
    </Button>
  );
  const actions = (isDirty || processing) && (
    <div className="settings-save">
      {cancel}
      {isDirty && (
        <span
          role="status"
          className="hidden items-center gap-2 text-sm font-medium text-muted-foreground @2xl:flex"
        >
          <span className="size-2.5 rounded-full border border-ink bg-gold" />
          {ts("unsaved")}
        </span>
      )}
      {isDirty && (
        <Button
          variant="ghost"
          type="button"
          aria-label={ts("reset")}
          title={ts("reset")}
          disabled={processing}
          onClick={reset}
        >
          <Undo2Icon />
          <span className={onDismiss ? "hidden @2xl:inline" : "hidden @xs:inline"}>
            {ts("reset")}
          </span>
        </Button>
      )}
      {submit}
    </div>
  );
  return (
    <form
      id={id}
      ref={element}
      className={className}
      onSubmit={(event) => {
        event.preventDefault();
        save();
      }}
    >
      {children}
      {actions
        ? controls?.footer
          ? createPortal(actions, controls.footer)
          : actions
        : (onDismiss || allowUnchanged) && (
            <div className="flex flex-wrap items-center justify-end gap-3">
              {cancel}
              {allowUnchanged && submit}
            </div>
          )}
    </form>
  );
}
