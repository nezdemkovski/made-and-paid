import { FilterMode } from "@/features/lists/components/filter-mode";
import type { ReactNode } from "react";
import { useState } from "react";
import { ChevronRightIcon, XIcon } from "@/components/icons";
import { useTranslation } from "react-i18next";

import { Button } from "@/components/ui/button";
import { ButtonGroup } from "@/components/ui/button-group";
import { Checkbox } from "@/components/ui/checkbox";
import {
  Command,
  CommandEmpty,
  CommandGroup,
  CommandInput,
  CommandItem,
  CommandList,
} from "@/components/ui/command";
import { Popover, PopoverContent, PopoverTrigger } from "@/components/ui/popover";
import { RadioGroup, RadioGroupItem } from "@/components/ui/radio-group";
import { cn } from "cn";

export type FilterOption = {
  value: string;
  label: ReactNode;
  keywords?: string[];
  hint?: ReactNode;
};

type FilterBody = (close: () => void) => ReactNode;

function FilterContent({ body, close }: { body: FilterBody; close: () => void }) {
  return body(close);
}

export function ListFilter({
  icon,
  label,
  applied,
  clearLabel,
  onClear,
  children,
  className,
}: {
  icon: ReactNode;
  label: string;
  applied?: ReactNode;
  clearLabel: string;
  onClear: () => void;
  children: FilterBody;
  className?: string;
}) {
  const [open, setOpen] = useState(false);
  const on = applied !== undefined;
  const variant = on ? "soft" : "outline";
  const trigger = (
    <PopoverTrigger render={<Button variant={variant} size="sm" />}>
      <span className={cn("flex items-center gap-1.5", on && "text-muted-foreground")}>
        <span className="flex text-muted-foreground">{icon}</span>
        {label}
      </span>
      {on && (
        <span className="flex h-full max-w-48 items-center border-l border-primary/20 pl-2">
          <span className="truncate">{applied}</span>
        </span>
      )}
    </PopoverTrigger>
  );
  return (
    <Popover open={open} onOpenChange={setOpen}>
      <ButtonGroup>
        {trigger}
        {on && (
          <Button variant="soft" size="icon-sm" aria-label={clearLabel} onClick={onClear}>
            <XIcon />
          </Button>
        )}
      </ButtonGroup>
      <PopoverContent align="start" className={cn("w-64 gap-0 p-0", className)}>
        <FilterContent body={children} close={() => setOpen(false)} />
      </PopoverContent>
    </Popover>
  );
}

export function FilterOptions({
  options,
  selected,
  onSelect,
  searchPlaceholder,
  onSearch,
  loading,
  mode = FilterMode.Single,
}: {
  options: FilterOption[];
  selected?: string | string[];
  onSelect: (value: string) => void;
  searchPlaceholder?: string;
  onSearch?: (value: string) => void;
  loading?: boolean;
  mode?: FilterMode;
}) {
  const { t } = useTranslation();
  const on = (v: string) => (Array.isArray(selected) ? selected.includes(v) : selected === v);
  const indicator = (v: string) =>
    mode === FilterMode.Multiple ? (
      <Checkbox checked={on(v)} tabIndex={-1} aria-hidden className="pointer-events-none" />
    ) : mode === FilterMode.Radio ? (
      <RadioGroupItem value={v} tabIndex={-1} aria-hidden className="pointer-events-none" />
    ) : null;
  const items = (
    <CommandGroup>
      {options.map((o) => (
        <CommandItem
          key={o.value}
          value={o.value}
          keywords={o.keywords}
          data-checked={mode === FilterMode.Single && on(o.value)}
          aria-checked={mode === FilterMode.Single ? undefined : on(o.value)}
          onSelect={onSelect}
        >
          {indicator(o.value)}
          <span className="min-w-0 flex-1 truncate">{o.label}</span>
          {o.hint !== undefined && (
            <span className="text-xs text-muted-foreground tabular-nums">{o.hint}</span>
          )}
        </CommandItem>
      ))}
    </CommandGroup>
  );
  return (
    <Command shouldFilter={!onSearch}>
      {searchPlaceholder && (
        <CommandInput placeholder={searchPlaceholder} onValueChange={onSearch} />
      )}
      <CommandList>
        <CommandEmpty>{loading ? t("actions.loading") : t("filters.noOptions")}</CommandEmpty>
        {mode === FilterMode.Radio ? (
          <RadioGroup value={typeof selected === "string" ? selected : null} className="gap-0">
            {items}
          </RadioGroup>
        ) : (
          items
        )}
      </CommandList>
    </Command>
  );
}

export type MoreFilter = {
  key: string;
  icon: ReactNode;
  label: string;
  body: FilterBody;
  className?: string;
};

export function MoreFilters({
  icon,
  label,
  filters,
  footer,
}: {
  icon: ReactNode;
  label: string;
  filters: MoreFilter[];
  footer?: ReactNode;
}) {
  const [open, setOpen] = useState(false);
  return (
    <Popover open={open} onOpenChange={setOpen}>
      <PopoverTrigger render={<Button variant="outline" size="sm" />}>
        <span className="flex text-muted-foreground">{icon}</span>
        {label}
      </PopoverTrigger>
      <PopoverContent align="start" className="w-64 gap-0 p-1.5">
        {filters.map((f) => (
          <Popover key={f.key}>
            <PopoverTrigger
              openOnHover
              delay={60}
              render={<Button variant="ghost" size="sm" className="w-full justify-start" />}
            >
              <span className="flex text-muted-foreground">{f.icon}</span>
              <span className="flex-1 text-left">{f.label}</span>
              <ChevronRightIcon />
            </PopoverTrigger>
            <PopoverContent
              side="right"
              align="start"
              alignOffset={-6}
              sideOffset={8}
              className={cn("w-64 gap-0 p-0", f.className)}
            >
              <FilterContent body={f.body} close={() => setOpen(false)} />
            </PopoverContent>
          </Popover>
        ))}
        {footer && (
          <>
            <div className="-mx-1.5 my-1.5 h-px bg-border" />
            {footer}
          </>
        )}
      </PopoverContent>
    </Popover>
  );
}
