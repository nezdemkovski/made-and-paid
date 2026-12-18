import { useWorkspacePage } from "@/lib/workspace";

import { primaryCreate, QUICK_ADD } from "@/features/navigation/lib/navigation";
import { useAccess } from "@/features/navigation/lib/shell-props";

export function useCreateTargets() {
  const { url } = useWorkspacePage();
  const access = useAccess();
  const items = QUICK_ADD.filter(access.creates);
  const contextual = items.find((item) => item.key === primaryCreate(url));
  const main = contextual ?? items[0];
  return { main, contextual, items };
}
