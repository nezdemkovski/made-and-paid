import { identityText, registrationIdentity, useIdentityTypes } from "@/lib/identities";
import { Initials } from "@/components/common/initials";
import { ContactType } from "@/types/contacts";
import { useEffect, useMemo, useState } from "react";
import { useTranslation } from "react-i18next";

import {
  Combobox,
  ComboboxContent,
  ComboboxEmpty,
  ComboboxInput,
  ComboboxItem,
  ComboboxList,
} from "@/components/ui/combobox";
import { reloadLookup, useLookup } from "@/lib/lookups";
import type { ContactOption } from "@/types/invoices";

type ContactSearch = { limited: boolean; kind: ContactType };

const matches = (c: ContactOption, query: string) => {
  const q = query.toLowerCase();
  return [c.name, ...c.identities.map((identity) => identity.code), c.vat_no].some((v) =>
    v?.toLowerCase().includes(q),
  );
};

export function SubjectCombobox({
  contacts,
  value,
  onChange,
  id,
  placeholder,
  invalid,
  search,
}: {
  contacts: ContactOption[];
  value: number | null;
  onChange: (contact: ContactOption | null) => void;
  id?: string;
  placeholder?: string;
  invalid?: boolean;
  search?: ContactSearch;
}) {
  const { t } = useTranslation("subjects");
  const identityTypes = useIdentityTypes();
  const registrationLine = (c: ContactOption) => {
    const registration = registrationIdentity(identityTypes, c.identities, c.country);
    return (
      registration && (
        <span className="text-xs text-muted-foreground">{identityText(registration)}</span>
      )
    );
  };
  const selected = useMemo(() => contacts.find((c) => c.id === value) ?? null, [contacts, value]);
  const [query, setQuery] = useState<string | null>(null);
  const [remote] = useState(!!search?.limited);
  useLookup(
    "contacts",
    remote && query !== null
      ? { contact_query: query.trim(), contact_selected: value ?? "" }
      : null,
  );
  const missing = !!search && value !== null && !selected;
  useEffect(() => {
    if (missing) reloadLookup("contacts", { contact_selected: value });
  }, [missing, value]);

  return (
    <div className="flex flex-wrap items-center gap-x-4 gap-y-1">
      <Combobox<ContactOption>
        items={contacts}
        value={selected}
        onValueChange={(c) => onChange(c)}
        onInputValueChange={(text, details) => {
          if (remote && details.reason === "input-change") setQuery(text);
        }}
        itemToStringLabel={(c) => c.name}
        itemToStringValue={(c) => String(c.id)}
        filter={remote ? null : matches}
      >
        <ComboboxInput
          id={id}
          placeholder={placeholder ?? t("combobox.placeholder")}
          className="w-full max-w-sm"
          aria-invalid={invalid}
        />
        <ComboboxContent>
          <ComboboxEmpty>{t("combobox.empty")}</ComboboxEmpty>
          <ComboboxList>
            {(c: ContactOption) => (
              <ComboboxItem key={c.id} value={c}>
                <Initials name={c.name} />
                <span className="flex min-w-0 flex-col">
                  <span className="truncate">{c.name}</span>
                  {registrationLine(c)}
                </span>
              </ComboboxItem>
            )}
          </ComboboxList>
          {search?.limited && (
            <p className="px-3 py-2 text-xs text-muted-foreground">{t("combobox.narrow")}</p>
          )}
        </ComboboxContent>
      </Combobox>
      {search && (
        <a
          href={`/contacts/create?type=${search.kind}`}
          target="_blank"
          rel="noreferrer"
          className="text-sm text-primary hover:link-mark hover:text-foreground"
        >
          {t(
            search.kind === ContactType.Supplier ? "combobox.newSupplier" : "combobox.newCustomer",
          )}
        </a>
      )}
    </div>
  );
}
