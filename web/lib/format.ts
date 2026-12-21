/* Dates, in the reader's own time zone.
 *
 * Every one of these runs in the browser, after the data arrives, so the
 * server never renders a time in its own zone and then disagrees with the
 * client about it.
 */

export const timeZone = () => {
  try {
    return Intl.DateTimeFormat().resolvedOptions().timeZone;
  } catch {
    return "your time zone";
  }
};

// en-GB, not the browser's locale: it puts the day before the month, which
// is what the design asks for and what reads the same way everywhere. The
// zone is still the reader's own, which is the part that actually matters.
const fmt = (iso: string, options: Intl.DateTimeFormatOptions) =>
  new Intl.DateTimeFormat("en-GB", options).format(new Date(iso));

/** "Monday, 4 January 2027" */
export const longDate = (iso: string) =>
  fmt(iso, { weekday: "long", day: "numeric", month: "long", year: "numeric" });

/** "Mon, 4 Jan 2027" */
export const shortDate = (iso: string) =>
  fmt(iso, { weekday: "short", day: "numeric", month: "short", year: "numeric" });

/** "Mon, 4 Jan" */
export const dayAndMonth = (iso: string) => fmt(iso, { weekday: "short", day: "numeric", month: "short" });

/** "14:00" */
export const time = (iso: string) => fmt(iso, { hour: "2-digit", minute: "2-digit", hour12: false });

/** "Monday" */
export const weekday = (iso: string) => fmt(iso, { weekday: "long" });

/** "4" */
export const dayNumber = (iso: string) => fmt(iso, { day: "numeric" });

/** "JAN 2027" */
export const monthAndYear = (iso: string) =>
  fmt(iso, { month: "short", year: "numeric" }).toUpperCase();

/** "JAN" */
export const month = (iso: string) => fmt(iso, { month: "short" }).toUpperCase();

/** "21 Dec, 14:07", for the organiser's list of who signed up when. */
export const stamp = (iso: string) =>
  fmt(iso, { day: "numeric", month: "short", hour: "2-digit", minute: "2-digit", hour12: false });

/** "9:41" counting down to a deadline, or null once it has passed. */
export function countdown(iso: string | undefined, now: number): string | null {
  if (!iso) return null;
  const left = new Date(iso).getTime() - now;
  if (left <= 0) return null;
  const total = Math.floor(left / 1000);
  return `${Math.floor(total / 60)}:${String(total % 60).padStart(2, "0")}`;
}

/** The initials on an organiser's attendee row. */
export function initials(name: string): string {
  const parts = name.trim().split(/\s+/).filter(Boolean);
  if (parts.length === 0) return "?";
  if (parts.length === 1) return parts[0].slice(0, 2).toUpperCase();
  return (parts[0][0] + parts[parts.length - 1][0]).toUpperCase();
}
