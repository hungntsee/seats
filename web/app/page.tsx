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
          Book your seat.
          <br />
          We&rsquo;ll hold it.
        </h1>
        <p className="mt-4 text-[17px] leading-[1.5] text-muted">
          Seats are limited. Reserve one and we hold it for 10 minutes while you confirm your email.
          If the event is full, join the waitlist &mdash; the next seat to open is yours,
          automatically.
        </p>
      </header>

      <section className="mt-10 flex flex-col gap-3">
        <Card
          href={`/events/${OPEN_EVENT_ID}`}
          title="Go meetup: concurrency in practice"
          sub="Sample event · Seats available"
        />
        <Card
          href={`/events/${DEMO_EVENT_ID}`}
          title="Moviq Connect: product demo night"
          sub="Sample event · Full, waitlist open"
        />
        <Card href="/admin" title="Organiser dashboard" sub="Create events and manage attendees" />
      </section>

      <p className="mt-10 text-[13px] leading-[1.5] text-faint">
        We email a 6-digit code, never a link to click. Event pages show how many seats are taken
        and how many people are waiting &mdash; never who they are.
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
