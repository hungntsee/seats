"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { use, useCallback, useEffect, useState } from "react";

import { Body, Footer, Loading, NavBar, Screen, Title } from "@/app/components/screen";
import { Button, GroupNote, Row, Rows } from "@/app/components/ui";
import { api, ApiError, type EventView, type SignupView } from "@/lib/api";
import { dayAndMonth, time } from "@/lib/format";
import { clearSpot, readSpot, type Spot } from "@/lib/spot";

/**
 * The place this browser holds: a confirmed seat, or a number in the queue.
 *
 * While it shows a queue number it polls, because the number is only true
 * until somebody ahead gives up. A ticket that says "3rd" an hour after the
 * seat became yours is worse than no ticket.
 */
export default function TicketPage({ params }: { params: Promise<{ id: string }> }) {
  const { id } = use(params);
  const router = useRouter();

  const [spot, setSpot] = useState<Spot | null | undefined>(undefined);
  const [view, setView] = useState<SignupView | null>(null);
  const [event, setEvent] = useState<EventView | null>(null);

  useEffect(() => {
    const found = readSpot(id);
    setSpot(found);
    if (!found) router.replace(`/events/${id}`);
  }, [id, router]);

  useEffect(() => {
    api.getEvent(id).then(setEvent).catch(() => undefined);
  }, [id]);

  const refresh = useCallback(async () => {
    if (!spot) return;
    try {
      setView(await api.getSignup(spot.signupId));
    } catch (e) {
      if (e instanceof ApiError && e.status === 404) {
        clearSpot(id);
        router.replace(`/events/${id}`);
      }
      // A failed poll is not worth a message: the next one is ten seconds away.
    }
  }, [id, router, spot]);

  useEffect(() => {
    if (!spot) return;
    void refresh();
  }, [spot, refresh]);

  // Poll only while there is something to wait for, and only while the tab is
  // in front: a backgrounded tab waiting for a seat should not keep asking.
  useEffect(() => {
    if (view?.status !== "waitlisted") return;
    const tick = () => {
      if (document.visibilityState === "visible") void refresh();
    };
    const timer = setInterval(tick, 10_000);
    document.addEventListener("visibilitychange", tick);
    return () => {
      clearInterval(timer);
      document.removeEventListener("visibilitychange", tick);
    };
  }, [view?.status, refresh]);

  if (spot === undefined || spot === null || !view) return <Loading back={`/events/${id}`} />;

  if (view.status === "held" || view.status === "queued") {
    // They have a place but have not entered the code yet.
    router.replace(`/events/${id}/verify`);
    return <Loading back={`/events/${id}`} />;
  }

  if (view.status === "expired" || view.status === "cancelled") {
    return <Gone eventId={id} status={view.status} />;
  }

  return view.status === "confirmed" ? (
    <Confirmed eventId={id} spot={spot} event={event} />
  ) : (
    <Waiting eventId={id} position={view.waitlistPosition} event={event} />
  );
}

/** A confirmed seat, drawn as a ticket. */
function Confirmed({ eventId, spot, event }: { eventId: string; spot: Spot; event: EventView | null }) {
  return (
    <Screen>
      <NavBar back={`/events/${eventId}`} label="Event" />
      <Body>
        <div className="flex flex-col items-center gap-2 pt-3 text-center">
          <span className="flex size-16 items-center justify-center rounded-full bg-accent">
            <svg width="32" height="32" viewBox="0 0 24 24" fill="none" stroke="var(--on-tint)" strokeWidth="2.4" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
              <path d="M5 12.5l4.5 4.5L19 7.5" />
            </svg>
          </span>
          <h1 className="mt-2 text-[34px] font-bold leading-[1.12] tracking-[-0.022em]">You&rsquo;re In</h1>
          <p className="text-[15px] leading-[1.45] text-muted">
            Your seat is confirmed.{" "}
            {spot.email ? <>We&rsquo;ve emailed the details to {spot.email}.</> : "We've emailed you the details."}
          </p>
        </div>

        <section className="overflow-hidden rounded-[var(--radius-card)] bg-surface rise">
          <div className="flex flex-col gap-1 px-5 py-[18px]">
            <span className="text-[13px] font-semibold tracking-[0.04em] text-accent">YOUR SEAT</span>
            <span className="text-[20px] font-bold tracking-[-0.01em]">{event?.title ?? "Your event"}</span>
          </div>
          <div className="grid grid-cols-2 gap-3.5 border-t-[1.5px] border-dashed border-line px-5 pb-5 pt-4">
            <Detail label="Date" value={event ? dayAndMonth(event.startsAt) : "—"} />
            <Detail label="Time" value={event ? time(event.startsAt) : "—"} />
            <Detail label="Name" value={spot.name ?? "—"} />
            <Detail label="Status" value="Confirmed" accent />
          </div>
        </section>
      </Body>

      <Footer
        primary={
          <Link
            href={`/events/${eventId}`}
            className="press inline-flex min-h-[50px] w-full items-center justify-center rounded-[var(--radius-button)] bg-fill text-[17px] text-accent"
          >
            Back to Event
          </Link>
        }
        secondary={
          <Link href={`/events/${eventId}/cancel`} className="press inline-flex min-h-11 items-center text-[17px] text-danger">
            Cancel My Seat
          </Link>
        }
      />
    </Screen>
  );
}

function Detail({ label, value, accent }: { label: string; value: string; accent?: boolean }) {
  return (
    <div>
      <div className="text-[13px] text-muted">{label}</div>
      <div className={`text-[17px] font-semibold ${accent ? "text-accent" : ""}`}>{value}</div>
    </div>
  );
}

/** A place in the queue, with the number it is at right now. */
function Waiting({
  eventId,
  position,
  event,
}: {
  eventId: string;
  position?: number;
  event: EventView | null;
}) {
  const ahead = (position ?? 1) - 1;
  return (
    <Screen>
      <NavBar back={`/events/${eventId}`} label="Event" />
      <Body>
        <section className="flex flex-col items-center gap-0.5 rounded-[var(--radius-card)] bg-surface px-5 pb-6 pt-7 text-center">
          <div className="text-[13px] font-semibold text-muted">Your place in line</div>
          <div className="text-[72px] font-bold leading-[1.05] tracking-[-0.03em] tabular-nums">
            {position ?? "—"}
          </div>
          <div className="text-[17px] font-semibold">
            {ahead === 0 ? "You're next in line" : `${ahead} ${ahead === 1 ? "person" : "people"} ahead of you`}
          </div>
          <p className="mt-2 text-[15px] leading-[1.4] text-muted">
            This page updates on its own. When a seat opens up it&rsquo;s yours, and we&rsquo;ll
            email you.
          </p>
        </section>

        <section>
          <Rows>
            <Row>
              <span className="flex-1 text-[17px]">Event</span>
              <span className="truncate pl-4 text-[17px] text-muted">{event?.title ?? "—"}</span>
            </Row>
            <Row>
              <span className="flex-1 text-[17px]">Date</span>
              <span className="text-[17px] text-muted">{event ? dayAndMonth(event.startsAt) : "—"}</span>
            </Row>
            <Row>
              <span className="flex-1 text-[17px]">Time</span>
              <span className="text-[17px] text-muted">{event ? time(event.startsAt) : "—"}</span>
            </Row>
          </Rows>
          <GroupNote>Keep this page open, or come back to it from the event page at any time.</GroupNote>
        </section>
      </Body>

      <Footer
        primary={
          <Link
            href={`/events/${eventId}`}
            className="press inline-flex min-h-[50px] w-full items-center justify-center rounded-[var(--radius-button)] bg-fill text-[17px] text-accent"
          >
            Back to Event
          </Link>
        }
        secondary={
          <Link href={`/events/${eventId}/cancel`} className="press inline-flex min-h-11 items-center text-[17px] text-danger">
            Leave Waitlist
          </Link>
        }
      />
    </Screen>
  );
}

/** The place is no longer live, so say which way it went and offer the start. */
function Gone({ eventId, status }: { eventId: string; status: "expired" | "cancelled" }) {
  return (
    <Screen>
      <NavBar back={`/events/${eventId}`} label="Event" />
      <Body>
        <div className="pt-12 text-center">
          <Title
            sub={
              status === "cancelled"
                ? "This spot has been cancelled. You can sign up again if a seat is free."
                : "Your 10-minute hold ran out before the code was entered, so the seat went back. You can sign up again."
            }
          >
            {status === "cancelled" ? "Spot Cancelled" : "Hold Expired"}
          </Title>
        </div>
      </Body>
      <Footer
        primary={
          <Button
            onClick={() => {
              clearSpot(eventId);
              window.location.href = `/events/${eventId}`;
            }}
          >
            Back to Event
          </Button>
        }
      />
    </Screen>
  );
}
