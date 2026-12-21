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
    // Free hosting sleeps after 15 idle minutes; after 3 seconds, say so.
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
    <div className="space-y-8">
      <div className="space-y-3">
        <h1 className="text-2xl font-semibold tracking-tight">Create an event</h1>
        <p className="text-muted">
          Set a title, a start time and how many seats there are. Attendees confirm with a code sent to their email,
          and when the event is full the next people join a waitlist that fills itself as seats free up.
        </p>
      </div>

      <Card>
        <form onSubmit={onSubmit} className="space-y-5">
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

          <div className="grid gap-5 sm:grid-cols-2">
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

          <div className="flex items-center gap-3">
            <Button type="submit" pending={pending}>
              Create event
            </Button>
            <span className="text-xs text-muted">Anyone with the link can view and sign up.</span>
          </div>
        </form>
      </Card>

      <Card className="bg-accent-soft">
        <h2 className="font-medium">Or try the sample event</h2>
        <p className="mt-1.5 text-sm text-muted">
          Three seats, all taken, two people waiting. Cancel one and watch the first person on the waitlist take the
          seat.
        </p>
        <Link
          href={`/events/${DEMO_EVENT_ID}`}
          className="mt-4 inline-flex text-sm font-medium text-accent underline underline-offset-4"
        >
          Open the sample event
        </Link>
      </Card>
    </div>
  );
}
