import { cn } from "cn";
import type { ReactNode } from "react";
import { Link } from "@inertiajs/react";
import type { InertiaLinkProps } from "@inertiajs/react";
import { EllipsisIcon } from "@/components/icons";

import { Button, buttonVariants } from "@/components/ui/button";
import { DropdownMenu, DropdownMenuTrigger } from "@/components/ui/dropdown-menu";

const tile = (primary?: boolean) =>
  cn(buttonVariants({ variant: primary ? "secondary" : "action", size: "action" }));

interface TileProps {
  icon: ReactNode;
  label: ReactNode;
  primary?: boolean;
}

function TileContent({ icon, label }: Pick<TileProps, "icon" | "label">) {
  return (
    <>
      {icon}
      <span className="text-sm leading-tight">{label}</span>
    </>
  );
}

export function ActionTiles({ children }: { children: ReactNode }) {
  return (
    <ul className="flex flex-wrap items-start gap-2 in-[aside]:grid in-[aside]:grid-cols-2 in-[aside]:items-stretch in-[aside]:[&>li>*]:h-full">
      {children}
    </ul>
  );
}

export function ActionTile({
  icon,
  label,
  primary,
  ...props
}: TileProps & Omit<React.ComponentProps<typeof Button>, "variant" | "size" | "children">) {
  return (
    <li className={cn("col-span-full", primary && "order-first")}>
      <Button variant={primary ? "secondary" : "action"} size="action" {...props}>
        <TileContent icon={icon} label={label} />
      </Button>
    </li>
  );
}

export function ActionTileLink({
  icon,
  label,
  primary,
  ...props
}: TileProps & Omit<InertiaLinkProps, "className" | "children" | "label">) {
  return (
    <li className={primary ? "order-first col-span-full" : undefined}>
      <Link className={tile(primary)} {...props}>
        <TileContent icon={icon} label={label} />
      </Link>
    </li>
  );
}

export function ActionTileAnchor({
  icon,
  label,
  primary,
  ...props
}: TileProps & Omit<React.ComponentProps<"a">, "className" | "children">) {
  return (
    <li className={primary ? "order-first col-span-full" : undefined}>
      <a className={tile(primary)} {...props}>
        <TileContent icon={icon} label={label} />
      </a>
    </li>
  );
}

export function ActionMenu({
  label,
  "aria-label": ariaLabel,
  children,
}: {
  label: ReactNode;
  "aria-label"?: string;
  children: ReactNode;
}) {
  return (
    <li>
      <DropdownMenu>
        <DropdownMenuTrigger
          render={<Button variant="action" size="action" aria-label={ariaLabel} />}
        >
          <TileContent icon={<EllipsisIcon />} label={label} />
        </DropdownMenuTrigger>
        {children}
      </DropdownMenu>
    </li>
  );
}
