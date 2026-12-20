import { useWorkspacePage } from "@/lib/workspace";
import { Button } from "@/components/ui/button";
import { SearchIcon, RefreshCwIcon } from "@/components/icons";
import { useState } from "react";
import { useTranslation } from "react-i18next";

import { Input } from "@/components/ui/input";
import { Spinner } from "@/components/ui/spinner";
import { companyValues, type ContactValues } from "@/features/subjects/lib/contact-values";
import { lookupError, lookupValue, problemMessage, useLookup, useReload } from "@/lib/lookups";
import { notifyError } from "@/lib/notify";
import type { ContactFormProps, RegistryCompany } from "@/types/contacts";
import type { Lookup } from "@/types/shared";

type OnPick = (values: Partial<ContactValues>) => void;

function useRegistryLookup(onPick: OnPick) {
  const { reloading: loading, reload } = useReload();
  const pick = (registrationNo: string) => {
    reload(
      "registryCompany",
      { registration: registrationNo },
      {
        onSuccess: (page) => {
          const found = page.props.registryCompany as Lookup<RegistryCompany> | null;
          const problem = lookupError(found);
          if (problem) notifyError(problemMessage(problem));
          const company = lookupValue(found);
          if (company) onPick(companyValues(company));
        },
      },
    );
  };

  return { loading, pick };
}

export function RegistryButton({
  registrationNo,
  onPick,
}: {
  registrationNo: string | null;
  onPick: OnPick;
}) {
  const { t } = useTranslation("subjects");
  const { loading, pick } = useRegistryLookup(onPick);
  return (
    <Button
      type="button"
      variant="outline"
      size="sm"
      onClick={() => registrationNo && pick(registrationNo)}
      disabled={loading || !registrationNo}
    >
      {loading ? (
        <Spinner data-icon="inline-start" />
      ) : (
        <RefreshCwIcon data-icon="inline-start" className="text-primary" />
      )}
      {t("loadFromAres")}
    </Button>
  );
}

export function RegistryLookup({ onPick }: { onPick: OnPick }) {
  const { t } = useTranslation("subjects");
  const { registrySuggestions } = useWorkspacePage<ContactFormProps>().props;
  const [q, setQ] = useState("");
  const { loading, pick } = useRegistryLookup((values) => {
    onPick(values);
    setQ("");
  });
  const term = q.trim();
  useLookup("registrySuggestions", term.length >= 2 ? { search: term } : null, 400);
  const suggestions = term.length >= 2 ? (lookupValue(registrySuggestions) ?? []) : [];

  return (
    <div className="flex flex-col gap-2 rounded-2xl border-2 border-ink bg-lilac p-4 text-ink shadow-print">
      <div className="flex items-center gap-2">
        <SearchIcon aria-hidden className="size-5" />
        <h2 className="font-heading text-xl font-extrabold tracking-tight">{t("lookup.title")}</h2>
      </div>
      <label htmlFor="ares-lookup" className="text-sm font-semibold">
        {t("lookup.label")}
      </label>
      <div className="relative w-full text-foreground">
        <Input
          id="ares-lookup"
          autoComplete="off"
          placeholder={t("lookup.placeholder")}
          value={q}
          onChange={(e) => setQ(e.target.value)}
        />
        {loading && <Spinner className="absolute top-1/2 right-2 -translate-y-1/2" />}
      </div>
      {suggestions.length > 0 && (
        <ul
          aria-label={t("lookup.suggestions")}
          className="max-h-56 w-full overflow-y-auto rounded-lg bg-card p-1 text-left text-foreground"
        >
          {suggestions.map((s) => (
            <li key={s.registration}>
              <button
                type="button"
                className="w-full rounded-md px-3 py-2 text-left hover:bg-muted"
                onClick={() => pick(s.registration)}
              >
                <span className="block font-medium">{s.name}</span>
                <span className="block text-sm text-muted-foreground">
                  {t("lookup.registrationNo", { value: s.registration })}
                  {s.address && ` · ${s.address}`}
                </span>
              </button>
            </li>
          ))}
        </ul>
      )}
      <p className="text-sm text-ink/80">
        {suggestions.length > 0 ? t("lookup.confirm") : t("lookup.manual")}
      </p>
    </div>
  );
}
