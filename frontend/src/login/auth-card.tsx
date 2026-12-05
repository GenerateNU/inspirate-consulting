import type { ComponentProps, ReactNode } from "react";
import { cn } from "@/lib/utils";
import { Spinner } from "@/components/ui/spinner";

interface AuthCardProps {
  title: string;
  children: ReactNode;
}

const CONTACT_EMAIL = import.meta.env.VITE_CONTACT_EMAIL ?? "";

export function AuthCard({ title, children }: AuthCardProps) {
  return (
    <main className="flex min-h-screen items-center justify-center bg-off-white px-4 py-12">
      <section className="flex w-full max-w-120.5 flex-col gap-5 rounded-lg border border-[#c6c6cd] bg-white px-6 pt-8 pb-9">
        <h1 className="font-jakarta text-2xl leading-[normal] font-bold text-[#171c20]">
          {title}
        </h1>
        {children}
      </section>
    </main>
  );
}

export function AuthButton({
  className,
  loading = false,
  disabled,
  children,
  ...props
}: ComponentProps<"button"> & { loading?: boolean }) {
  return (
    <button
      data-slot="auth-button"
      disabled={disabled || loading}
      aria-busy={loading || undefined}
      className={cn(
        "flex h-9 w-full items-center justify-center gap-2 rounded-lg bg-dark-green px-6 py-2 font-host text-sm leading-5 text-off-white outline-none",
        "hover:bg-dark-green/90 focus-visible:ring-[3px] focus-visible:ring-dark-green/30",
        "disabled:cursor-not-allowed disabled:opacity-60",
        className,
      )}
      {...props}
    >
      {loading && <Spinner />}
      {children}
    </button>
  );
}

export function AuthFooter() {
  return (
    <p className="border-t border-[#c6c6cd] pt-2 font-host text-xs text-[#171c20]">
      Don&apos;t have an account yet?{" "}
      {CONTACT_EMAIL ? (
        <a href={`mailto:${CONTACT_EMAIL}`} className="leading-4 underline">
          Contact our team
        </a>
      ) : (
        <span className="leading-4 underline">Contact our team</span>
      )}
    </p>
  );
}
