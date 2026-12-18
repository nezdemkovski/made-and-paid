import type { ReactNode } from "react";

import { AuthFooter } from "@/components/layout/auth-card";

export default function GuestLayout({
  children,
  surface = false,
}: {
  children: ReactNode;
  surface?: boolean;
}) {
  return (
    <div
      className={
        surface
          ? "flex min-h-screen flex-col bg-card p-4 md:bg-surface"
          : "flex min-h-dvh flex-col bg-card"
      }
    >
      {children}
      {surface && <AuthFooter />}
    </div>
  );
}
