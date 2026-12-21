import type { ReactNode } from "react";
import { Head } from "@inertiajs/react";
import { useTranslation } from "react-i18next";
import { LanguageSwitch } from "@/components/common/language-switch";
import { Brand } from "@/components/layout/brand";
import { VaultCat } from "@/features/auth/components/vault-cat";

export function AuthFooter() {
  const { t } = useTranslation();
  return <footer className="py-6 text-center text-sm text-muted-foreground">{t("tagline")}</footer>;
}

export function AuthCard({
  title,
  children,
  wide,
  artwork,
}: {
  title: string;
  wide?: boolean;
  artwork?: ReactNode;
  children: ReactNode;
}) {
  const { t } = useTranslation("auth");
  return (
    <main className="auth-page">
      <Head title={title} />
      <div className="mx-auto my-auto w-full max-w-5xl">
        <header className="mb-5 flex flex-wrap items-center justify-between gap-3 md:mb-7">
          <Brand />
          <LanguageSwitch />
        </header>
        <div
          className={
            wide
              ? "mx-auto max-w-3xl rounded-3xl border border-foreground bg-card shadow-dialog"
              : "auth-paper"
          }
        >
          {!wide &&
            (artwork ?? (
              <div className="vault-art">
                <p className="relative hidden font-heading text-hero leading-none font-extrabold tracking-tight text-balance md:block lg:text-hero-lg">
                  {t("headline")}
                </p>
                <VaultCat />
              </div>
            ))}
          <div
            className={
              wide
                ? "px-4 pt-5 sm:px-8 sm:pt-8"
                : "flex min-w-0 items-center p-5 sm:p-8 lg:px-14 lg:py-12"
            }
          >
            <div className={wide ? undefined : "mx-auto w-full max-w-md"}>
              <h1 className="mb-2 text-3xl leading-tight font-extrabold tracking-tight text-balance wrap-anywhere lg:text-hero">
                {title}
              </h1>
              {children}
            </div>
          </div>
        </div>
      </div>
    </main>
  );
}
