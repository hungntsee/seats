"use client";

/* What this browser knows about its own places.
 *
 * The id of a signup is the only thing that lets someone come back to their
 * ticket, and asking them to keep it is not a product. It is kept per event in
 * localStorage, with the hold's deadline beside it, so reloading in the middle
 * of entering a code lands back on the code screen instead of starting again
 * and running into "that email already has a place".
 *
 * It is a convenience, not a credential: the API checks the code, not this.
 */

export type Spot = {
  signupId: string;
  /** held: a seat is reserved. queued: the event was full, this is a place in
      the line. It decides what the code screen calls the thing being kept. */
  kind?: "held" | "queued";
  /** When an unconfirmed hold or queue entry lapses. Absent once confirmed. */
  expiresAt?: string;
  /** Kept so the cancel screen can prefill the address and the ticket can
      say where the mail went. */
  email?: string;
  name?: string;
};

const key = (eventId: string) => `seats.spot.${eventId}`;

export function readSpot(eventId: string): Spot | null {
  if (typeof window === "undefined") return null;
  try {
    const raw = window.localStorage.getItem(key(eventId));
    if (!raw) return null;
    const spot = JSON.parse(raw) as Spot;
    if (!spot?.signupId) return null;
    return spot;
  } catch {
    return null;
  }
}

export function saveSpot(eventId: string, spot: Spot): void {
  if (typeof window === "undefined") return;
  try {
    window.localStorage.setItem(key(eventId), JSON.stringify(spot));
  } catch {
    // A browser with storage blocked still works; it just cannot resume.
  }
}

export function clearSpot(eventId: string): void {
  if (typeof window === "undefined") return;
  try {
    window.localStorage.removeItem(key(eventId));
  } catch {
    // ignore
  }
}

/* The demo code, when the API is running with DEMO_SHOW_CODES on.
 *
 * sessionStorage, not the URL: a code in the address bar ends up in history
 * and in anything the address is pasted into. This way it also survives the
 * reload that the code screen is meant to survive.
 */

const demoKey = (eventId: string) => `seats.demo.${eventId}`;

export function readDemoCode(eventId: string): string | undefined {
  if (typeof window === "undefined") return undefined;
  try {
    return window.sessionStorage.getItem(demoKey(eventId)) ?? undefined;
  } catch {
    return undefined;
  }
}

export function saveDemoCode(eventId: string, code: string | undefined): void {
  if (typeof window === "undefined") return;
  try {
    if (code) window.sessionStorage.setItem(demoKey(eventId), code);
    else window.sessionStorage.removeItem(demoKey(eventId));
  } catch {
    // ignore
  }
}

/** True while an unconfirmed place is still inside its ten minutes. */
export function stillHeld(spot: Spot | null): boolean {
  if (!spot?.expiresAt) return false;
  return new Date(spot.expiresAt).getTime() > Date.now();
}
