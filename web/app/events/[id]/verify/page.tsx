"use client";

import { useRouter } from "next/navigation";
import { use, useCallback, useEffect, useState } from "react";

import { Body, Footer, Loading, NavBar, Screen, Steps, Title } from "@/app/components/screen";
import { CodeInput, DemoCode } from "@/app/components/code";
import { Button, Notice } from "@/app/components/ui";
import { api, ApiError } from "@/lib/api";
import { countdown } from "@/lib/format";
import { clearSpot, readDemoCode, readSpot, saveDemoCode, saveSpot, type Spot } from "@/lib/spot";

/** Step two: the code from the email. */
export default function VerifyPage({ params }: { params: Promise<{ id: string }> }) {
  const { id } = use(params);
  return <Verify eventId={id} />;
}

function Verify({ eventId }: { eventId: string }) {
  const router = useRouter();

  const [spot, setSpot] = useState<Spot | null | undefined>(undefined);
  const [code, setCode] = useState("");
  const [demo, setDemo] = useState<string | undefined>(undefined);
  const [problem, setProblem] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);
  const [resent, setResent] = useState<string | null>(null);
  const [now, setNow] = useState(() => Date.now());

  // The place this browser is halfway through. Without it there is nothing to
  // verify, and the honest thing is to send them back to the start.
  useEffect(() => {
    const found = readSpot(eventId);
    setSpot(found);
    setDemo(readDemoCode(eventId));
    if (!found) router.replace(`/events/${eventId}/signup`);
  }, [eventId, router]);

  // Drives the countdown. One second is the resolution the number is shown at.
  useEffect(() => {
    const timer = setInterval(() => setNow(Date.now()), 1000);
    return () => clearInterval(timer);
  }, []);

  const submit = useCallback(
    async (entered: string) => {
      if (!spot) return;
      setBusy(true);
      setProblem(null);
      try {
        const result = await api.verify(spot.signupId, entered);
        saveSpot(eventId, { ...spot, expiresAt: undefined });
        saveDemoCode(eventId, undefined);
        router.push(`/events/${eventId}/ticket`);
        void result;
      } catch (e) {
        setBusy(false);
        setCode("");
        if (e instanceof ApiError) {
          if (e.code === "hold_expired" || e.code === "not_pending") {
            // The ten minutes ran out while they were reading the mail. The
            // place is gone, so clear it rather than leave a dead id behind.
            clearSpot(eventId);
            saveDemoCode(eventId, undefined);
            setProblem(`${e.message} Start again from the event page.`);
            return;
          }
          if (e.code === "already_verified") {
            router.push(`/events/${eventId}/ticket`);
            return;
          }
          setProblem(e.message);
          return;
        }
        setProblem("We couldn't reach the server. Your code hasn't been used \u2014 please try again.");
      }
    },
    [eventId, router, spot],
  );

  async function resend() {
    if (!spot) return;
    setProblem(null);
    setResent(null);
    try {
      const result = await api.resend(spot.signupId);
      setResent(result.message);
      setDemo(result.demoCode);
      saveDemoCode(eventId, result.demoCode);
      setCode("");
    } catch (e) {
      setProblem(e instanceof ApiError ? e.message : "We couldn't send a new code. Please try again.");
    }
  }

  if (spot === undefined || spot === null) return <Loading back={`/events/${eventId}/signup`} />;

  const left = countdown(spot.expiresAt, now);

  return (
    <Screen>
      <NavBar back={`/events/${eventId}/signup`} label="Back" />
      <Body>
        <div className="flex flex-col gap-3.5">
          <Steps done={2} />
          <Title
            sub={
              spot.email
                ? `We sent a 6-digit code to ${spot.email}`
                : "We sent a 6-digit code to your email"
            }
          >
            Enter Your Code
          </Title>
        </div>

        <div className="flex flex-col gap-4 pt-2">
          <CodeInput value={code} onChange={setCode} onComplete={(c) => void submit(c)} disabled={busy} />
          <DemoCode
            code={demo}
            onFill={(filled) => {
              setCode(filled);
            }}
          />
          <p className="text-center text-[13px] text-muted">
            {left ? (
              <>
                {spot.kind === "queued"
                  ? "We\u2019ll keep your place in line for"
                  : "We\u2019ll hold your seat for"}{" "}
                <span className="font-semibold tabular-nums text-ink">{left}</span>
              </>
            ) : (
              "Enter the code to confirm your spot."
            )}
          </p>
        </div>

        {problem ? <Notice tone="error">{problem}</Notice> : null}
        {resent ? <Notice>{resent}</Notice> : null}
      </Body>

      <Footer
        primary={
          <Button onClick={() => void submit(code)} disabled={code.length !== 6} busy={busy}>
            Confirm
          </Button>
        }
        secondary={
          <>
            <Button variant="plain" onClick={() => void resend()}>
              Resend Code
            </Button>
            <Button
              variant="plain"
              onClick={() => {
                // A different address means a different place: drop this one so
                // the next signup is not refused as a duplicate of it.
                clearSpot(eventId);
                saveDemoCode(eventId, undefined);
                router.push(`/events/${eventId}/signup`);
              }}
            >
              Use a Different Email
            </Button>
          </>
        }
      />
    </Screen>
  );
}
