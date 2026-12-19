import { countryName } from "@/lib/format";
import { docFor } from "@/features/printouts/lib/doc";
import type { DocumentLanguage } from "@/types/documents";
import type { PartySnapshot } from "@/types/documents";

export type Party = Pick<
  PartySnapshot,
  "name" | "country" | "street" | "city" | "zip" | "registration_no" | "vat_no" | "local_tax_id"
>;

export const PrintAddress = ({
  p,
  lang,
  title,
  otherCountry,
}: {
  p: Party;
  lang: DocumentLanguage;
  title?: string;
  otherCountry?: string | null;
}) => (
  <div>
    {title && <h2 className="mb-1 text-xs text-muted-foreground uppercase">{title}</h2>}
    <div className="font-bold">{p.name}</div>
    <div>{p.street}</div>
    <div>{[p.zip, p.city].filter(Boolean).join(" ")}</div>
    {p.country && otherCountry && p.country !== otherCountry && (
      <div>{countryName(p.country, docFor(lang).locale)}</div>
    )}
    {p.registration_no && (
      <div>
        {docFor(lang).regNo(p.country)}: {p.registration_no}
      </div>
    )}
    {p.vat_no && (
      <div>
        {docFor(lang).vatNo(p.country)}: {p.vat_no}
      </div>
    )}
    {p.local_tax_id && (
      <div>
        {docFor(lang).localTaxId(p.country)}: {p.local_tax_id}
      </div>
    )}
  </div>
);
