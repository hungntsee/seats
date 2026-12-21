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
import { Button, Card, Field, Notice, StatusPill, WakingNotice, inputClass } from "../../components/ui";

export default function EventPage({ params }: { params: Promise<{ id: string }> }) {
  const { id } = use(params);

  const [event, setEvent] = useState<EventView | null>(null);
  const [loadError, setLoadError] = useState<string | null>(null);
  const [waking, setWaking] = useState(false);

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
      <div className="space-y-4">
        <div className="h-7 w-2/3 animate-pulse rounded bg-line" />
        <div className="h-24 animate-pulse rounded-xl bg-line" />
        {waking && <WakingNotice />}
      </div>
    );
  }

  return (
    <div className="space-y-8">
      <EventHeader event={event} />

      {event.hasStarted ? (
        <Notice kind="info">This event has started. Signing up and cancelling are closed.</Notice>
      ) : (
        <div className="grid gap-6 md:grid-cols-2">
          <SignupFlow eventId={id} onChanged={load} />
          <CancelFlow eventId={id} onChanged={load} />
        </div>
      )}

      <div className="grid gap-6 md:grid-cols-2">
        <AttendeeList title="Confirmed" empty="Nobody has a seat yet." people={event.confirmed} />
        <AttendeeList title="Waitlist" empty="Nobody is waiting." people={event.waitlist} numbered />
      </div>
    </div>
  );
}

function EventHeader({ event }: { event: EventView }) {
  const starts = new Date(event.startsAt);
  return (
    <header className="space-y-4">
      <h1 className="text-2xl font-semibold tracking-tight">{event.title}</h1>
      <p className="text-muted">
        {starts.toLocaleString(undefined, {
          weekday: "long",
          day: "numeric",
          month: "long",
          year: "numeric",
          hour: "2-digit",
          minute: "2-digit",
        })}
      </p>
      <dl className="flex flex-wrap gap-x-8 gap-y-3 rounded-xl border border-line bg-white px-5 py-4 text-sm">
        <Stat label="Seats left" value={event.seatsLeft} emphasis />
        <Stat label="Confirmed" value={`${event.seatsTaken} of ${event.capacity}`} />
        <Stat label="Held, not confirmed" value={event.seatsOnHold} />
        <Stat label="Waiting" value={event.waitlist.length} />
      </dl>
      {event.seatsOnHold > 0 && (
        <p className="text-xs text-muted">
          Seats being held count as taken. If someone does not enter their code within 10 minutes, their seat comes
          back and the first person on the waitlist takes it.
        </p>
      )}
    </header>
  );
}

function Stat({ label, value, emphasis }: { label: string; value: string | number; emphasis?: boolean }) {
  return (
    <div>
      <dt className="text-xs uppercase tracking-wide text-muted">{label}</dt>
      <dd className={emphasis ? "text-xl font-semibold" : "text-lg"}>{value}</dd>
    </div>
  );
}

function AttendeeList({
  title,
  people,
  empty,
  numbered,
}: {
  title: string;
  people: EventView["confirmed"];
  empty: string;
  numbered?: boolean;
}) {
  return (
    <Card>
      <h2 className="font-medium">
        {title} <span className="text-muted">({people.length})</span>
      </h2>
      {people.length === 0 ? (
        <p className="mt-3 text-sm text-muted">{empty}</p>
      ) : (
        <ol className="mt-3 space-y-2 text-sm">
          {people.map((p, i) => (
            <li key={`${p.name}-${i}`} className="flex items-baseline gap-2">
              {numbered && <span className="w-5 shrink-0 text-muted">{p.position ?? i + 1}.</span>}
              <span>{p.name}</span>
            </li>
          ))}
        </ol>
      )}
      {/* Only names are shown: the API never returns an address. */}
    </Card>
  );
}

/** Sign up, then enter the code from the email. */
function SignupFlow({ eventId, onChanged }: { eventId: string; onChanged: () => Promise<void> }) {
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

  if (step === "done" && result) {
    return (
      <Card>
        <div className="flex items-center justify-between">
          <h2 className="font-medium">Your place</h2>
          <StatusPill status={result.status} />
        </div>
        <Notice kind="success">{result.message}</Notice>
        {result.waitlistPosition && (
          <p className="mt-3 text-sm text-muted">
            You are number {result.waitlistPosition} on the waitlist. We will email you if a seat opens up.
          </p>
        )}
      </Card>
    );
  }

  return (
    <Card>
      <h2 className="font-medium">Sign up</h2>

      {step === "form" && (
        <form
          className="mt-4 space-y-4"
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
            <input className={inputClass} value={name} onChange={(e) => setName(e.target.value)} maxLength={100} required />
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
          <Button type="submit" pending={pending}>
            Sign up
          </Button>
        </form>
      )}

      {step === "code" && signup && (
        <form
          className="mt-4 space-y-4"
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
            <p className="text-sm text-muted">
              The seat is held until{" "}
              {new Date(signup.expiresAt).toLocaleTimeString(undefined, { hour: "2-digit", minute: "2-digit" })}.
            </p>
          )}
          <Field label="Code from your email" hint="Six digits.">
            <input
              className={inputClass}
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
          <div className="flex flex-wrap gap-3">
            <Button type="submit" pending={pending} disabled={code.length !== 6}>
              Confirm
            </Button>
            <Button
              type="button"
              variant="ghost"
              onClick={() =>
                void run(
                  () => api.resend(signup.signupId),
                  (value) => setInfo(value.message),
                )
              }
            >
              Send a new code
            </Button>
          </div>
          <p className="text-xs text-muted">A new code does not extend the 10 minutes.</p>
        </form>
      )}
    </Card>
  );
}

/** Cancel: ask for a code by email, then enter it. */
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
      <Card>
        <h2 className="font-medium">Cancelled</h2>
        <Notice kind="success">{result.message}</Notice>
        {result.promotedCount > 0 && (
          <p className="mt-3 text-sm text-muted">
            The first person on the waitlist has taken the seat and has been emailed.
          </p>
        )}
      </Card>
    );
  }

  return (
    <Card>
      <h2 className="font-medium">Cancel a place</h2>
      <p className="mt-1.5 text-sm text-muted">
        We email a code to the address that signed up, so nobody can cancel someone else&apos;s place.
      </p>

      {step === "form" && (
        <form
          className="mt-4 space-y-4"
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
          <Button type="submit" variant="ghost" pending={pending}>
            Email me a cancellation code
          </Button>
        </form>
      )}

      {step === "code" && (
        <form
          className="mt-4 space-y-4"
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
              className={inputClass}
              value={code}
              onChange={(e) => setCode(e.target.value.replace(/\D/g, "").slice(0, 6))}
              inputMode="numeric"
              autoComplete="one-time-code"
              placeholder="123456"
              required
            />
          </Field>
          {error && <Notice kind="error">{error}</Notice>}
          <Button type="submit" pending={pending} disabled={code.length !== 6}>
            Give up my place
          </Button>
        </form>
      )}
    </Card>
  );
}
