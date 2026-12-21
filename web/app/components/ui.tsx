"use client";

import type { ReactNode } from "react";

/** A grouped-inset block: the content sits on an elevated surface, no border. */
export function Card({ children, className = "" }: { children: ReactNode; className?: string }) {
  return (
    <section
      className={`rounded-[var(--radius-card)] bg-elevated p-6 shadow-[0_1px_2px_rgba(0,0,0,0.04)] ${className}`}
    >
      {children}
    </section>
  );
}

export function Field({
  label,
  hint,
  error,
  children,
}: {
  label: string;
  hint?: string;
  error?: string;
  children: ReactNode;
}) {
  return (
    <label className="block">
      <span className="mb-2 block text-[13px] font-medium text-muted">{label}</span>
      {children}
      {hint && !error && <span className="mt-2 block text-[13px] text-faint">{hint}</span>}
      {error && (
        <span className="mt-2 block text-[13px] text-danger" role="alert">
          {error}
        </span>
      )}
    </label>
  );
}

/* Filled rather than outlined, and tall enough to be an easy tap target. */
export const inputClass =
  "w-full min-h-11 rounded-[var(--radius-field)] border border-transparent bg-fill px-3.5 py-2.5 text-[17px] text-ink outline-none transition-colors duration-200 placeholder:text-faint focus:border-accent focus:bg-elevated disabled:opacity-50";

export function Button({
  children,
  pending,
  variant = "primary",
  ...props
}: React.ButtonHTMLAttributes<HTMLButtonElement> & { pending?: boolean; variant?: "primary" | "ghost" }) {
  const styles =
    variant === "primary"
      ? "bg-accent text-white hover:opacity-90"
      : "bg-fill text-accent hover:bg-fill-strong";
  return (
    <button
      {...props}
      disabled={props.disabled || pending}
      className={`press inline-flex min-h-11 items-center justify-center gap-2 rounded-[var(--radius-field)] px-5 text-[15px] font-medium disabled:cursor-not-allowed disabled:opacity-40 ${styles} ${props.className ?? ""}`}
    >
      {pending && (
        <span
          className="h-3.5 w-3.5 animate-spin rounded-full border-2 border-current border-t-transparent"
          aria-hidden
        />
      )}
      {children}
    </button>
  );
}

/** A problem document's message, shown as it came from the API. */
export function Notice({ kind, children }: { kind: "error" | "info" | "success"; children: ReactNode }) {
  const styles = {
    error: "bg-danger-soft text-danger",
    info: "bg-accent-soft text-accent",
    success: "bg-success-soft text-success",
  }[kind];
  return (
    <p
      role={kind === "error" ? "alert" : "status"}
      className={`rounded-[var(--radius-field)] px-3.5 py-3 text-[15px] ${styles}`}
    >
      {children}
    </p>
  );
}

/**
 * Shown when a request is taking a while, which on a first `docker compose up`
 * means the API is still waiting for PostgreSQL to accept connections. Better
 * than a button that looks broken.
 */
export function WakingNotice() {
  return <Notice kind="info">The server is still starting, this can take a moment.</Notice>;
}

export function StatusPill({ status }: { status: string }) {
  const label: Record<string, string> = {
    confirmed: "Confirmed",
    waitlisted: "On the waitlist",
    held: "Seat held",
    queued: "In the queue",
  };
  const tone: Record<string, string> = {
    confirmed: "bg-success-soft text-success",
    waitlisted: "bg-warning-soft text-warning",
    held: "bg-accent-soft text-accent",
    queued: "bg-fill text-muted",
  };
  return (
    <span className={`inline-flex rounded-full px-3 py-1 text-[13px] font-medium ${tone[status] ?? tone.queued}`}>
      {label[status] ?? status}
    </span>
  );
}

/** A horizontal progress bar for seats taken out of capacity. */
export function Meter({ value, max }: { value: number; max: number }) {
  const pct = max > 0 ? Math.min(100, Math.round((value / max) * 100)) : 0;
  return (
    <div
      className="h-1.5 w-full overflow-hidden rounded-full bg-fill"
      role="progressbar"
      aria-valuenow={value}
      aria-valuemin={0}
      aria-valuemax={max}
    >
      <div
        className="h-full rounded-full bg-accent transition-[width] duration-500 ease-[var(--ease-spring)]"
        style={{ width: `${pct}%` }}
      />
    </div>
  );
}

/** Where the person is in a flow: numbered, with the current step marked. */
export function Steps({ steps, current }: { steps: string[]; current: number }) {
  return (
    <ol className="flex items-center gap-2" aria-label="Progress">
      {steps.map((label, i) => {
        const done = i < current;
        const now = i === current;
        return (
          <li key={label} className="flex min-w-0 flex-1 items-center gap-2">
            <span
              aria-current={now ? "step" : undefined}
              className={`flex h-6 w-6 shrink-0 items-center justify-center rounded-full text-[12px] font-semibold ${
                done ? "bg-success text-white" : now ? "bg-accent text-white" : "bg-fill text-faint"
              }`}
            >
              {done ? "✓" : i + 1}
            </span>
            <span className={`truncate text-[13px] ${now ? "font-medium text-ink" : "text-faint"}`}>{label}</span>
          </li>
        );
      })}
    </ol>
  );
}

/** Initials on a neutral disc, so a list of names reads as people. */
export function Avatar({ name }: { name: string }) {
  const initials = name
    .trim()
    .split(/\s+/)
    .slice(0, 2)
    .map((w) => w[0]?.toUpperCase() ?? "")
    .join("");
  return (
    <span
      aria-hidden
      className="flex h-9 w-9 shrink-0 items-center justify-center rounded-full bg-fill text-[13px] font-medium text-muted"
    >
      {initials}
    </span>
  );
}

/**
 * A panel that slides up over the page for a secondary task, so it does not
 * compete with the main action for space on the page.
 */
export function Sheet({
  title,
  onClose,
  children,
}: {
  title: string;
  onClose: () => void;
  children: ReactNode;
}) {
  return (
    <div
      className="fixed inset-0 z-50 flex items-end justify-center bg-black/25 p-0 sm:items-center sm:p-6"
      onClick={onClose}
      onKeyDown={(e) => e.key === "Escape" && onClose()}
      role="presentation"
    >
      <div
        role="dialog"
        aria-modal="true"
        aria-label={title}
        onClick={(e) => e.stopPropagation()}
        className="sheet-enter w-full max-w-md rounded-t-[var(--radius-sheet)] bg-elevated p-6 shadow-[var(--shadow-float)] sm:rounded-[var(--radius-sheet)]"
      >
        <div className="mb-4 flex items-start justify-between gap-4">
          <h2 className="text-[20px] font-semibold tracking-[-0.01em]">{title}</h2>
          <button
            type="button"
            onClick={onClose}
            aria-label="Close"
            className="press flex h-8 w-8 items-center justify-center rounded-full bg-fill text-muted"
          >
            ✕
          </button>
        </div>
        {children}
      </div>
    </div>
  );
}
