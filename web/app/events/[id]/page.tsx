"use client";

import Link from "next/link";
import { use, useCallback, useEffect, useState } from "react";

import { EventCard } from "@/app/components/event-card";
import { Body, Footer, Loading, NavBar, Screen } from "@/app/components/screen";
import { Button, Chevron, GroupLabel, GroupNote, Row, Rows } from "@/app/components/ui";
import { api, ApiError, isRetryable, type EventView } from "@/lib/api";
import { readSpot, type Spot } from "@/lib/spot";

/**
 * The event page: what anyone with the link sees.
 *
 * It carries the date, the title, how many seats are taken and how many people
 * are waiting, and one button. No form, and no list of people: who is
 * attending or waiting is the organiser's to see.
 *
 * Cancelling is offered to somebody who has a place, not to every visitor: the
 * footer carries it only when this browser holds one. Anyone who signed up
 * somewhere else still has the quiet line at the bottom of the page.
 */
export default function EventPage({ params }: { params: Promise<{ id: string }> }) {
  const { id } = use(params);
  const [event, setEvent] = useState<EventView | null>(null);
  const [error, setError] = useState<ApiError | Error | null>(null);
  const [spot, setSpot] = useState<Spot | null>(null);

  const load = useCallback(() => {
    setError(null);
    api
      .getEvent(id)
      .then(setEvent)
      .catch((e) => setError(e as Error));
  }, [id]);

  useEffect(() => {
    load();
    setSpot(readSpot(id));
  }, [id, load]);

  if (error) return <NotFound error={error} onRetry={load} />;
  if (!event) return <Loading />;

  const started = event.hasStarted;
  const open = event.seatsLeft > 0;
  // Every seat is spoken for, but some of those are ten-minute holds that may
  // lapse. Calling that "sold out" would be wrong, and it is the difference
  // between leaving and joining the queue.
  const onlyHolds = !open && event.seatsOnHold > 0;

  return (
    <Screen>
      <NavBar />
      <Body>
        <EventCard event={event} />

        {spot ? <YourSpot eventId={id} /> : null}

        <section>
          <GroupLabel>How it works</GroupLabel>
          <Rows>
            {steps(open).map((step, i) => (
              <Row key={step.title}>
                <span className="flex size-7 shrink-0 items-center justify-center rounded-full bg-fill text-[15px] font-semibold text-muted">
                  {i + 1}
                </span>
                <span className="flex-1 py-2.5">
                  <span className="block text-[17px]">{step.title}</span>
                  <span className="block text-[13px] text-muted">{step.sub}</span>
                </span>
              </Row>
            ))}
          </Rows>
          <GroupNote>
            Only the organiser can see who&rsquo;s attending{open ? "" : " or waiting"}.
          </GroupNote>
        </section>

        {onlyHolds ? (
          <p className="text-[13px] leading-[1.4] text-muted">
            Every seat is taken or on hold while someone confirms their email. Holds expire after
            10 minutes &mdash; join the waitlist and the next seat to open is yours.
          </p>
        ) : null}

        {!spot && !started ? (
          <p className="text-[13px] leading-[1.4] text-muted">
            Already registered on another device?{" "}
            <Link href={`/events/${id}/cancel`} className="text-accent">
              Cancel your spot
            </Link>{" "}
            using the email you signed up with.
          </p>
        ) : null}
      </Body>

      <Footer
        primary={
          started ? (
            <Button variant="secondary" disabled>
              Registration closed
            </Button>
          ) : (
            <Link
              href={`/events/${id}/signup`}
              className="press inline-flex min-h-[50px] w-full items-center justify-center rounded-[var(--radius-button)] bg-accent text-[17px] font-semibold text-on-accent"
            >
              {open ? "Reserve Your Seat" : "Join the Waitlist"}
            </Link>
          )
        }
        secondary={
          spot && !started ? (
            <Link href={`/events/${id}/cancel`} className="press inline-flex min-h-11 items-center text-[17px] text-accent">
              Cancel My Spot
            </Link>
          ) : null
        }
      />
    </Screen>
  );
}

function steps(open: boolean) {
  return open
    ? [
        { title: "Reserve your seat", sub: "We hold it for you for 10 minutes" },
        { title: "Enter your 6-digit code", sub: "Confirms the email is yours" },
        { title: "You're in", sub: "Your seat is confirmed straight away" },
      ]
    : [
        { title: "Join the waitlist", sub: "Just your name and email" },
        { title: "Enter your 6-digit code", sub: "Confirms the email is yours" },
        { title: "Get the next seat that opens", sub: "Automatically, and we'll email you" },
      ];
}

/** A strip back to whatever this browser already started or holds. */
function YourSpot({ eventId }: { eventId: string }) {
  return (
    <Rows>
      <Link href={`/events/${eventId}/ticket`} className="press flex min-h-[60px] items-center gap-3 px-4">
        <span className="flex-1">
          <span className="block text-[17px]">Your spot</span>
          <span className="block text-[13px] text-muted">Pick up where you left off</span>
        </span>
        <Chevron />
      </Link>
    </Rows>
  );
}

/**
 * Two different failures, two different screens.
 *
 * An event that does not exist will not start existing, so that page offers a
 * way home and no retry. A network or server failure might well work on the
 * second try, so that one offers the retry.
 */
function NotFound({ error, onRetry }: { error: ApiError | Error; onRetry: () => void }) {
  const retryable = isRetryable(error);
  return (
    <Screen>
      <NavBar />
      <Body>
        <div className="pt-16 text-center">
          <h1 className="text-[34px] font-bold leading-[1.12] tracking-[-0.022em]">
            {retryable ? "Can't load this event" : "Event not found"}
          </h1>
          <p className="mx-auto mt-3 max-w-[32ch] text-[15px] leading-[1.45] text-muted">
            {retryable
              ? "We couldn't reach the server. Nothing has changed \u2014 please try again."
              : "This link doesn't lead to an event. It may have been mistyped, or the event may have been removed."}
          </p>
        </div>
      </Body>
      <Footer
        primary={
          retryable ? (
            <Button onClick={onRetry}>Try Again</Button>
          ) : (
            <Link
              href="/"
              className="press inline-flex min-h-[50px] w-full items-center justify-center rounded-[var(--radius-button)] bg-accent text-[17px] font-semibold text-on-accent"
            >
              Back to Seats
            </Link>
          )
        }
        secondary={
          retryable ? (
            <Link href="/" className="press inline-flex min-h-11 items-center text-[17px] text-accent">
              Back to Seats
            </Link>
          ) : null
        }
      />
    </Screen>
  );
}
