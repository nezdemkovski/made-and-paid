import { writeScope } from "@/lib/assistant-permissions";
import { useTranslation } from "react-i18next";
import { Switch } from "@/components/ui/switch";

export function ConnectionPermissions({
  scopes,
  selected,
  onChange,
  disabled,
}: {
  scopes: string[];
  selected: string[];
  onChange: (scopes: string[]) => void;
  disabled?: boolean;
}) {
  const { t } = useTranslation("auth");
  const reads = scopes.filter((s) => !writeScope(s));
  const writes = scopes.filter(writeScope);
  function toggle(group: string[], enabled: boolean) {
    onChange(scopes.filter((s) => (group.includes(s) ? enabled : selected.includes(s))));
  }
  return (
    <div className="grid items-start gap-4 md:grid-cols-[repeat(auto-fit,minmax(min(100%,17rem),1fr))]">
      {[reads, writes].map(
        (group, i) =>
          group.length > 0 && (
            <fieldset
              key={i}
              disabled={disabled}
              className="min-w-0 overflow-hidden rounded-xl border wrap-anywhere"
            >
              <legend className="sr-only">
                {t(i ? "connection.changes" : "connection.reading")}
              </legend>
              <div className="flex items-center justify-between gap-2 bg-surface px-3 py-2 text-sm font-bold">
                {t(i ? "connection.changes" : "connection.reading")}
                {group.length > 1 && (
                  <button
                    className="scroll-mb-32 cursor-pointer text-xs text-primary hover:link-mark hover:text-foreground"
                    type="button"
                    onClick={() => toggle(group, !group.every((s) => selected.includes(s)))}
                  >
                    {t(
                      group.every((s) => selected.includes(s))
                        ? "connection.clear"
                        : "connection.selectAll",
                    )}
                  </button>
                )}
              </div>
              {group.map((scope) => (
                <label
                  key={scope}
                  className="flex scroll-mb-32 cursor-pointer items-center justify-between gap-3 border-t px-3 py-2.5 text-sm"
                >
                  {t(`connection.scopes.${scope.replace(":", "_")}`, { defaultValue: scope })}
                  <Switch
                    size="sm"
                    checked={selected.includes(scope)}
                    disabled={disabled}
                    onCheckedChange={(v) => toggle([scope], v)}
                  />
                </label>
              ))}
            </fieldset>
          ),
      )}
    </div>
  );
}
