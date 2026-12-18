import { useEffect, useId, useRef, useState } from "react";
import type { ComponentProps, KeyboardEvent, ReactNode } from "react";
import {
  CheckCircle2Icon,
  CircleDashedIcon,
  EyeIcon,
  EyeOffIcon,
  LockKeyholeIcon,
} from "@/components/icons";
import { useTranslation } from "react-i18next";
import { cn } from "cn";

import { Field, FieldError, FieldLabel } from "@/components/ui/field";
import {
  InputGroup,
  InputGroupAddon,
  InputGroupButton,
  InputGroupInput,
} from "@/components/ui/input-group";
import type { Input } from "@/components/ui/input";

type Props = Omit<ComponentProps<typeof Input>, "type" | "ref"> & {
  spacious?: boolean;
  visibilityLabels?: { show: string; hide: string };
};

export function PasswordInput({
  className,
  spacious,
  visibilityLabels,
  minLength,
  onChange,
  onBlur,
  onKeyDown,
  onKeyUp,
  autoFocus,
  ...props
}: Props) {
  const { t } = useTranslation("auth");
  const [visible, setVisible] = useState(false);
  const visibilityLabel = visible
    ? (visibilityLabels?.hide ?? t("password.hide"))
    : (visibilityLabels?.show ?? t("password.show"));
  const [caps, setCaps] = useState(false);
  const [length, setLength] = useState(0);
  const ref = useRef<HTMLInputElement>(null);
  useEffect(() => {
    const form = ref.current?.form;
    if (!form) return;
    const mask = () => setVisible(false);
    const reset = () => {
      mask();
      setLength(0);
    };
    form.addEventListener("submit", mask);
    form.addEventListener("reset", reset);
    return () => {
      form.removeEventListener("submit", mask);
      form.removeEventListener("reset", reset);
    };
  }, []);
  const hint = useId();
  const count = typeof props.value === "string" ? Array.from(props.value).length : length;
  const enough = !!minLength && count >= minLength;
  const trackCaps = (event: KeyboardEvent<HTMLInputElement>) =>
    setCaps(event.getModifierState("CapsLock"));
  const toggle = () => {
    const element = ref.current;
    if (!element) return;
    const start = element.selectionStart;
    const end = element.selectionEnd;
    setVisible((v) => !v);
    element.focus({ preventScroll: true });
    if (start !== null && end !== null) element.setSelectionRange(start, end);
  };
  return (
    <div className={cn("flex min-w-0 flex-1 flex-col gap-2", className)}>
      <InputGroup className={spacious ? "h-12" : undefined}>
        {spacious && (
          <InputGroupAddon>
            <LockKeyholeIcon />
          </InputGroupAddon>
        )}
        <InputGroupInput
          {...props}
          ref={ref}
          data-password=""
          autoCapitalize="off"
          autoCorrect="off"
          spellCheck={false}
          autoFocus={
            autoFocus &&
            typeof window !== "undefined" &&
            !window.matchMedia("(pointer:coarse)").matches
          }
          minLength={minLength}
          type={visible ? "text" : "password"}
          aria-describedby={
            [props["aria-describedby"], minLength || caps ? hint : null]
              .filter(Boolean)
              .join(" ") || undefined
          }
          onKeyDown={(e) => {
            trackCaps(e);
            onKeyDown?.(e);
          }}
          onKeyUp={(e) => {
            trackCaps(e);
            onKeyUp?.(e);
          }}
          onBlur={(e) => {
            setCaps(false);
            onBlur?.(e);
          }}
          onChange={(e) => {
            if (minLength) setLength(Array.from(e.target.value).length);
            onChange?.(e);
          }}
        />
        <InputGroupAddon align="inline-end">
          <InputGroupButton
            type="button"
            variant="ghost-muted"
            size={spacious ? "reveal" : "icon-sm"}
            aria-label={visibilityLabel}
            aria-controls={props.id}
            title={visibilityLabel}
            onMouseDown={(e) => e.preventDefault()}
            onClick={toggle}
          >
            {visible ? <EyeOffIcon /> : <EyeIcon />}
          </InputGroupButton>
        </InputGroupAddon>
      </InputGroup>
      {(minLength || caps) && (
        <div
          id={hint}
          className="flex flex-wrap items-center gap-x-3 gap-y-1 text-sm text-muted-foreground"
          aria-live="polite"
        >
          {minLength && (
            <span className="inline-flex items-center gap-1.5">
              {enough ? (
                <CheckCircle2Icon className="size-4 shrink-0 fill-mint text-ink" />
              ) : (
                <CircleDashedIcon className="size-4 shrink-0" />
              )}
              {t("password.minimum", { min: minLength })}
            </span>
          )}
          {caps && <strong className="rounded bg-gold px-2 text-ink">{t("password.caps")}</strong>}
        </div>
      )}
    </div>
  );
}

export function PasswordField({
  label,
  error,
  extra,
  ...props
}: Props & { label: string; error?: string; extra?: ReactNode }) {
  const id = useId();
  return (
    <Field data-invalid={!!error}>
      <div className="flex flex-wrap items-center justify-between gap-2">
        <FieldLabel htmlFor={props.id}>{label}</FieldLabel>
        {extra}
      </div>
      <PasswordInput
        spacious
        {...props}
        aria-invalid={!!error}
        aria-describedby={error ? id : undefined}
      />
      {error && <FieldError id={id}>{error}</FieldError>}
    </Field>
  );
}
