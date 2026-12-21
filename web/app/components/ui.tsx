"use client";

import type { ReactNode } from "react";

export function Card({ children, className = "" }: { children: ReactNode; className?: string }) {
  return (
    <section className={`rounded-xl border border-line bg-white p-6 shadow-[0_1px_2px_rgba(16,24,40,0.04)] ${className}`}>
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
      <span className="mb-1.5 block text-sm font-medium">{label}</span>
      {children}
      {hint && !error && <span className="mt-1.5 block text-xs text-muted">{hint}</span>}
      {error && (
        <span className="mt-1.5 block text-xs text-red-600" role="alert">
          {error}
        </span>
      )}
    </label>
  );
}

export const inputClass =
  "w-full rounded-lg border border-line bg-white px-3 py-2 text-sm outline-none transition focus:border-accent focus:ring-2 focus:ring-accent/20 disabled:bg-gray-50 disabled:text-muted";

export function Button({
  children,
  pending,
  variant = "primary",
  ...props
}: React.ButtonHTMLAttributes<HTMLButtonElement> & { pending?: boolean; variant?: "primary" | "ghost" }) {
  const styles =
    variant === "primary"
      ? "bg-accent text-white hover:brightness-110"
      : "border border-line bg-white hover:bg-gray-50";
  return (
    <button
      {...props}
      disabled={props.disabled || pending}
      className={`inline-flex items-center justify-center gap-2 rounded-lg px-4 py-2 text-sm font-medium transition disabled:cursor-not-allowed disabled:opacity-60 ${styles} ${props.className ?? ""}`}
    >
      {pending && (
        <span className="h-3.5 w-3.5 animate-spin rounded-full border-2 border-current border-t-transparent" aria-hidden />
      )}
      {children}
    </button>
  );
}

/** A problem document's message, shown as it came from the API. */
export function Notice({ kind, children }: { kind: "error" | "info" | "success"; children: ReactNode }) {
  const styles = {
    error: "border-red-200 bg-red-50 text-red-800",
    info: "border-line bg-accent-soft text-ink",
    success: "border-emerald-200 bg-emerald-50 text-emerald-900",
  }[kind];
  return (
    <p role={kind === "error" ? "alert" : "status"} className={`rounded-lg border px-3 py-2 text-sm ${styles}`}>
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
    confirmed: "bg-emerald-50 text-emerald-700 ring-emerald-200",
    waitlisted: "bg-amber-50 text-amber-800 ring-amber-200",
    held: "bg-accent-soft text-accent ring-accent/20",
    queued: "bg-gray-50 text-muted ring-line",
  };
  return (
    <span className={`inline-flex rounded-full px-2.5 py-1 text-xs font-medium ring-1 ${tone[status] ?? tone.queued}`}>
      {label[status] ?? status}
    </span>
  );
}
