import type { ReactNode } from "react";

import { CatSpot } from "@/components/common/cat-spot";
import { Empty, EmptyHeader, EmptyTitle, EmptyDescription } from "@/components/ui/empty";

export function EmptyNotice({
  cat,
  title,
  children,
}: {
  cat: string;
  title: string;
  children?: ReactNode;
}) {
  return (
    <Empty>
      <EmptyHeader>
        <CatSpot src={cat} />
        <EmptyTitle>{title}</EmptyTitle>
        {children && <EmptyDescription>{children}</EmptyDescription>}
      </EmptyHeader>
    </Empty>
  );
}
