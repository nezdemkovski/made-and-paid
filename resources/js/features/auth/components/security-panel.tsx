import type { ReactNode } from "react";
import { Initials } from "@/components/common/initials";
import { usePage } from "@inertiajs/react";
import { VaultCat } from "@/features/auth/components/vault-cat";

export function SecurityPanel({
  title,
  description,
  children,
  identity = true,
  illustration,
}: {
  title: string;
  description?: ReactNode;
  children: ReactNode;
  identity?: boolean;
  illustration?: ReactNode;
}) {
  const { auth } = usePage().props;
  const user = auth.user;
  return (
    <div className="security-panel">
      <div className="vault-art">{illustration ?? <VaultCat />}</div>
      <div className="security-content">
        <div className="mx-auto my-auto flex w-full max-w-md flex-col gap-4 sm:gap-6">
          <div className="flex flex-col gap-2">
            <h2 className="text-3xl leading-tight font-extrabold tracking-tight text-balance wrap-anywhere lg:text-hero">
              {title}
            </h2>
            {description && (
              <div className="text-sm leading-relaxed wrap-anywhere text-muted-foreground sm:text-base sm:leading-relaxed">
                {description}
              </div>
            )}
          </div>
          {identity && user && (
            <div className="flex items-center gap-3">
              <Initials name={user.name || user.email} />
              <div className="min-w-0 text-sm wrap-anywhere">
                <div className="font-bold">{user.name}</div>
                <div className="text-muted-foreground">{user.email}</div>
              </div>
            </div>
          )}
          {children}
        </div>
      </div>
    </div>
  );
}
