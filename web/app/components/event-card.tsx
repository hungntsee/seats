"use client";

import type { EventView } from "@/lib/api";
import { dayNumber, monthAndYear, time, weekday } from "@/lib/format";
import { Badge } from "./ui";

/* The banner at the top of the attendee's event screen: the date as a poster,
   then the title and how the seats stand. Counts only: who holds them is the
   organiser's business. */

export function EventCard({ event }: { event: EventView }) {
  const status = statusOf(event);
  return (
    <section className="overflow-hidden rounded-[var(--radius-card)] bg-surface">
      <div className="flex items-end justify-between bg-accent-soft px-5 pb-[18px] pt-5">
        <div className="flex items-end gap-3">
          <span className="text-[64px] font-bold leading-[0.9] tracking-[-0.04em] text-accent">
            {dayNumber(event.startsAt)}
          </span>
          <span className="flex flex-col pb-1">
            <span className="text-[15px] font-bold tracking-[0.04em] text-accent">
              {monthAndYear(event.startsAt)}
            </span>
            <span className="text-[15px] text-muted">
              {weekday(event.startsAt)} · {time(event.startsAt)}
            </span>
          </span>
        </div>
        <span className="flex shrink-0 gap-1.5">
          {event.minAge ? <Badge tone="surface">{event.minAge}+</Badge> : null}
          <Badge tone={status.tone}>{status.label}</Badge>
        </span>
      </div>

      <div className="flex flex-col gap-4 px-5 pb-5 pt-4">
        <h1 className="text-[28px] font-bold leading-[1.15] tracking-[-0.02em]">{event.title}</h1>
        <Seats event={event} />
      </div>
    </section>
  );
}

function statusOf(event: EventView): { label: string; tone: "dark" | "accent" | "neutral" } {
  if (event.hasStarted) return { label: "Started", tone: "neutral" };
  if (event.seatsLeft > 0) return { label: "Open", tone: "accent" };
  return { label: "Full", tone: "dark" };
}

/** One box per seat up to twenty, a bar beyond that: forty little squares
    stop being countable and start being wallpaper. */
function Seats({ event }: { event: EventView }) {
  const taken = Math.min(event.seatsTaken, event.capacity);
  const waiting = event.waitlist.length;

  return (
    <div className="flex flex-col gap-2.5">
      {event.capacity <= 20 ? (
        <div className="flex flex-wrap gap-1.5" aria-hidden="true">
          {Array.from({ length: event.capacity }, (_, i) => (
            <span
              key={i}
              className={`flex size-7 items-center justify-center rounded-lg ${
                i < taken ? "bg-accent" : "bg-fill"
              }`}
            >
              <SeatIcon filled={i < taken} />
            </span>
          ))}
        </div>
      ) : (
        <div className="h-2 overflow-hidden rounded-[4px] bg-fill" aria-hidden="true">
          <div
            className="h-2 rounded-[4px] bg-accent"
            style={{ width: `${Math.round((taken / event.capacity) * 100)}%` }}
          />
        </div>
      )}

      <div className="flex justify-between text-[15px]">
        {event.capacity <= 20 ? (
          <span>
            <strong className="font-semibold">
              {taken} of {event.capacity}
            </strong>{" "}
            <span className="text-muted">seats taken</span>
          </span>
        ) : (
          <span>
            <strong className="font-semibold">{event.seatsLeft}</strong>{" "}
            <span className="text-muted">seats left</span>
          </span>
        )}
        {waiting > 0 ? (
          <span>
            <strong className="font-semibold">{waiting}</strong> <span className="text-muted">waiting</span>
          </span>
        ) : event.capacity > 20 ? (
          // With a bar instead of boxes the left side says how many are left,
          // so this side says how many are gone. With boxes it would repeat it.
          <span className="text-muted">
            {taken} of {event.capacity} taken
          </span>
        ) : null}
      </div>
    </div>
  );
}

function SeatIcon({ filled }: { filled: boolean }) {
  return (
    <svg
      width="15"
      height="15"
      viewBox="0 0 24 24"
      fill="none"
      stroke={filled ? "var(--on-tint)" : "var(--label-3)"}
      strokeWidth="1.9"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
    >
      <path d="M6 10V6a3 3 0 0 1 3-3h6a3 3 0 0 1 3 3v4" />
      <path d="M4 10h16v5H4z" />
      <path d="M6 15v5M18 15v5" />
    </svg>
  );
}

/** The small summary card the signup and verify screens carry, so you can see
    which event you are halfway through signing up for. */
export function EventSummary({ event }: { event: EventView }) {
  const bits = [
    `${weekday(event.startsAt)}, ${time(event.startsAt)}`,
    event.minAge ? `${event.minAge}+` : null,
    event.seatsLeft > 0 ? "Open" : "Full",
    event.seatsLeft > 0 ? `${event.seatsLeft} left` : `${event.waitlist.length} waiting`,
  ].filter(Boolean);

  return (
    <div className="flex items-center gap-3 rounded-[var(--radius-button)] bg-surface px-3.5 py-3">
      <span className="flex h-12 w-11 shrink-0 flex-col items-center justify-center rounded-[10px] bg-accent-soft">
        <span className="text-[11px] font-bold tracking-[0.04em] text-accent">
          {monthAndYear(event.startsAt).split(" ")[0]}
        </span>
        <span className="text-[20px] font-bold leading-[1.05] text-accent">{dayNumber(event.startsAt)}</span>
      </span>
      <span className="min-w-0 flex-1">
        <span className="block truncate text-[15px] font-semibold">{event.title}</span>
        <span className="block text-[13px] text-muted">{bits.join(" · ")}</span>
      </span>
    </div>
  );
}
