import { Table, TableBody, TableRow, TableHead, TableCell } from "@/components/ui/table";
import type { DocumentLanguage } from "@/types/documents";
import { docFor } from "@/features/printouts/lib/doc";
import { PrintAddress, type Party } from "@/features/printouts/components/print-address";

export function CashReceipt({
  title,
  lang,
  issuer,
  counterparty,
  incoming,
  date,
  amountText,
  amountInWords,
  purpose,
  stamp,
}: {
  title: string;
  lang: DocumentLanguage;
  issuer: Party;
  counterparty: Party;
  incoming: boolean;
  date: string;
  amountInWords: string;
  amountText: string;
  purpose: string;
  stamp: string | null;
}) {
  const d = docFor(lang);
  const copy = (label: string) => (
    <section className="mb-8 border border-black p-4 break-inside-avoid">
      <div className="mb-3 flex items-start justify-between gap-4">
        <h1 className="text-lg font-bold">{title}</h1>
        <span className="text-xs uppercase">{label}</span>
      </div>
      <div className="grid grid-cols-2 gap-4">
        <PrintAddress p={issuer} otherCountry={counterparty.country} lang={lang} />
        <div className="flex flex-col gap-1">
          <div>
            {d.receiptNo}: <span className="inline-block min-w-24 border-b border-dotted" />
          </div>
          <div>
            {d.date}: {date}
          </div>
        </div>
      </div>
      <div className="mt-4 border-y">
        <Table variant="print" className="w-full border-collapse">
          <TableBody>
            <TableRow>
              <TableHead className="w-40">{incoming ? d.receivedFrom : d.paidTo}</TableHead>
              <TableCell>
                {counterparty.name}
                {counterparty.identities?.map(
                  (identity) => `, ${d.identity(identity.type)} ${identity.code}`,
                )}
              </TableCell>
            </TableRow>
            <TableRow>
              <TableHead>{d.amount}</TableHead>
              <TableCell>
                <strong>{amountText}</strong>
              </TableCell>
            </TableRow>
            {amountInWords && (
              <TableRow>
                <TableHead>{d.inWords}</TableHead>
                <TableCell>— {amountInWords} —</TableCell>
              </TableRow>
            )}
            <TableRow>
              <TableHead>{d.purpose}</TableHead>
              <TableCell>{purpose}</TableCell>
            </TableRow>
          </TableBody>
        </Table>
      </div>
      <div className="mt-8 grid grid-cols-2 gap-8">
        <div className="border-t border-dotted pt-1">
          {d.received}
          {stamp && <img src={stamp} alt="" className="mt-2 max-h-16" />}
        </div>
        <div className="border-t border-dotted pt-1">{d.paid}</div>
      </div>
    </section>
  );
  return (
    <>
      {copy(d.copySupplier)}
      {copy(d.copyCustomer)}
    </>
  );
}
