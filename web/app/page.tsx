"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useState } from "react";

import { api, ApiError, DEMO_EVENT_ID, newIdempotencyKey } from "@/lib/api";
import { Button, Card, Field, Notice, WakingNotice, inputClass } from "./components/ui";

/** Default start time: a week from now, rounded to the next hour. */
function defaultStart(): string {
  const d = new Date(Date.now() + 7 * 24 * 60 * 60 * 1000);
  d.setMinutes(0, 0, 0);
  const pad = (n: number) => String(n).padStart(2, "0");
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}T${pad(d.getHours())}:00`;
}

export default function CreateEventPage() {
  const router = useRouter();
  const [title, setTitle] = useState("");
  const [startsAt, setStartsAt] = useState(defaultStart);
  const [capacity, setCapacity] = useState("3");
  const [pending, setPending] = useState(false);
  const [waking, setWaking] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [fieldErrors, setFieldErrors] = useState<Record<string, string>>({});

  async function onSubmit(e: React.FormEvent) {
    e.preventDefault();
    setPending(true);
    setError(null);
    setFieldErrors({});
    // A cold start can take a few seconds; after 3, say so.
    const wakeTimer = setTimeout(() => setWaking(true), 3000);

    try {
      const event = await api.createEvent(
        {
          title: title.trim(),
          // The input is local time; the API stores UTC.
          startsAt: new Date(startsAt).toISOString(),
          capacity: Number(capacity),
        },
        newIdempotencyKey(),
      );
      router.push(`/events/${event.id}`);
    } catch (err) {
      if (err instanceof ApiError) {
        setError(err.message);
        setFieldErrors(err.fields ?? {});
      } else {
        setError("Could not reach the server. Please try again.");
      }
      setPending(false);
    } finally {
      clearTimeout(wakeTimer);
      setWaking(false);
    }
  }

  return (
    <div className="space-y-10">
      <section className="space-y-4 pt-2 text-center">
        <h1 className="text-[40px] font-bold leading-[1.08] tracking-[var(--tracking-title)] sm:text-[48px]">
          Seats that never
          <br />
          go to two people
        </h1>
        <p className="mx-auto max-w-xl text-[17px] text-muted">
          Give an event a name, a time and a number of seats. Attendees confirm with a code sent to their email, and
          when it is full the waitlist fills itself as seats come free.
        </p>
      </section>

      <div className="grid items-start gap-6 lg:grid-cols-[minmax(0,1fr)_320px]">
        <Card>
          <h2 className="text-[20px] font-semibold tracking-[-0.01em]">Create an event</h2>
          <form onSubmit={onSubmit} className="mt-5 space-y-6">
            <Field label="Title" error={fieldErrors.title}>
              <input
                className={inputClass}
                value={title}
                onChange={(e) => setTitle(e.target.value)}
                placeholder="Product demo night"
                maxLength={200}
                required
              />
            </Field>

            <div className="grid gap-6 sm:grid-cols-2">
              <Field label="Starts at" hint="Your local time." error={fieldErrors.startsAt}>
                <input
                  className={inputClass}
                  type="datetime-local"
                  value={startsAt}
                  onChange={(e) => setStartsAt(e.target.value)}
                  required
                />
              </Field>
              <Field label="Seats" hint="Cannot be changed later." error={fieldErrors.capacity}>
                <input
                  className={inputClass}
                  type="number"
                  min={1}
                  max={100000}
                  value={capacity}
                  onChange={(e) => setCapacity(e.target.value)}
                  required
                />
              </Field>
            </div>

            {error && <Notice kind="error">{error}</Notice>}
            {waking && <WakingNotice />}

            <div className="flex flex-wrap items-center gap-x-4 gap-y-2 pt-1">
              <Button type="submit" pending={pending}>
                Create event
              </Button>
              <span className="text-[13px] text-faint">Anyone with the link can view and sign up.</span>
            </div>
          </form>
        </Card>

        <div className="space-y-6">
          <Card>
            <p className="text-[13px] font-medium text-accent">Sample event</p>
            <h2 className="mt-1 text-[17px] font-semibold">Three seats, all taken</h2>
            <p className="mt-2 text-[15px] text-muted">
              Two people are already waiting. Cancel a place and watch the first of them take the seat.
            </p>
            <Link
              href={`/events/${DEMO_EVENT_ID}`}
              className="press mt-5 inline-flex min-h-11 w-full items-center justify-center rounded-[var(--radius-field)] bg-fill px-5 text-[15px] font-medium text-accent"
            >
              Open the sample event
            </Link>
          </Card>

          <Card>
            <h2 className="text-[17px] font-semibold">Why a code</h2>
            <p className="mt-2 text-[15px] text-muted">
              A seat is only worth something if the address behind it is real. Codes also mean nobody can cancel a
              place they do not own.
            </p>
          </Card>
        </div>
      </div>
    </div>
  );
}
