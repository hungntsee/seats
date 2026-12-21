"use client";

import { useRef } from "react";

import { newIdempotencyKey } from "./api";

/**
 * One key per attempt, where an attempt is a particular request body.
 *
 * Press the button twice, or retry after a request that timed out, and the
 * key is the same, so the API replays its first answer instead of taking a
 * second seat. Correct a field the API rejected and the body is different, so
 * the key is new: a key is bound to the request it was first used with, and
 * reusing it with different content is refused on purpose.
 */
export function useIdempotencyKey() {
  const last = useRef<{ body: string; key: string } | null>(null);
  return (body: unknown): string => {
    const serialized = JSON.stringify(body);
    if (last.current?.body !== serialized) {
      last.current = { body: serialized, key: newIdempotencyKey() };
    }
    return last.current.key;
  };
}
