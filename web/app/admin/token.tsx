"use client";

import { useEffect, useState } from "react";

import { Button, Field, inputClass, Notice } from "@/app/components/ui";

/* How the organiser's side holds its token.
 *
 * sessionStorage, not a cookie and not localStorage: it is sent as an
 * Authorization header, so no cookie is needed, and closing the tab should end
 * the session. There are no organiser accounts in this version; the README
 * says what a real one would look like instead.
 */

const KEY = "seats.adminToken";

export function readToken(): string | null {
  if (typeof window === "undefined") return null;
  try {
    return window.sessionStorage.getItem(KEY);
  } catch {
    return null;
  }
}

export function saveToken(token: string): void {
  try {
    window.sessionStorage.setItem(KEY, token);
  } catch {
    // ignore
  }
}

export function clearToken(): void {
  try {
    window.sessionStorage.removeItem(KEY);
  } catch {
    // ignore
  }
}

/** The sign-in screen, shown until a token is in hand. */
export function TokenGate({ onToken, problem }: { onToken: (token: string) => void; problem?: string | null }) {
  const [value, setValue] = useState("");

  return (
    <div className="mx-auto flex min-h-dvh w-full max-w-[420px] flex-col justify-center px-5">
      <h1 className="text-[34px] font-bold leading-[1.12] tracking-[-0.022em]">Organiser</h1>
      <p className="mt-2 text-[15px] leading-[1.45] text-muted">
        This side of Seats creates events and shows who is coming. It needs the organiser token.
      </p>

      {problem ? (
        <div className="mt-5">
          <Notice tone="error">{problem}</Notice>
        </div>
      ) : null}

      <form
        className="mt-6 flex flex-col gap-5"
        onSubmit={(e) => {
          e.preventDefault();
          if (value.trim()) onToken(value.trim());
        }}
      >
        <Field
          label="Organiser token"
          hint="The ADMIN_TOKEN this deployment was started with. The README says where to find it when you are running Seats yourself."
        >
          <input
            className={inputClass}
            value={value}
            onChange={(e) => setValue(e.target.value)}
            type="password"
            autoComplete="off"
            placeholder="Paste the token"
          />
        </Field>
        <Button type="submit" disabled={!value.trim()}>
          Continue
        </Button>
      </form>
    </div>
  );
}

/**
 * Holds the token for a screen and reports when the server rejects it.
 *
 * Every admin screen uses this, so a token that has gone stale sends the
 * organiser back to one sign-in screen rather than failing differently on
 * each page.
 */
export function useAdminToken() {
  const [token, setToken] = useState<string | null | undefined>(undefined);
  const [problem, setProblem] = useState<string | null>(null);

  useEffect(() => {
    setToken(readToken());
  }, []);

  return {
    token,
    problem,
    accept(next: string) {
      saveToken(next);
      setProblem(null);
      setToken(next);
    },
    reject(message = "That token was not accepted. Check it and try again.") {
      clearToken();
      setToken(null);
      setProblem(message);
    },
  };
}
