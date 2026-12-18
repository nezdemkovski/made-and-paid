import type { ComponentProps, ReactElement, ReactNode } from "react";

type IconProps = ComponentProps<"svg">;
export type IconComponent = (props: IconProps) => ReactElement;

export const ink = "var(--icon-ink)";
export const paper = "var(--icon-paper)";
export const gold = "var(--icon-gold)";
export const peach = "var(--icon-peach)";
export const mint = "var(--icon-mint)";
export const lilac = "var(--icon-lilac)";
export const red = "var(--icon-red)";

export function glyph(art: ReactNode): IconComponent {
  return icon(art, "currentColor");
}

export function icon(art: ReactNode, stroke = ink): IconComponent {
  return function Icon(props) {
    return (
      <svg
        aria-hidden={
          props["aria-label"] || props["aria-labelledby"] || props.role ? undefined : true
        }
        width="24"
        height="24"
        viewBox="0 0 24 24"
        fill="none"
        stroke={stroke}
        strokeWidth={1.7}
        strokeLinecap="round"
        strokeLinejoin="round"
        {...props}
      >
        {art}
      </svg>
    );
  };
}
