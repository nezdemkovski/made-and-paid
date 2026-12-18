import { E2E } from "../scripts/stack";

export type Mail = {
  from: string;
  to: string[];
  cc: string[];
  subject: string;
  text: string;
  attachments: { filename: string; contentType: string }[];
};

type Address = { Address: string };
type Summary = { ID: string };
type Message = {
  From: Address;
  To: Address[] | null;
  Cc: Address[] | null;
  Subject: string;
  Text: string;
  Attachments: { FileName: string; ContentType: string }[] | null;
};

export const mailsTo = async (address: string): Promise<Mail[]> => {
  const query = encodeURIComponent(`to:"${address}"`);
  const response = await fetch(`${E2E.mailpitUrl}/api/v1/search?query=${query}&limit=200`);
  const { messages } = (await response.json()) as { messages: Summary[] };
  const received = await Promise.all(
    messages.toReversed().map(async ({ ID }) => {
      const m = (await (await fetch(`${E2E.mailpitUrl}/api/v1/message/${ID}`)).json()) as Message;
      return {
        from: m.From.Address,
        to: (m.To ?? []).map((a) => a.Address),
        cc: (m.Cc ?? []).map((a) => a.Address),
        subject: m.Subject,
        text: m.Text,
        attachments: (m.Attachments ?? []).map((a) => ({
          filename: a.FileName,
          contentType: a.ContentType,
        })),
      };
    }),
  );
  return received.filter((m) => m.to.some((to) => to.toLowerCase() === address.toLowerCase()));
};

export const settledMails = async (address: string, ready: (messages: Mail[]) => boolean) => {
  let last = await mailsTo(address);
  let stableSince = Date.now();
  for (const end = Date.now() + 20_000; Date.now() < end;) {
    await new Promise((r) => setTimeout(r, 500));
    const now = await mailsTo(address);
    if (now.length !== last.length) stableSince = Date.now();
    last = now;
    if (ready(now) && Date.now() - stableSince > 3_500) break;
  }
  return last;
};
