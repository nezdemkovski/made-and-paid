import { Link } from "@inertiajs/react";
import { ChevronDownIcon, ListFilterIcon } from "@/components/icons";

import { Button } from "@/components/ui/button";
import {
  DropdownMenu,
  DropdownMenuTrigger,
  DropdownMenuContent,
  DropdownMenuItem,
} from "@/components/ui/dropdown-menu";
type ViewOption = {
  label: string;
  href: string;
  count?: number;
  active: boolean;
  detail?: string;
};

export function ViewFilter({ label, options }: { label: string; options: ViewOption[] }) {
  const current = options.find((option) => option.active);
  return (
    <DropdownMenu>
      <DropdownMenuTrigger
        render={<Button variant="outline" aria-label={`${label} · ${current?.label}`} />}
      >
        <ListFilterIcon />
        {current?.label} {current?.count}
        <ChevronDownIcon />
      </DropdownMenuTrigger>
      <DropdownMenuContent className="w-76 max-w-(--available-width) p-1.5">
        {options.map((option) => (
          <DropdownMenuItem
            key={option.href}
            render={<Link href={option.href} />}
            variant="navigation"
            aria-current={option.active ? "page" : undefined}
          >
            <span className="flex flex-col gap-0.5">
              <span>{option.label}</span>
              {option.detail && (
                <span className="text-sm text-muted-foreground">{option.detail}</span>
              )}
            </span>
            {!option.detail && option.count !== undefined && (
              <span className="ml-auto font-bold tabular-nums">{option.count}</span>
            )}
          </DropdownMenuItem>
        ))}
      </DropdownMenuContent>
    </DropdownMenu>
  );
}
