"use client";

import Link from "next/link";
import type { ReactNode } from "react";

/* The organiser's chrome: a translucent bar and an 880px column. Desktop
   first, because this is the side somebody uses sitting at a desk. */

export function AdminNav({ back, right }: { back?: { href: string; label: string }; right?: ReactNode }) {
  return (
    <header className="material sticky top-0 z-10 flex h-[52px] items-center justify-between border-b border-line px-4 sm:px-8">
      <div className="flex items-center gap-2.5">
        <Link href="/admin" className="press text-[17px] font-semibold">
          Seats
        </Link>
        <span className="text-[13px] text-muted">Organiser</span>
      </div>
      {back ? (
        <Link href={back.href} className="press inline-flex items-center gap-0.5 text-[15px] text-accent">
          <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
            <path d="M15 18l-6-6 6-6" />
          </svg>
          {back.label}
        </Link>
      ) : (
        right
      )}
    </header>
  );
}

export function AdminShell({ children }: { children: ReactNode }) {
  return <div className="flex min-h-dvh flex-col bg-bg">{children}</div>;
}

export function AdminMain({ children }: { children: ReactNode }) {
  return (
    <main className="mx-auto flex w-full max-w-[880px] flex-col gap-6 px-4 pb-16 pt-6 sm:px-8 sm:pt-8">{children}</main>
  );
}

export function AdminTitle({ children, sub }: { children: ReactNode; sub?: ReactNode }) {
  return (
    <div>
      <h1 className="text-[28px] font-bold leading-[1.12] tracking-[-0.022em] sm:text-[34px]">{children}</h1>
      {sub ? <p className="mt-1.5 text-[15px] leading-[1.4] text-muted">{sub}</p> : null}
    </div>
  );
}
