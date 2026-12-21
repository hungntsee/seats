import Link from "next/link";

import { DEMO_EVENT_ID, OPEN_EVENT_ID } from "@/lib/api";

/**
 * The front door. Deliberately short: this product is two things, an organiser
 * link and an attendee link, and the real entry point is the link an organiser
 * sends out.
 */
export default function Home() {
  return (
    <div className="mx-auto flex min-h-dvh w-full max-w-[560px] flex-col px-5 py-14">
      <header>
        <h1 className="text-[40px] font-bold leading-[1.08] tracking-[-0.025em]">
          Seats that never
          <br />
          go to two people
        </h1>
        <p className="mt-4 text-[17px] leading-[1.5] text-muted">
          Limited seats, a verified email and a waitlist that moves by itself. A seat is held for ten
          minutes while you enter the six-digit code we send you; if the event is full you join the
          queue and the next free seat is yours.
        </p>
      </header>

      <section className="mt-10 flex flex-col gap-3">
        <Card
          href={`/events/${OPEN_EVENT_ID}`}
          title="Go meetup: concurrency in practice"
          sub="Sample event with seats free — reserve one"
        />
        <Card
          href={`/events/${DEMO_EVENT_ID}`}
          title="Moviq Connect: product demo night"
          sub="Sample event that is full — join the waitlist"
        />
        <Card href="/admin" title="Organiser" sub="Create events and see who is coming" />
      </section>

      <p className="mt-10 text-[13px] leading-[1.5] text-faint">
        Codes arrive by email and never as a link to click. An event page shows how many seats are
        taken and how many people are waiting, never who they are.
      </p>
    </div>
  );
}

function Card({ href, title, sub }: { href: string; title: string; sub: string }) {
  return (
    <Link
      href={href}
      className="press flex min-h-[60px] items-center gap-4 rounded-[var(--radius-field)] bg-surface px-4 py-3"
    >
      <span className="flex-1">
        <span className="block text-[17px]">{title}</span>
        <span className="block text-[13px] text-muted">{sub}</span>
      </span>
      <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" className="shrink-0 text-faint" aria-hidden="true">
        <path d="M9 18l6-6-6-6" />
      </svg>
    </Link>
  );
}
