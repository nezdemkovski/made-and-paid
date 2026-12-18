import { Hotkeys } from "@/features/navigation/lib/hotkeys";
import { useHotkey } from "@tanstack/react-hotkeys";
import { useRef } from "react";
import { SearchIcon } from "@/components/icons";

import { InputGroup, InputGroupAddon, InputGroupInput } from "@/components/ui/input-group";
import { Kbd } from "@/components/ui/kbd";
import { useDebouncedInput } from "@/lib/use-debounced";

export function ListSearch({
  query,
  visit,
  label,
  placeholder,
  autoFocus,
  shortcut,
  className,
}: {
  query?: string;
  visit: (patch: { q?: string }) => void;
  label: string;
  placeholder?: string;
  autoFocus?: boolean;
  shortcut?: boolean;
  className?: string;
}) {
  const [value, setValue] = useDebouncedInput(query ?? "", (next) =>
    visit({ q: next.trim() || undefined }),
  );
  const input = useRef<HTMLInputElement>(null);
  useHotkey(Hotkeys.Search, () => input.current?.focus(), {
    enabled: !!shortcut,
    ignoreDefaultPrevented: true,
  });

  return (
    <InputGroup className={className}>
      <InputGroupAddon>
        <SearchIcon />
      </InputGroupAddon>
      <InputGroupInput
        ref={input}
        autoFocus={autoFocus}
        type="search"
        aria-label={label}
        placeholder={placeholder ?? label}
        value={value}
        onChange={(event) => setValue(event.target.value)}
      />
      {shortcut && (
        <InputGroupAddon align="inline-end" className="hidden sm:flex">
          <Kbd>{Hotkeys.Search.defaultHotkey}</Kbd>
        </InputGroupAddon>
      )}
    </InputGroup>
  );
}
