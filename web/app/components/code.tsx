"use client";

import { useEffect, useRef } from "react";

/* The six-digit code: six boxes, split three and three, with one real input
   behind them. Six separate inputs would fight the browser's autofill and the
   phone keyboard's "from Messages" suggestion; one input with the boxes drawn
   over it keeps both. */

export function CodeInput({
  value,
  onChange,
  onComplete,
  disabled,
  autoFocus = true,
  label = "6-digit code",
}: {
  value: string;
  onChange: (next: string) => void;
  onComplete?: (code: string) => void;
  disabled?: boolean;
  autoFocus?: boolean;
  label?: string;
}) {
  const input = useRef<HTMLInputElement>(null);
  const fired = useRef(false);

  useEffect(() => {
    if (autoFocus) input.current?.focus();
  }, [autoFocus]);

  // Submit as soon as the sixth digit lands, once per code.
  useEffect(() => {
    if (value.length === 6 && !fired.current) {
      fired.current = true;
      onComplete?.(value);
    }
    if (value.length < 6) fired.current = false;
  }, [value, onComplete]);

  const digits = value.padEnd(6, " ").slice(0, 6).split("");

  return (
    <div className="relative">
      <input
        ref={input}
        value={value}
        onChange={(e) => onChange(e.target.value.replace(/\D/g, "").slice(0, 6))}
        inputMode="numeric"
        autoComplete="one-time-code"
        maxLength={6}
        disabled={disabled}
        aria-label={label}
        className="absolute inset-0 h-full w-full cursor-pointer opacity-0"
      />
      <div className="pointer-events-none flex justify-center gap-2" aria-hidden="true">
        {digits.map((digit, i) => (
          <span
            key={i}
            className={`flex h-[54px] w-11 items-center justify-center rounded-[var(--radius-field)] bg-surface text-[26px] font-semibold tabular-nums ${
              i === 3 ? "ml-3" : ""
            } ${i === value.length && !disabled ? "ring-2 ring-accent" : ""}`}
          >
            {digit.trim()}
          </span>
        ))}
      </div>
    </div>
  );
}

/**
 * The demo pill under the boxes.
 *
 * It only ever appears when the API returned a code, which it does only when
 * DEMO_SHOW_CODES is on. In a real deployment there is no code to show and
 * this renders nothing at all.
 */
export function DemoCode({ code, onFill }: { code?: string; onFill: (code: string) => void }) {
  if (!code) return null;
  const pretty = `${code.slice(0, 3)} ${code.slice(3)}`;
  return (
    <div className="flex justify-center">
      <button
        type="button"
        onClick={() => onFill(code)}
        aria-label={`Fill demo code ${code}`}
        className="press inline-flex min-h-9 items-center gap-2 rounded-full bg-fill px-3.5 text-[15px]"
      >
        <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.9" strokeLinecap="round" strokeLinejoin="round" className="text-muted" aria-hidden="true">
          <circle cx="8" cy="15" r="4" />
          <path d="M11 12l9-9M17 6l3 3" />
        </svg>
        <span className="text-muted">Demo code</span>
        <span className="font-semibold tracking-[0.08em] tabular-nums">{pretty}</span>
        <span className="font-medium text-accent">Fill</span>
      </button>
    </div>
  );
}
