"use client";

import { use, useCallback, useEffect, useState } from "react";

import { AdminMain, AdminNav, AdminShell, AdminTitle } from "@/app/admin/nav";
import { TokenGate, useAdminToken } from "@/app/admin/token";
import { GroupLabel, GroupNote, Notice, Row, Rows, SmallButton, Spinner } from "@/app/components/ui";
import { adminApi, ApiError, type AdminEventView, type Attendee } from "@/lib/api";
import { initials, longDate, stamp, time, timeZone } from "@/lib/format";

/** One event, as the organiser sees it: the link to share, the numbers, and
    the two lists of actual people. */
export default function AdminEventPage({ params }: { params: Promise<{ id: string }> }) {
  const { id } = use(params);
  const { token, problem, accept, reject } = useAdminToken();

  const [event, setEvent] = useState<AdminEventView | null>(null);
  const [failure, setFailure] = useState<string | null>(null);
  const [outcome, setOutcome] = useState<string | null>(null);
  const [removing, setRemoving] = useState<string | null>(null);

  const load = useCallback(
    async (withToken: string) => {
      setFailure(null);
      try {
        setEvent(await adminApi.getEvent(withToken, id));
      } catch (e) {
        if (e instanceof ApiError && e.status === 401) {
          reject();
          return;
        }
        if (e instanceof ApiError && e.status === 404) {
          setFailure("We couldn't find that event.");
          return;
        }
        setFailure("We couldn't load this event. Check your connection and try again.");
      }
    },
    [id, reject],
  );

  useEffect(() => {
    if (token) void load(token);
  }, [token, load]);

  if (token === undefined) return null;
  if (token === null) return <TokenGate onToken={accept} problem={problem} />;

  async function remove(person: Attendee) {
    if (!token) return;
    const confirmed = window.confirm(
      `Remove ${person.name} from this event?\n\nWe\u2019ll email them that their spot has been cancelled. If this frees a seat, the first person on the waitlist gets it.`,
    );
    if (!confirmed) return;

    setRemoving(person.signupId);
    setOutcome(null);
    try {
      const result = await adminApi.removeSignup(token, person.signupId);
      setOutcome(result.message);
      await load(token);
    } catch (e) {
      if (e instanceof ApiError && e.status === 401) {
        reject();
        return;
      }
      setOutcome(e instanceof ApiError ? e.message : "We couldn't remove them. Nothing has changed.");
    } finally {
      setRemoving(null);
    }
  }

  return (
    <AdminShell>
      <AdminNav back={{ href: "/admin", label: "Events" }} />
      <AdminMain>
        {failure ? (
          <>
            <AdminTitle>Event</AdminTitle>
            <Notice tone="error">{failure}</Notice>
          </>
        ) : !event ? (
          <div className="flex justify-center py-20 text-muted">
            <Spinner />
          </div>
        ) : (
          <>
            <AdminTitle
              sub={`${longDate(event.startsAt)} · ${time(event.startsAt)} (${timeZone()})${
                event.minAge ? ` · ages ${event.minAge} and over` : ""
              }`}
            >
              {event.title}
            </AdminTitle>

            <PublicLink eventId={event.id} />

            <div className="grid grid-cols-2 gap-2 sm:grid-cols-4 sm:gap-3">
              <Stat value={event.capacity} label="Capacity" />
              <Stat value={event.seatsTaken} label="Confirmed" />
              <Stat value={event.seatsOnHold} label="Held, awaiting code" />
              <Stat value={event.waitlist.length} label="On waitlist" />
            </div>

            {outcome ? <Notice>{outcome}</Notice> : null}

            <section>
              <GroupLabel>Attendees · {event.confirmed.length}</GroupLabel>
              <Rows>
                {event.confirmed.length === 0 ? (
                  <Row>
                    <span className="py-2 text-[15px] text-muted">Nobody has confirmed a seat yet.</span>
                  </Row>
                ) : (
                  event.confirmed.map((person) => (
                    <PersonRow
                      key={person.signupId}
                      person={person}
                      busy={removing === person.signupId}
                      onRemove={() => void remove(person)}
                    />
                  ))
                )}
              </Rows>
            </section>

            {event.held.length > 0 ? (
              <section>
                <GroupLabel>Holding a seat · {event.held.length}</GroupLabel>
                <Rows>
                  {event.held.map((person) => (
                    <PersonRow
                      key={person.signupId}
                      person={person}
                      busy={removing === person.signupId}
                      onRemove={() => void remove(person)}
                    />
                  ))}
                </Rows>
                <GroupNote>
                  These seats are held while someone confirms their email. An unused hold expires
                  after 10 minutes and the seat goes back.
                </GroupNote>
              </section>
            ) : null}

            <section>
              <GroupLabel>Waitlist · {event.waitlist.length}</GroupLabel>
              <Rows>
                {event.waitlist.length === 0 ? (
                  <Row>
                    <span className="py-2 text-[15px] text-muted">Nobody is on the waitlist yet.</span>
                  </Row>
                ) : (
                  event.waitlist.map((person) => (
                    <PersonRow
                      key={person.signupId}
                      person={person}
                      position={person.position}
                      busy={removing === person.signupId}
                      onRemove={() => void remove(person)}
                    />
                  ))
                )}
              </Rows>
              <GroupNote>
                When a seat frees up, number 1 is confirmed automatically and emailed. Removing
                someone does the same.
              </GroupNote>
            </section>
          </>
        )}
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

/** The link an organiser actually sends out, with one button to copy it. */
function PublicLink({ eventId }: { eventId: string }) {
  const [copied, setCopied] = useState(false);
  const [url, setUrl] = useState("");

  useEffect(() => {
    setUrl(`${window.location.origin}/events/${eventId}`);
  }, [eventId]);

  async function copy() {
    try {
      await navigator.clipboard.writeText(url);
      setCopied(true);
      setTimeout(() => setCopied(false), 2000);
    } catch {
      // Clipboard access can be refused; the link is on screen either way.
    }
  }

  return (
    <Rows>
      <Row>
        <span className="flex size-7 shrink-0 items-center justify-center rounded-[7px] bg-fill">
          <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round" className="text-muted" aria-hidden="true">
            <path d="M10 14a4.5 4.5 0 0 0 6.4 0l3-3a4.5 4.5 0 0 0-6.4-6.4l-1 1" />
            <path d="M14 10a4.5 4.5 0 0 0-6.4 0l-3 3a4.5 4.5 0 0 0 6.4 6.4l1-1" />
          </svg>
        </span>
        <span className="min-w-0 flex-1 truncate text-[17px] text-muted">{url || "…"}</span>
        <button
          type="button"
          onClick={() => void copy()}
          className="press min-h-11 shrink-0 pl-2 pr-1 text-[15px] font-semibold text-accent sm:px-4"
        >
          {copied ? "Copied" : "Copy"}
          <span className="hidden sm:inline"> Link</span>
        </button>
      </Row>
    </Rows>
  );
}

function PersonRow({
  person,
  position,
  busy,
  onRemove,
}: {
  person: Attendee;
  position?: number;
  busy: boolean;
  onRemove: () => void;
}) {
  return (
    <Row className="gap-2 sm:gap-3">
      {position ? (
        <span className="w-4 shrink-0 text-[15px] tabular-nums text-muted sm:w-5">{position}</span>
      ) : null}
      <span className="flex size-8 shrink-0 items-center justify-center rounded-full bg-fill text-[13px] font-semibold text-muted">
        {initials(person.name)}
      </span>
      <span className="min-w-0 flex-1 py-2">
        <span className="block truncate text-[17px]">
          {person.name}
          {person.age ? <span className="text-muted"> · {person.age}</span> : null}
        </span>
        <span className="block truncate text-[13px] text-muted">{person.email}</span>
        <span className="block text-[13px] text-muted sm:hidden">{stamp(person.submittedAt)}</span>
      </span>
      <span className="hidden shrink-0 text-[13px] text-muted sm:block">{stamp(person.submittedAt)}</span>
      <button
        type="button"
        onClick={onRemove}
        disabled={busy}
        className="press min-h-11 shrink-0 pl-1 pr-1 text-[15px] text-danger disabled:opacity-45 sm:pl-2 sm:pr-4"
      >
        {busy ? <Spinner /> : "Remove"}
      </button>
    </Row>
  );
}
