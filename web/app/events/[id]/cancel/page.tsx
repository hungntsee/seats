"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { use, useEffect, useState } from "react";

import { CodeInput, DemoCode } from "@/app/components/code";
import { Body, Footer, NavBar, Screen, Title } from "@/app/components/screen";
import { Button, Field, GroupNote, inputClass, Notice, Row, Rows } from "@/app/components/ui";
import { api, ApiError, type EventView } from "@/lib/api";
import { dayAndMonth, time } from "@/lib/format";
import { clearSpot, readSpot } from "@/lib/spot";

/**
 * Giving a place up, in two steps: the address, then the code sent to it.
 *
 * Knowing somebody's address is not enough to cancel their seat, which is why
 * there is a second step at all.
 */
export default function CancelPage({ params }: { params: Promise<{ id: string }> }) {
  const { id } = use(params);
  const router = useRouter();

  const [step, setStep] = useState<1 | 2>(1);
  const [email, setEmail] = useState("");
  const [code, setCode] = useState("");
  const [demo, setDemo] = useState<string | undefined>();
  const [problem, setProblem] = useState<string | null>(null);
  const [fields, setFields] = useState<Record<string, string>>({});
  const [busy, setBusy] = useState(false);
  const [done, setDone] = useState<{ promoted: number; freedSeat: boolean } | null>(null);
  const [event, setEvent] = useState<EventView | null>(null);

  // Prefilled from the ticket this browser holds, if it holds one.
  useEffect(() => {
    const spot = readSpot(id);
    if (spot?.email) setEmail(spot.email);
  }, [id]);

  // Only for the screen at the end, which says what was given up.
  useEffect(() => {
    api.getEvent(id).then(setEvent).catch(() => undefined);
  }, [id]);

  async function requestCode() {
    setBusy(true);
    setProblem(null);
    setFields({});
    try {
      const result = await api.requestCancel(id, email.trim());
      setDemo(result.demoCode);
      setStep(2);
    } catch (e) {
      if (e instanceof ApiError) {
        if (e.fields) setFields(e.fields);
        else setProblem(e.message);
      } else {
        setProblem("We couldn't reach the server. Nothing has changed.");
      }
    } finally {
      setBusy(false);
    }
  }

  async function confirm(entered: string) {
    setBusy(true);
    setProblem(null);
    try {
      const result = await api.confirmCancel(id, email.trim(), entered);
      clearSpot(id);
      setDone({ promoted: result.promotedCount, freedSeat: result.freedSeat });
    } catch (e) {
      setCode("");
      setProblem(e instanceof ApiError ? e.message : "We couldn't reach the server. Nothing has changed.");
    } finally {
      setBusy(false);
    }
  }

  if (done) {
    return (
      <Screen>
        <NavBar back={`/events/${id}`} label="Event" />
        <Body>
          <div className="flex flex-col items-center gap-2 pt-3 text-center">
            <span className="flex size-16 items-center justify-center rounded-full bg-fill">
              <svg
                width="30"
                height="30"
                viewBox="0 0 24 24"
                fill="none"
                stroke="var(--label-2)"
                strokeWidth="2.2"
                strokeLinecap="round"
                strokeLinejoin="round"
                aria-hidden="true"
              >
                <path d="M5 12.5l4.5 4.5L19 7.5" />
              </svg>
            </span>
            <h1 className="mt-2 text-[34px] font-bold leading-[1.12] tracking-[-0.022em]">
              Spot Cancelled
            </h1>
            <p className="text-[15px] leading-[1.45] text-muted">
              {done.promoted > 0
                ? "The first person on the waitlist already has the seat, and we\u2019ve emailed them."
                : done.freedSeat
                  ? "The seat is free again for whoever takes it next."
                  : "You\u2019re off the waitlist. Nobody else is affected."}
            </p>
          </div>

          <section className="overflow-hidden rounded-[var(--radius-card)] bg-surface">
            <div className="flex flex-col gap-1 px-5 py-[18px]">
              <span className="text-[13px] font-semibold tracking-[0.04em] text-muted">CANCELLED</span>
              <span className="text-[20px] font-bold tracking-[-0.01em]">{event?.title ?? "This event"}</span>
            </div>
            <div className="grid grid-cols-2 gap-3.5 border-t-[1.5px] border-dashed border-line px-5 pb-5 pt-4">
              <Detail label="Date" value={event ? dayAndMonth(event.startsAt) : "\u2014"} />
              <Detail label="Time" value={event ? time(event.startsAt) : "\u2014"} />
            </div>
          </section>

          {event && !event.hasStarted ? (
            <section>
              <Rows>
                <Row>
                  <Link
                    href={`/events/${id}/signup`}
                    className="press flex-1 py-2.5 text-[17px] text-accent"
                  >
                    {event.seatsLeft > 0 ? "Sign up again" : "Join the waitlist"}
                  </Link>
                </Row>
              </Rows>
              <GroupNote>
                Signing up again puts you at the back of the line, not back where you were.
              </GroupNote>
            </section>
          ) : null}
        </Body>
        <Footer
          primary={
            <Link
              href={`/events/${id}`}
              className="press inline-flex min-h-[50px] w-full items-center justify-center rounded-[var(--radius-button)] bg-accent text-[17px] font-semibold text-on-accent"
            >
              Back to Event
            </Link>
          }
        />
      </Screen>
    );
  }

  if (step === 1) {
    return (
      <Screen>
        <NavBar back={`/events/${id}`} label="Event" />
        <Body>
          <Title eyebrow="Step 1 of 2" sub="We'll email you a code to confirm the spot is yours.">
            Cancel Your Spot
          </Title>

          {problem ? <Notice tone="error">{problem}</Notice> : null}

          <form
            className="pt-2"
            onSubmit={(e) => {
              e.preventDefault();
              if (email.trim() && !busy) void requestCode();
            }}
          >
            <Field label="Email" error={fields.email} hint="The address you signed up with.">
              <input
                className={inputClass}
                value={email}
                onChange={(e) => setEmail(e.target.value)}
                placeholder="you@example.com"
                type="email"
                inputMode="email"
                autoComplete="email"
              />
            </Field>
            <button type="submit" className="hidden" aria-hidden="true" tabIndex={-1} />
          </form>
        </Body>

        <Footer
          primary={
            <Button onClick={() => void requestCode()} disabled={!email.trim()} busy={busy}>
              Email Me a Code
            </Button>
          }
          secondary={
            <Link href={`/events/${id}`} className="press inline-flex min-h-11 items-center text-[17px] text-accent">
              Keep My Spot
            </Link>
          }
        />
      </Screen>
    );
  }

  return (
    <Screen>
      <NavBar back={`/events/${id}`} label="Event" />
      <Body>
        <Title eyebrow="Step 2 of 2" sub={`We sent a cancellation code to ${email.trim()}`}>
          Cancel Your Spot
        </Title>

        <div className="flex flex-col gap-4 pt-2">
          {/* No onComplete here, unlike the verify screen: cancelling is the
              destructive step, so entering the code must not carry it out.
              The code only fills the boxes; Cancel My Spot does the rest. */}
          <CodeInput value={code} onChange={setCode} disabled={busy} label="Cancellation code" />
          <DemoCode code={demo} onFill={setCode} />
          <p className="text-center text-[13px] leading-[1.4] text-muted">
            If that address is registered, the code is on its way. Nothing is cancelled
            until you confirm below.
          </p>
        </div>

        {problem ? <Notice tone="error">{problem}</Notice> : null}
      </Body>

      <Footer
        primary={
          <Button variant="danger" onClick={() => void confirm(code)} disabled={code.length !== 6} busy={busy}>
            Cancel My Spot
          </Button>
        }
        secondary={
          <button
            type="button"
            onClick={() => router.push(`/events/${id}`)}
            className="press inline-flex min-h-11 items-center text-[17px] text-accent"
          >
            Keep My Spot
          </button>
        }
      />
    </Screen>
  );
}

function Detail({ label, value }: { label: string; value: string }) {
  return (
    <div>
      <div className="text-[13px] text-muted">{label}</div>
      <div className="text-[17px] font-semibold">{value}</div>
    </div>
  );
}
