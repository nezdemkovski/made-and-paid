import { cn } from "cn";

const colors = ["bg-peach", "bg-mint", "bg-lilac", "bg-secondary"];

export function Initials({ name }: { name: string }) {
  const words = name.trim().split(/\s+/);
  const letters = words
    .slice(0, 2)
    .map((w) => w.charAt(0))
    .join("")
    .toUpperCase();
  return (
    <span
      aria-hidden
      className={cn(
        "inline-grid size-9 shrink-0 place-items-center rounded-full border border-ink/20 font-heading text-sm font-bold tracking-tight text-ink",
        colors[
          Array.from(name).reduce((sum, letter) => sum + letter.charCodeAt(0), 0) % colors.length
        ],
      )}
    >
      {letters || "—"}
    </span>
  );
}
