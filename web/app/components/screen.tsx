"use client";

import Link from "next/link";
import type { ReactNode } from "react";

/* The frame every attendee screen sits in. One step per screen, so each one is
   a nav bar, a body, and the same footer in the same place. */

/** A translucent bar with one back link, or the app's name on the first screen. */
export function NavBar({ back, label }: { back?: string; label?: string }) {
  return (
    <header className="material-grouped sticky top-0 z-10 flex h-12 shrink-0 items-center px-3">
      {back ? (
        <Link href={back} className="press -ml-1 inline-flex min-h-11 items-center gap-0.5 text-[17px] text-accent">
          <svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
            <path d="M15 18l-6-6 6-6" />
          </svg>
          {label ?? "Back"}
        </Link>
      ) : (
        <Link href="/" className="press pl-1 text-[17px] font-semibold tracking-[-0.01em]">
          Seats
        </Link>
      )}
    </header>
  );
}

/** The attendee column. Mobile first: it is 390px wide in the design and stays
    that shape on a laptop rather than stretching into something else. */
export function Screen({ children }: { children: ReactNode }) {
  return <div className="mx-auto flex min-h-dvh w-full max-w-[430px] flex-col bg-bg">{children}</div>;
}

export function Body({ children }: { children: ReactNode }) {
  return <main className="flex flex-1 flex-col gap-5 px-4 pt-2">{children}</main>;
}

/**
 * The footer every attendee screen shares.
 *
 * Note, then the primary button, then a 44px row for the secondary action,
 * kept even when there is no secondary action. That empty row is the point:
 * the primary button then lands on exactly the same pixel on every screen, so
 * moving through the flow does not move the thing under your thumb.
 */
export function Footer({
  note,
  primary,
  secondary,
}: {
  note?: ReactNode;
  primary: ReactNode;
  secondary?: ReactNode;
}) {
  return (
    <footer className="flex flex-col items-stretch gap-2.5 px-4 pb-7 pt-3">
      {note ? (
        <p className="mb-1.5 text-center text-[13px] leading-[1.4] text-muted">{note}</p>
      ) : null}
      {primary}
      <div className="flex h-11 items-center justify-center gap-6">{secondary}</div>
    </footer>
  );
}

/** Two segments: which step of the two-step flow this is. */
export function Steps({ done }: { done: 1 | 2 }) {
  return (
    <div className="flex gap-1.5" role="group" aria-label={`Step ${done} of 2`}>
      <span className="h-1 flex-1 rounded-sm bg-accent" />
      <span className={`h-1 flex-1 rounded-sm ${done === 2 ? "bg-accent" : "bg-fill"}`} />
    </div>
  );
}

/** A large title, with the subline the mockup puts under it. */
export function Title({ eyebrow, children, sub }: { eyebrow?: string; children: ReactNode; sub?: ReactNode }) {
  return (
    <div>
      {eyebrow ? <div className="text-[13px] font-semibold text-muted">{eyebrow}</div> : null}
      <h1 className="mt-0.5 text-[34px] font-bold leading-[1.12] tracking-[-0.022em]">{children}</h1>
      {sub ? <p className="mt-2 text-[15px] leading-[1.45] text-muted">{sub}</p> : null}
    </div>
  );
}

/** The whole-screen state while the first fetch is in flight. */
export function Loading({ back }: { back?: string }) {
  return (
    <Screen>
      <NavBar back={back} label="Event" />
      <main className="flex flex-1 items-center justify-center">
        <span
          className="inline-block size-6 animate-spin rounded-full border-2 border-faint border-t-transparent"
          aria-label="Loading"
          role="status"
        />
      </main>
    </Screen>
  );
}
