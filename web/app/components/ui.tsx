"use client";

import Link from "next/link";
import type { ReactNode } from "react";

/* The shared pieces. Both sides of the app are built out of these, so a row
   on the organiser's event list and a row on the attendee's "how it works"
   list are the same height, the same radius and the same hairline. */

/** A grouped list: a white block with hairlines between its rows. */
export function Rows({ children, className = "" }: { children: ReactNode; className?: string }) {
  return (
    <div className={`rows overflow-hidden rounded-[var(--radius-field)] bg-surface ${className}`}>
      {children}
    </div>
  );
}

/** The caption above a grouped list. */
export function GroupLabel({ children }: { children: ReactNode }) {
  return <div className="px-4 pb-1.5 text-[13px] text-muted">{children}</div>;
}

/** The note under a grouped list, for the sentence that explains it. */
export function GroupNote({ children }: { children: ReactNode }) {
  return <div className="px-4 pt-1.5 text-[13px] leading-[1.4] text-muted">{children}</div>;
}

/** One row of a grouped list. 44px is the floor, whatever is inside it. */
export function Row({
  children,
  className = "",
  as = "div",
}: {
  children: ReactNode;
  className?: string;
  as?: "div" | "label";
}) {
  const Tag = as;
  return (
    <Tag className={`flex min-h-11 items-center gap-3 px-4 ${className}`}>{children}</Tag>
  );
}

/** A row that goes somewhere: the chevron says so. */
export function LinkRow({ href, children, dimmed = false }: { href: string; children: ReactNode; dimmed?: boolean }) {
  return (
    <Link
      href={href}
      className={`press flex min-h-[60px] items-center gap-4 px-4 ${dimmed ? "opacity-55" : ""}`}
    >
      {children}
      <Chevron />
    </Link>
  );
}

export function Chevron() {
  return (
    <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" className="shrink-0 text-faint" aria-hidden="true">
      <path d="M9 18l6-6-6-6" />
    </svg>
  );
}

/** One of the numbers along the top of an organiser screen. */
export function StatBox({ value, label }: { value: ReactNode; label: string }) {
  return (
    <div className="flex-1 rounded-[var(--radius-field)] bg-surface px-[18px] py-4">
      <div className="text-[28px] font-bold tracking-[-0.02em] tabular-nums">{value}</div>
      <div className="text-[13px] text-muted">{label}</div>
    </div>
  );
}

type ButtonProps = {
  children: ReactNode;
  onClick?: () => void;
  type?: "button" | "submit";
  variant?: "primary" | "secondary" | "danger" | "plain" | "destructive-text";
  disabled?: boolean;
  busy?: boolean;
  className?: string;
};

/** The one button. 50px tall and full width where it is the main action,
    because that is the size the mockup pins to the bottom of every screen. */
export function Button({
  children,
  onClick,
  type = "button",
  variant = "primary",
  disabled,
  busy,
  className = "",
}: ButtonProps) {
  const base =
    "press inline-flex items-center justify-center gap-2 rounded-[var(--radius-button)] text-[17px] disabled:opacity-45";
  const look = {
    primary: "min-h-[50px] w-full bg-accent font-semibold text-on-accent",
    secondary: "min-h-[50px] w-full bg-fill text-accent",
    danger: "min-h-[50px] w-full bg-danger font-semibold text-white",
    plain: "min-h-11 text-accent",
    "destructive-text": "min-h-11 text-danger",
  }[variant];
  return (
    <button type={type} onClick={onClick} disabled={disabled || busy} className={`${base} ${look} ${className}`}>
      {busy ? <Spinner /> : null}
      {children}
    </button>
  );
}

/** A smaller button, for the organiser's desktop screens. */
export function SmallButton({
  children,
  onClick,
  href,
  variant = "primary",
  disabled,
  busy,
  type = "button",
}: ButtonProps & { href?: string }) {
  const base =
    "press inline-flex min-h-10 items-center justify-center gap-1.5 rounded-[10px] px-4 text-[15px] disabled:opacity-45";
  const look =
    variant === "primary" ? "bg-accent font-semibold text-on-accent" : "bg-fill text-accent";
  if (href) {
    return (
      <Link href={href} className={`${base} ${look}`}>
        {children}
      </Link>
    );
  }
  return (
    <button type={type} onClick={onClick} disabled={disabled || busy} className={`${base} ${look}`}>
      {busy ? <Spinner /> : null}
      {children}
    </button>
  );
}

export function Spinner() {
  return (
    <span
      className="inline-block size-4 animate-spin rounded-full border-2 border-current border-t-transparent"
      aria-hidden="true"
    />
  );
}

/** A pill: the status on an event banner, the age limit beside it. */
export function Badge({
  children,
  tone = "neutral",
}: {
  children: ReactNode;
  tone?: "neutral" | "accent" | "dark" | "surface";
}) {
  const look = {
    neutral: "bg-fill text-muted",
    accent: "bg-accent text-on-accent",
    dark: "bg-ink text-bg",
    surface: "bg-surface text-ink",
  }[tone];
  return (
    <span className={`rounded-full px-[11px] py-[5px] text-[13px] font-semibold ${look}`}>{children}</span>
  );
}

/** A labelled field, stacked: label, control, then the sentence that explains
    what happens to what you type. */
export function Field({
  label,
  hint,
  error,
  children,
}: {
  label: string;
  hint?: ReactNode;
  error?: string;
  children: ReactNode;
}) {
  return (
    <label className="flex flex-col gap-1.5">
      <span className="text-[15px] font-semibold">{label}</span>
      {children}
      {error ? (
        <span className="text-[13px] leading-[1.4] text-danger">{error}</span>
      ) : hint ? (
        <span className="text-[13px] leading-[1.4] text-muted">{hint}</span>
      ) : null}
    </label>
  );
}

export const inputClass =
  "min-h-12 rounded-[var(--radius-field)] border-0 bg-surface px-4 text-[17px] text-ink outline-none placeholder:text-faint";

/** A sentence the user needs to read, in the accent or the danger colour. */
export function Notice({ children, tone = "info" }: { children: ReactNode; tone?: "info" | "error" }) {
  const look = tone === "error" ? "bg-danger-soft text-danger" : "bg-accent-soft text-accent";
  return (
    <p className={`rounded-[var(--radius-field)] px-4 py-3 text-[15px] leading-[1.45] ${look}`} role={tone === "error" ? "alert" : undefined}>
      {children}
    </p>
  );
}
