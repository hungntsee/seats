"use client";

import { useRouter } from "next/navigation";
import { use, useEffect, useState } from "react";

import { EventSummary } from "@/app/components/event-card";
import { Body, Footer, Loading, NavBar, Screen, Steps, Title } from "@/app/components/screen";
import { Button, Field, inputClass, Notice } from "@/app/components/ui";
import { api, ApiError, type EventView } from "@/lib/api";
import { useIdempotencyKey } from "@/lib/idempotency";
import { readSpot, saveDemoCode, saveSpot, stillHeld } from "@/lib/spot";

/** Step one: who you are. One screen, three fields at most, one button. */
export default function SignupPage({ params }: { params: Promise<{ id: string }> }) {
  const { id } = use(params);
  const router = useRouter();

  const [event, setEvent] = useState<EventView | null>(null);
  const [name, setName] = useState("");
  const [email, setEmail] = useState("");
  const [age, setAge] = useState("");
  const [fields, setFields] = useState<Record<string, string>>({});
  const [problem, setProblem] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);

  // A double tap or a retried request returns the first answer instead of
  // taking a second seat; correcting a rejected field starts a new attempt.
  const keyFor = useIdempotencyKey();

  useEffect(() => {
    api
      .getEvent(id)
      .then(setEvent)
      .catch(() => router.replace(`/events/${id}`));
  }, [id, router]);

  if (!event) return <Loading back={`/events/${id}`} />;

  const open = event.seatsLeft > 0;
  const queueLength = event.waitlist.length;

  async function submit() {
    if (!event) return;
    setBusy(true);
    setFields({});
    setProblem(null);
    try {
      const body = {
        name: name.trim(),
        email: email.trim(),
        ...(event.minAge ? { age: Number(age) } : {}),
      };
      const result = await api.signUp(id, body, keyFor(body));
      // Remember the place before leaving the screen: this is what lets a
      // reload during code entry come back to the right step.
      saveSpot(id, {
        signupId: result.signupId,
        kind: result.status,
        expiresAt: result.expiresAt,
        email: email.trim(),
        name: name.trim(),
      });
      saveDemoCode(id, result.demoCode);
      router.push(`/events/${id}/verify`);
    } catch (e) {
      setBusy(false);
      if (e instanceof ApiError) {
        if (e.fields) {
          setFields(e.fields);
          return;
        }
        if (e.code === "duplicate_signup") {
          // This browser may already be halfway through the flow, in which
          // case the honest answer is "you are already here", not an error.
          const spot = readSpot(id);
          if (spot && stillHeld(spot)) {
            router.push(`/events/${id}/verify`);
            return;
          }
          setProblem(
            "This email is already registered for this event. Check your inbox for the code, or cancel your spot from the link at the bottom of the event page.",
          );
          return;
        }
        setProblem(e.message);
        return;
      }
      setProblem("We couldn't reach the server. Nothing has changed \u2014 please try again.");
    }
  }

  const ready =
    name.trim().length > 0 && email.trim().length > 0 && (!event.minAge || age.trim().length > 0);

  return (
    <Screen>
      <NavBar back={`/events/${id}`} label="Event" />
      <Body>
        <div className="flex flex-col gap-3.5">
          <Steps done={1} />
          <Title
            sub={
              open ? (
                <>
                  <strong className="font-semibold text-ink">
                    {event.seatsLeft} {event.seatsLeft === 1 ? "seat" : "seats"} left.
                  </strong>{" "}
                  We&rsquo;ll hold one for you for 10 minutes while you confirm your email.
                </>
              ) : (
                <>
                  This event is full. Join now and you&rsquo;re{" "}
                  <strong className="font-semibold text-ink">{ordinal(queueLength + 1)} in line</strong>{" "}
                  &mdash; if a seat opens up, it&rsquo;s yours automatically.
                </>
              )
            }
          >
            {open ? "Reserve Your Seat" : "Join the Waitlist"}
          </Title>
        </div>

        <EventSummary event={event} />

        {problem ? <Notice tone="error">{problem}</Notice> : null}

        <form
          className="flex flex-col gap-[18px]"
          onSubmit={(e) => {
            e.preventDefault();
            if (ready && !busy) void submit();
          }}
        >
          <Field label="Full name" error={fields.name}>
            <input
              className={inputClass}
              value={name}
              onChange={(e) => setName(e.target.value)}
              placeholder="e.g. Linh Do"
              autoComplete="name"
              maxLength={100}
            />
          </Field>

          <Field
            label="Email"
            error={fields.email}
            hint="We'll send a 6-digit code to confirm it's you. Your email is never shown to other attendees."
          >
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

          {event.minAge ? (
            <Field
              label="Age"
              error={fields.age}
              hint={`This event is for ages ${event.minAge} and over. Only the organiser sees your age.`}
            >
              <input
                className={inputClass}
                value={age}
                onChange={(e) => setAge(e.target.value.replace(/\D/g, "").slice(0, 3))}
                placeholder="Your age"
                inputMode="numeric"
              />
            </Field>
          ) : null}

          {/* Lets the on-screen keyboard's Go key submit the form. */}
          <button type="submit" className="hidden" aria-hidden="true" tabIndex={-1} />
        </form>
      </Body>

      <Footer
        note={
          open
            ? "One seat per email. You can cancel at any time."
            : "One spot per email. You can leave the waitlist at any time."
        }
        primary={
          <Button onClick={() => void submit()} disabled={!ready} busy={busy}>
            {open ? "Hold My Seat" : "Join the Waitlist"}
          </Button>
        }
      />
    </Screen>
  );
}

function ordinal(n: number): string {
  const suffix = n % 100 >= 11 && n % 100 <= 13 ? "th" : ["th", "st", "nd", "rd"][n % 10] ?? "th";
  return `${n}${suffix}`;
}
