import type { ReactElement } from "react";
import { Toaster } from "@/components/ui/toast";
import { TooltipProvider } from "@/components/ui/tooltip";

export function withApp(app: ReactElement) {
  return (
    <TooltipProvider delay={200}>
      <Toaster>{app}</Toaster>
    </TooltipProvider>
  );
}
