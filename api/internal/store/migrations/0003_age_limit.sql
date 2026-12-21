-- An optional minimum age per event.
--
-- Nullable on purpose: most events have no age limit, and NULL says "no limit"
-- without a second boolean column that could disagree with the number.
ALTER TABLE events
    ADD COLUMN min_age integer
    CHECK (min_age IS NULL OR min_age BETWEEN 1 AND 120);

-- The age an attendee entered, kept so the organiser can see it. It is asked
-- for only when the event has a limit, so it stays NULL for everyone else.
ALTER TABLE signups
    ADD COLUMN age integer
    CHECK (age IS NULL OR age BETWEEN 1 AND 120);
