"use client";

import { useRouter } from "next/navigation";
import { useMemo, useState } from "react";

import { AdminMain, AdminNav, AdminShell, AdminTitle } from "@/app/admin/nav";
import { TokenGate, useAdminToken } from "@/app/admin/token";
import { GroupNote, Notice, Row, Rows, SmallButton } from "@/app/components/ui";
import { adminApi, ApiError } from "@/lib/api";
import { useIdempotencyKey } from "@/lib/idempotency";
import { timeZone } from "@/lib/format";

/** Creating an event: title, when, how many seats, and whether there is an
    age limit. Capacity cannot be changed afterwards, so the form says so. */
export default function NewEventPage() {
  const { token, problem, accept, reject } = useAdminToken();
  const router = useRouter();

  const [title, setTitle] = useState("");
  const [date, setDate] = useState("");
  const [startTime, setStartTime] = useState("19:00");
  const [capacity, setCapacity] = useState(20);
  const [minAge, setMinAge] = useState<number | null>(null);
  const [fields, setFields] = useState<Record<string, string>>({});
  const [failure, setFailure] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);

  const keyFor = useIdempotencyKey();
  const zone = useMemo(timeZone, []);

  if (token === undefined) return null;
  if (token === null) return <TokenGate onToken={accept} problem={problem} />;

  async function create() {
    if (!token) return;
    setBusy(true);
    setFields({});
    setFailure(null);
    try {
      // The two fields are local date and local time, so the browser's own
      // zone decides the instant: typing 19:00 in Ho Chi Minh City means 19:00
      // there, not 19:00 UTC.
      const startsAt = new Date(`${date}T${startTime}`);
      if (Number.isNaN(startsAt.getTime())) {
        setFields({ startsAt: "Choose a date and a time." });
        setBusy(false);
        return;
      }
      const body = { title: title.trim(), startsAt: startsAt.toISOString(), capacity, minAge };
      const created = await adminApi.createEvent(token, body, keyFor(body));
      router.push(`/admin/events/${created.id}`);
    } catch (e) {
      setBusy(false);
      if (e instanceof ApiError) {
        if (e.status === 401) {
          reject();
          return;
        }
        if (e.fields) {
          setFields(e.fields);
          return;
        }
        setFailure(e.message);
        return;
      }
      setFailure("We couldn't reach the server. Nothing has been created.");
    }
  }

  const ready = title.trim().length > 0 && date.length > 0 && startTime.length > 0;

  return (
    <AdminShell>
      <AdminNav back={{ href: "/admin", label: "Events" }} />
      <AdminMain>
        <AdminTitle sub="You&rsquo;ll get a public link to share as soon as it&rsquo;s created.">New Event</AdminTitle>

        {failure ? <Notice tone="error">{failure}</Notice> : null}

        <section>
          <Rows>
            <Row as="label">
              <span className="w-16 text-[17px]">Title</span>
              <input
                value={title}
                onChange={(e) => setTitle(e.target.value)}
                placeholder="Go meetup: concurrency in practice"
                maxLength={200}
                className="flex-1 border-0 bg-transparent py-3 pr-4 text-[17px] text-ink outline-none placeholder:text-faint"
              />
            </Row>
          </Rows>
          {fields.title ? <GroupNote>{fields.title}</GroupNote> : null}
        </section>

        <section>
          <Rows>
            <Row as="label">
              <RowIcon>
                <rect x="3" y="5" width="18" height="16" rx="3" />
                <path d="M8 3v4M16 3v4M3 10h18" />
              </RowIcon>
              <span className="flex-1 text-[17px]">Date</span>
              <input
                type="date"
                value={date}
                onChange={(e) => setDate(e.target.value)}
                className="w-[150px] border-0 bg-transparent py-3 pr-4 text-right text-[17px] text-accent outline-none sm:w-[220px]"
              />
            </Row>

            <Row as="label">
              <RowIcon>
                <circle cx="12" cy="12" r="9" />
                <path d="M12 7v5l3 2" />
              </RowIcon>
              <span className="flex-1 text-[17px]">Time</span>
              <input
                type="time"
                value={startTime}
                onChange={(e) => setStartTime(e.target.value)}
                className="w-[150px] border-0 bg-transparent py-3 pr-4 text-right text-[17px] text-accent outline-none sm:w-[220px]"
              />
            </Row>

            <Row>
              <RowIcon>
                <path d="M6 10V6a3 3 0 0 1 3-3h6a3 3 0 0 1 3 3v4" />
                <path d="M4 10h16v5H4z" />
                <path d="M6 15v5M18 15v5" />
              </RowIcon>
              <span className="flex-1 text-[17px]">Capacity</span>
              <span className="pr-4 text-[17px] tabular-nums">{capacity}</span>
              <span className="mr-4 inline-flex items-center rounded-lg bg-fill">
                <button
                  type="button"
                  aria-label="Fewer seats"
                  onClick={() => setCapacity((n) => Math.max(1, n - 1))}
                  className="press h-8 w-9 text-[20px]"
                >
                  −
                </button>
                <span className="h-[18px] w-px bg-line" />
                <button
                  type="button"
                  aria-label="More seats"
                  onClick={() => setCapacity((n) => Math.min(100000, n + 1))}
                  className="press h-8 w-9 text-[20px]"
                >
                  +
                </button>
              </span>
            </Row>

            <Row>
              <RowIcon>
                <circle cx="9" cy="8" r="3.5" />
                <path d="M2.5 20a6.5 6.5 0 0 1 13 0" />
                <path d="M16 4.5a3.5 3.5 0 0 1 0 7M18 14a6 6 0 0 1 3.5 6" />
              </RowIcon>
              <span className="flex-1 text-[17px]">Age limit</span>
              <span
                role="radiogroup"
                aria-label="Age limit"
                className="mr-4 inline-flex shrink-0 gap-0.5 rounded-[9px] bg-fill p-0.5"
              >
                {([null, 16, 18, 21] as const).map((option) => {
                  const selected = minAge === option;
                  return (
                    <button
                      key={option ?? "none"}
                      type="button"
                      role="radio"
                      aria-checked={selected}
                      onClick={() => setMinAge(option)}
                      className={`press h-7 min-w-[44px] rounded-[7px] text-[13px] sm:min-w-[52px] ${
                        selected ? "bg-surface font-semibold shadow-sm" : ""
                      }`}
                    >
                      {option === null ? "None" : `${option}+`}
                    </button>
                  );
                })}
              </span>
            </Row>
          </Rows>
          <GroupNote>
            {fields.startsAt ? (
              <span className="text-danger">{fields.startsAt} </span>
            ) : null}
            {fields.capacity ? <span className="text-danger">{fields.capacity} </span> : null}
            Times are in your time zone, {zone}. Capacity is fixed once the event is created. With an
            age limit set, attendees enter their age when they sign up.
          </GroupNote>
        </section>

        <div className="flex justify-end gap-3">
          <SmallButton variant="secondary" href="/admin">
            Cancel
          </SmallButton>
          <SmallButton onClick={() => void create()} disabled={!ready} busy={busy}>
            Create Event
          </SmallButton>
        </div>
      </AdminMain>
    </AdminShell>
  );
}

function RowIcon({ children }: { children: React.ReactNode }) {
  return (
    <span className="flex size-7 shrink-0 items-center justify-center rounded-[7px] bg-fill">
      <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round" className="text-muted" aria-hidden="true">
        {children}
      </svg>
    </span>
  );
}
