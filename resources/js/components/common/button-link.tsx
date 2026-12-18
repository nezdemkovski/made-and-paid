import { Link } from "@inertiajs/react";
import type { InertiaLinkProps } from "@inertiajs/react";
import type { VariantProps } from "class-variance-authority";

import { buttonVariants } from "@/components/ui/button";
import { cn } from "cn";

type ButtonStyle = VariantProps<typeof buttonVariants>;

export function ButtonLink({
  variant,
  size,
  className,
  ...props
}: Omit<InertiaLinkProps, "size"> & ButtonStyle) {
  return <Link className={cn(buttonVariants({ variant, size }), className)} {...props} />;
}

export function ButtonAnchor({
  variant,
  size,
  className,
  ...props
}: React.ComponentProps<"a"> & ButtonStyle) {
  return <a className={cn(buttonVariants({ variant, size }), className)} {...props} />;
}
