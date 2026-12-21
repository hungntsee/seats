"use client";

import Link from "next/link";
import { useCallback, useEffect, useState } from "react";

import { AdminMain, AdminNav, AdminShell, AdminTitle } from "@/app/admin/nav";
import { TokenGate, useAdminToken } from "@/app/admin/token";
import { Chevron, GroupLabel, Rows, SmallButton, Spinner } from "@/app/components/ui";
import { adminApi, ApiError, type AdminEventSummary } from "@/lib/api";
import { shortDate, time } from "@/lib/format";

/** The organiser's first screen: every event, and what each one is doing. */
export default function AdminHome() {
  const { token, problem, accept, reject } = useAdminToken();
  const [events, setEvents] = useState<AdminEventSummary[] | null>(null);
  const [failure, setFailure] = useState<string | null>(null);

  const load = useCallback(
    async (withToken: string) => {
      setFailure(null);
      try {
        const result = await adminApi.listEvents(withToken);
        setEvents(result.events ?? []);
      } catch (e) {
        if (e instanceof ApiError && e.status === 401) {
          reject();
          return;
        }
        setFailure("We couldn't load your events. Check your connection and try again.");
      }
    },
    [reject],
  );

  useEffect(() => {
    if (token) void load(token);
  }, [token, load]);

  if (token === undefined) return null; // first paint, before sessionStorage is read
  if (token === null) return <TokenGate onToken={accept} problem={problem} />;

  const upcoming = events?.filter((e) => !e.hasStarted) ?? [];
  const seats = upcoming.reduce((sum, e) => sum + e.confirmed, 0);
  const waiting = upcoming.reduce((sum, e) => sum + e.waitlisted, 0);

  return (
    <AdminShell>
      <AdminNav
        right={
          <Link href="/" className="press text-[15px] text-accent">
            View public site
          </Link>
        }
      />
      <AdminMain>
        <div className="flex flex-wrap items-end justify-between gap-3">
          <AdminTitle>Events</AdminTitle>
          <SmallButton href="/admin/events/new">
            <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
              <path d="M12 5v14M5 12h14" />
            </svg>
            New Event
          </SmallButton>
        </div>

        <div className="grid grid-cols-3 gap-2 sm:gap-3">
          <Stat value={events ? upcoming.length : "—"} label="Upcoming" />
          <Stat value={events ? seats : "—"} label="Confirmed seats" />
          <Stat value={events ? waiting : "—"} label="On waitlist" />
        </div>

        <section>
          <GroupLabel>All events</GroupLabel>
          {failure ? (
            <Rows>
              <div className="flex min-h-[60px] items-center justify-between gap-4 px-4">
                <span className="text-[15px] text-muted">{failure}</span>
                <SmallButton variant="secondary" onClick={() => void load(token)}>
                  Try again
                </SmallButton>
              </div>
            </Rows>
          ) : !events ? (
            <Rows>
              <div className="flex min-h-[60px] items-center justify-center px-4 text-muted">
                <Spinner />
              </div>
            </Rows>
          ) : events.length === 0 ? (
            <Rows>
              <div className="flex min-h-[60px] items-center px-4 text-[15px] text-muted">
                No events yet. Create one and you&rsquo;ll get a link to share.
              </div>
            </Rows>
          ) : (
            <Rows>
              {events.map((event) => (
                <EventRow key={event.id} event={event} />
              ))}
            </Rows>
          )}
        </section>
      </AdminMain>
    </AdminShell>
  );
}

function Stat({ value, label }: { value: React.ReactNode; label: string }) {
  return (
    <div className="min-w-0 flex-1 rounded-[var(--radius-field)] bg-surface px-3 py-3.5 sm:px-[18px] sm:py-4">
      <div className="text-[28px] font-bold tracking-[-0.02em] tabular-nums">{value}</div>
      <div className="text-[13px] text-muted">{label}</div>
    </div>
  );
}

function EventRow({ event }: { event: AdminEventSummary }) {
  return (
    <Link
      href={`/admin/events/${event.id}`}
      className={`press flex min-h-[60px] items-center gap-3 px-4 sm:gap-4 ${event.hasStarted ? "opacity-50" : ""}`}
    >
      <span className="min-w-0 flex-1">
        <span className="block truncate text-[17px]">{event.title}</span>
        <span className="block truncate text-[13px] text-muted">
          {shortDate(event.startsAt)} · {time(event.startsAt)}
          {event.minAge ? ` · ${event.minAge}+` : ""}
        </span>
        {/* On a phone there is no room for their own columns, so the count and
            the status go on a line of their own under the date. */}
        <span className="block truncate text-[13px] text-muted sm:hidden">
          {event.confirmed} / {event.capacity} · {statusLine(event)}
        </span>
      </span>
      <span className="hidden shrink-0 text-[15px] tabular-nums text-muted sm:inline">
        {event.confirmed} / {event.capacity}
      </span>
      <span className="hidden w-28 shrink-0 text-right text-[13px] text-muted sm:inline">
        {statusLine(event)}
      </span>
      <Chevron />
    </Link>
  );
}

/** One phrase that says what the organiser would want to know at a glance. */
function statusLine(event: AdminEventSummary): string {
  if (event.hasStarted) return "Ended";
  const free = event.capacity - event.confirmed - event.held;
  if (free > 0) return "Open";
  if (event.waitlisted > 0) return `Full · ${event.waitlisted} waiting`;
  return "Full";
}
