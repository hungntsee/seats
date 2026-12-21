"use client";

import { use, useCallback, useEffect, useState } from "react";

import {
  api,
  ApiError,
  newIdempotencyKey,
  type CancelResult,
  type EventView,
  type SignupResult,
  type VerifyResult,
} from "@/lib/api";
import {
  Button,
  Card,
  Field,
  Meter,
  Notice,
  Sheet,
  StatusPill,
  Steps,
  WakingNotice,
  inputClass,
} from "../../components/ui";

export default function EventPage({ params }: { params: Promise<{ id: string }> }) {
  const { id } = use(params);

  const [event, setEvent] = useState<EventView | null>(null);
  const [loadError, setLoadError] = useState<string | null>(null);
  const [waking, setWaking] = useState(false);
  const [cancelOpen, setCancelOpen] = useState(false);

  const load = useCallback(async () => {
    const wakeTimer = setTimeout(() => setWaking(true), 3000);
    try {
      setEvent(await api.getEvent(id));
      setLoadError(null);
    } catch (err) {
      setLoadError(err instanceof ApiError ? err.message : "Could not reach the server.");
    } finally {
      clearTimeout(wakeTimer);
      setWaking(false);
    }
  }, [id]);

  useEffect(() => {
    void load();
  }, [load]);

  if (loadError && !event) {
    return (
      <div className="space-y-4">
        <Notice kind="error">{loadError}</Notice>
        {waking && <WakingNotice />}
        <Button variant="ghost" onClick={() => void load()}>
          Try again
        </Button>
      </div>
    );
  }

  if (!event) {
    return (
      <div className="mx-auto max-w-xl space-y-6">
        <div className="h-44 animate-pulse rounded-[var(--radius-card)] bg-fill" />
        <div className="h-72 animate-pulse rounded-[var(--radius-card)] bg-fill" />
        {waking && <WakingNotice />}
      </div>
    );
  }

  return (
    <div className="mx-auto max-w-xl space-y-6">
      <EventHero event={event} />

      {event.hasStarted ? (
        <Card>
          <h2 className="text-[17px] font-semibold">Signups are closed</h2>
          <p className="mt-2 text-[15px] text-muted">
            This event has started, so no one can take a seat or give one up now.
          </p>
        </Card>
      ) : (
        <SignupFlow event={event} onChanged={load} />
      )}

      <Attendees event={event} />

      {!event.hasStarted && (
        <button
          type="button"
          onClick={() => setCancelOpen(true)}
          className="press mx-auto block pb-2 text-[15px] text-muted underline underline-offset-4"
        >
          I already have a place and want to cancel
        </button>
      )}

      {cancelOpen && (
        <Sheet title="Cancel your place" onClose={() => setCancelOpen(false)}>
          <CancelFlow eventId={id} onChanged={load} />
        </Sheet>
      )}
    </div>
  );
}

function EventHero({ event }: { event: EventView }) {
  const starts = new Date(event.startsAt);
  const soldOut = event.seatsLeft === 0;
  return (
    <section className="overflow-hidden rounded-[var(--radius-card)] bg-elevated shadow-[0_1px_2px_rgba(0,0,0,0.04)]">
      {/* A plain tinted band rather than a stock photo: nothing here pretends
          to be a real venue. */}
      <div className="relative h-28 bg-[linear-gradient(135deg,var(--tint)_0%,color-mix(in_oklab,var(--tint),#000_35%)_100%)] sm:h-32">
        <span className="material absolute bottom-4 left-5 rounded-full px-3 py-1 text-[13px] font-medium text-ink">
          {soldOut ? "Sold out · waitlist open" : `${event.seatsLeft} of ${event.capacity} seats left`}
        </span>
      </div>

      <div className="space-y-5 p-6">
        <div className="space-y-2">
          <h1 className="text-[34px] font-bold leading-[1.12] tracking-[var(--tracking-title)]">{event.title}</h1>
          <p className="text-[17px] text-muted">
            {starts.toLocaleString(undefined, {
              weekday: "long",
              day: "numeric",
              month: "long",
              year: "numeric",
              hour: "2-digit",
              minute: "2-digit",
            })}
          </p>
        </div>

        <div className="space-y-2">
          <Meter value={event.seatsTaken + event.seatsOnHold} max={event.capacity} />
          <div className="flex flex-wrap gap-x-6 gap-y-1 text-[13px] text-muted">
            <span>
              <strong className="font-semibold text-ink">{event.seatsTaken}</strong> confirmed
            </span>
            <span>
              <strong className="font-semibold text-ink">{event.seatsOnHold}</strong> held, not confirmed
            </span>
            <span>
              <strong className="font-semibold text-ink">{event.waitlist.length}</strong> waiting
            </span>
          </div>
        </div>

        {event.seatsOnHold > 0 && (
          <p className="text-[13px] text-faint">
            Held seats count as taken. If a code is not entered within 10 minutes, the seat comes back and the first
            person on the waitlist takes it.
          </p>
        )}
      </div>
    </section>
  );
}

/**
 * How full the event is, and how long the queue is — without naming anybody.
 * Other people's names are nobody else's business, so the page shows places,
 * not persons.
 */
function Attendees({ event }: { event: EventView }) {
  const taken = event.seatsTaken;
  const held = event.seatsOnHold;
  const free = Math.max(0, event.capacity - taken - held);
  const waiting = event.waitlist.length;
  if (taken === 0 && held === 0 && waiting === 0) return null;

  return (
    <Card>
      <h2 className="text-[17px] font-semibold">
        Seats <span className="font-normal text-faint">{taken + held} of {event.capacity}</span>
      </h2>
      <div className="mt-3 flex flex-wrap gap-2">
        {Array.from({ length: taken }, (_, i) => (
          <Seat key={`t-${i}`} tone="taken" label={`Seat ${i + 1}: taken`} />
        ))}
        {Array.from({ length: held }, (_, i) => (
          <Seat key={`h-${i}`} tone="held" label={`Seat ${taken + i + 1}: held, not confirmed`} />
        ))}
        {Array.from({ length: free }, (_, i) => (
          <Seat key={`f-${i}`} tone="free" label={`Seat ${taken + held + i + 1}: free`} />
        ))}
      </div>
      <p className="mt-3 text-[13px] text-faint">
        Filled is confirmed, outlined is held for someone entering their code, empty is free.
      </p>

      {waiting > 0 && (
        <>
          <h2 className="mt-6 text-[17px] font-semibold">
            Queue <span className="font-normal text-faint">{waiting}</span>
          </h2>
          <ol className="mt-3 flex flex-wrap gap-2">
            {event.waitlist.map((p, i) => (
              <li
                key={`q-${i}`}
                className="flex h-9 min-w-11 items-center justify-center rounded-full bg-fill px-3 text-[15px] font-medium tabular-nums text-muted"
              >
                #{p.position || i + 1}
              </li>
            ))}
          </ol>
          <p className="mt-3 text-[13px] text-faint">
            Everyone keeps the place they signed up for. The first in the queue takes the next seat that frees.
          </p>
        </>
      )}
    </Card>
  );
}

function Seat({ tone, label }: { tone: "taken" | "held" | "free"; label: string }) {
  const styles = {
    taken: "bg-accent",
    held: "border-2 border-dashed border-accent bg-transparent",
    free: "bg-fill",
  }[tone];
  return <span title={label} aria-label={label} role="img" className={`h-9 w-9 rounded-full ${styles}`} />;
}

/** Sign up, then enter the code from the email. */
function SignupFlow({ event, onChanged }: { event: EventView; onChanged: () => Promise<void> }) {
  const eventId = event.id;
  const [step, setStep] = useState<"form" | "code" | "done">("form");
  const [name, setName] = useState("");
  const [email, setEmail] = useState("");
  const [code, setCode] = useState("");
  const [signup, setSignup] = useState<SignupResult | null>(null);
  const [result, setResult] = useState<VerifyResult | null>(null);
  const [pending, setPending] = useState(false);
  const [waking, setWaking] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [info, setInfo] = useState<string | null>(null);
  const [fieldErrors, setFieldErrors] = useState<Record<string, string>>({});

  async function run<T>(work: () => Promise<T>, after: (value: T) => void) {
    setPending(true);
    setError(null);
    setInfo(null);
    setFieldErrors({});
    const wakeTimer = setTimeout(() => setWaking(true), 3000);
    try {
      after(await work());
    } catch (err) {
      if (err instanceof ApiError) {
        setError(err.message);
        setFieldErrors(err.fields ?? {});
      } else {
        setError("Could not reach the server. Please try again.");
      }
    } finally {
      clearTimeout(wakeTimer);
      setWaking(false);
      setPending(false);
    }
  }

  const stepIndex = step === "form" ? 0 : step === "code" ? 1 : 2;
  const soldOut = event.seatsLeft === 0;

  return (
    <Card>
      <div className="space-y-5">
        <div className="space-y-4">
          <div className="flex items-baseline justify-between gap-3">
            <h2 className="text-[20px] font-semibold tracking-[-0.01em]">
              {step === "done" && result
                ? result.status === "confirmed"
                  ? "You have a seat"
                  : "You are on the list"
                : soldOut
                  ? "Join the waitlist"
                  : "Take a seat"}
            </h2>
            {step === "done" && result && <StatusPill status={result.status} />}
          </div>
          {step !== "done" && <Steps steps={["Details", "Code", "Done"]} current={stepIndex} />}
        </div>

        {step === "form" && (
          <form
            className="space-y-5"
            onSubmit={(e) => {
              e.preventDefault();
              void run(
                // One key per attempt, so a double click cannot take two seats.
                () => api.signUp(eventId, { name: name.trim(), email: email.trim() }, newIdempotencyKey()),
                (value) => {
                  setSignup(value);
                  setStep("code");
                  void onChanged();
                },
              );
            }}
          >
            <Field label="Name" error={fieldErrors.name}>
              <input
                className={inputClass}
                value={name}
                onChange={(e) => setName(e.target.value)}
                maxLength={100}
                required
              />
            </Field>
            <Field label="Email" hint="We send a 6-digit code, never a link." error={fieldErrors.email}>
              <input
                className={inputClass}
                type="email"
                value={email}
                onChange={(e) => setEmail(e.target.value)}
                required
              />
            </Field>
            {error && <Notice kind="error">{error}</Notice>}
            {waking && <WakingNotice />}
            <Button type="submit" pending={pending} className="w-full">
              {soldOut ? "Join the waitlist" : "Hold my seat"}
            </Button>
            <p className="text-center text-[13px] text-faint">
              {soldOut
                ? "You keep your place in the queue by entering the code."
                : "The seat is held for 10 minutes while you enter the code."}
            </p>
          </form>
        )}

        {step === "code" && signup && (
          <form
            className="space-y-5"
            onSubmit={(e) => {
              e.preventDefault();
              void run(
                () => api.verify(signup.signupId, code.trim()),
                (value) => {
                  setResult(value);
                  setStep("done");
                  void onChanged();
                },
              );
            }}
          >
            <Notice kind="info">{signup.message}</Notice>
            {signup.status === "held" && signup.expiresAt && (
              <p className="text-[15px] text-muted">
                The seat is held until{" "}
                {new Date(signup.expiresAt).toLocaleTimeString(undefined, { hour: "2-digit", minute: "2-digit" })}.
              </p>
            )}
            <Field label="Code from your email" hint="Six digits.">
              <input
                className={`${inputClass} text-center text-[28px] font-semibold tracking-[0.3em] tabular-nums`}
                value={code}
                onChange={(e) => setCode(e.target.value.replace(/\D/g, "").slice(0, 6))}
                inputMode="numeric"
                autoComplete="one-time-code"
                placeholder="123456"
                required
              />
            </Field>
            {error && <Notice kind="error">{error}</Notice>}
            {info && <Notice kind="info">{info}</Notice>}
            {waking && <WakingNotice />}
            <Button type="submit" pending={pending} disabled={code.length !== 6} className="w-full">
              Confirm
            </Button>
            <div className="space-y-1 text-center">
              <Button
                type="button"
                variant="ghost"
                className="w-full"
                onClick={() =>
                  void run(
                    () => api.resend(signup.signupId),
                    (value) => setInfo(value.message),
                  )
                }
              >
                Send a new code
              </Button>
              <p className="text-[13px] text-faint">A new code does not extend the 10 minutes.</p>
            </div>
          </form>
        )}

        {/* The ticket: one number, and what happens next. */}
        {step === "done" && result && (
          <div className="space-y-4">
            {result.status === "confirmed" ? (
              <div className="rounded-[var(--radius-field)] bg-success-soft px-4 py-7 text-center">
                <p className="text-[44px] leading-none text-success">✓</p>
                <p className="mt-3 text-[17px] font-semibold">Your seat is confirmed</p>
                <p className="mt-1 text-[15px] text-muted">{event.title}</p>
              </div>
            ) : (
              <div className="rounded-[var(--radius-field)] bg-warning-soft px-4 py-6 text-center">
                <p className="text-[13px] font-medium text-warning">Your place in the queue</p>
                <p className="mt-1 text-[56px] font-bold leading-none tabular-nums text-warning">
                  #{result.waitlistPosition ?? "—"}
                </p>
                <p className="mt-2 text-[15px] text-muted">
                  {result.waitlistPosition && result.waitlistPosition > 1
                    ? `${result.waitlistPosition - 1} ahead of you`
                    : "You are next in line"}
                </p>
              </div>
            )}
            <p className="text-center text-[15px] text-muted">{result.message}</p>
          </div>
        )}
      </div>
    </Card>
  );
}

/** Cancel: ask for a code by email, then enter it. Lives in a sheet. */
function CancelFlow({ eventId, onChanged }: { eventId: string; onChanged: () => Promise<void> }) {
  const [step, setStep] = useState<"form" | "code" | "done">("form");
  const [email, setEmail] = useState("");
  const [code, setCode] = useState("");
  const [result, setResult] = useState<CancelResult | null>(null);
  const [pending, setPending] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [info, setInfo] = useState<string | null>(null);

  async function run<T>(work: () => Promise<T>, after: (value: T) => void) {
    setPending(true);
    setError(null);
    try {
      after(await work());
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "Could not reach the server. Please try again.");
    } finally {
      setPending(false);
    }
  }

  if (step === "done" && result) {
    return (
      <div className="space-y-4">
        <Notice kind="success">{result.message}</Notice>
        {result.promotedCount > 0 && (
          <p className="text-[15px] text-muted">
            The first person on the waitlist has taken the seat and has been emailed.
          </p>
        )}
      </div>
    );
  }

  return (
    <div className="space-y-5">
      <Steps steps={["Your email", "Code"]} current={step === "form" ? 0 : 1} />
      <p className="text-[15px] text-muted">
        We email a code to the address that signed up, so nobody can cancel someone else&apos;s place.
      </p>

      {step === "form" && (
        <form
          className="space-y-5"
          onSubmit={(e) => {
            e.preventDefault();
            void run(
              () => api.requestCancel(eventId, email.trim()),
              (value) => {
                setInfo(value.message);
                setStep("code");
              },
            );
          }}
        >
          <Field label="Your email">
            <input
              className={inputClass}
              type="email"
              value={email}
              onChange={(e) => setEmail(e.target.value)}
              required
            />
          </Field>
          {error && <Notice kind="error">{error}</Notice>}
          <Button type="submit" pending={pending} className="w-full">
            Email me a cancellation code
          </Button>
        </form>
      )}

      {step === "code" && (
        <form
          className="space-y-5"
          onSubmit={(e) => {
            e.preventDefault();
            void run(
              () => api.confirmCancel(eventId, email.trim(), code.trim()),
              (value) => {
                setResult(value);
                setStep("done");
                void onChanged();
              },
            );
          }}
        >
          {info && <Notice kind="info">{info}</Notice>}
          <Field label="Cancellation code" hint="Six digits.">
            <input
              className={`${inputClass} text-center text-[28px] font-semibold tracking-[0.3em] tabular-nums`}
              value={code}
              onChange={(e) => setCode(e.target.value.replace(/\D/g, "").slice(0, 6))}
              inputMode="numeric"
              autoComplete="one-time-code"
              placeholder="123456"
              required
            />
          </Field>
          {error && <Notice kind="error">{error}</Notice>}
          <Button type="submit" pending={pending} disabled={code.length !== 6} className="w-full">
            Give up my place
          </Button>
        </form>
      )}
    </div>
  );
}
