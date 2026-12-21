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

/** True while an unconfirmed place is still inside its ten minutes. */
export function stillHeld(spot: Spot | null): boolean {
  if (!spot?.expiresAt) return false;
  return new Date(spot.expiresAt).getTime() > Date.now();
}
