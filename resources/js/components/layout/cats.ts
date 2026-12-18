import archive from "@/components/layout/cats/web/archive.svg";
import contacts from "@/components/layout/cats/web/contacts.svg";
import count from "@/components/layout/cats/web/count.svg";
import goals from "@/components/layout/cats/web/goals.svg";
import inbox from "@/components/layout/cats/web/inbox.svg";
import overdueCalendar from "@/components/layout/cats/web/overdue-calendar.svg";
import overdueHourglass from "@/components/layout/cats/web/overdue-hourglass.svg";
import overdue from "@/components/layout/cats/web/overdue.svg";
import pairing from "@/components/layout/cats/web/pairing.svg";
import repair from "@/components/layout/cats/web/repair.svg";
import rest from "@/components/layout/cats/web/rest.svg";
import running from "@/components/layout/cats/web/running.svg";
import schedule from "@/components/layout/cats/web/schedule.svg";
import search from "@/components/layout/cats/web/search.svg";
import tags from "@/components/layout/cats/web/tags.svg";
import trash from "@/components/layout/cats/web/trash.svg";
import vault from "@/components/layout/cats/web/vault.svg";
import vaultClosed from "@/components/layout/cats/web/vault-closed.svg";
import write from "@/components/layout/cats/web/write.svg";

export const Cat = {
  Archive: archive,
  Contacts: contacts,
  Counting: count,
  Goals: goals,
  Inbox: inbox,
  Overdue: overdue,
  OverdueCalendar: overdueCalendar,
  OverdueHourglass: overdueHourglass,
  Pairing: pairing,
  Repair: repair,
  Resting: rest,
  Running: running,
  Schedule: schedule,
  Searching: search,
  Tags: tags,
  Trash: trash,
  Vault: vault,
  VaultClosed: vaultClosed,
  Writing: write,
} as const;
