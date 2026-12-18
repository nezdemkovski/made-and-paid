import { useState } from "react";
import { usePage } from "@inertiajs/react";
import { DealFlowWorkspace } from "@/features/deals/components/deal-flow-workspace";
import type { DealFlow } from "@/types/deals";

export default function Index({ flows }: { flows: DealFlow[] }) {
  const { flash } = usePage();
  const [selected] = useState(flash.savedFlowId);
  return (
    <DealFlowWorkspace
      flows={flows}
      flow={flows.find((flow) => flow.id === selected) ?? flows[0]}
    />
  );
}
