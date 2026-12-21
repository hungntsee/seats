-- Events, signups and the codes that verify them.

CREATE TABLE events (
    id         uuid        PRIMARY KEY,
    title      text        NOT NULL CHECK (length(btrim(title)) BETWEEN 1 AND 200),
    starts_at  timestamptz NOT NULL,
    capacity   integer     NOT NULL CHECK (capacity > 0),
    created_at timestamptz NOT NULL
);

-- A signup moves through: held or queued -> confirmed or waitlisted,
-- and ends as expired or cancelled.
--   held        a free seat is reserved for 10 minutes, code not entered yet
--   queued      the event was full when they submitted, code not entered yet
--   confirmed   has a seat
--   waitlisted  verified, waiting for a seat, ordered by submitted_at
--   expired     the 10 minutes ran out, or five wrong codes
--   cancelled   gave the seat back with a cancel code
CREATE TABLE signups (
    id           uuid        PRIMARY KEY,
    -- Breaks ties on submitted_at. Two people can submit inside the same clock
    -- tick; ordering on the uuid would then hand the seat to whoever drew the
    -- lower random number. seq is assigned when the row is inserted, so the
    -- waitlist is ordered by who actually got in first.
    seq          bigserial   NOT NULL,
    event_id     uuid        NOT NULL REFERENCES events (id) ON DELETE CASCADE,
    name         text        NOT NULL CHECK (length(btrim(name)) BETWEEN 1 AND 100),
    email        text        NOT NULL CHECK (position('@' IN email) > 1),
    status       text        NOT NULL CHECK (status IN ('held', 'queued', 'confirmed', 'waitlisted', 'expired', 'cancelled')),
    submitted_at timestamptz NOT NULL,
    expires_at   timestamptz,
    verified_at  timestamptz,
    updated_at   timestamptz NOT NULL,
    -- held and queued rows always carry the deadline that releases them
    CONSTRAINT signups_pending_has_expiry CHECK (
        (status IN ('held', 'queued')) = (expires_at IS NOT NULL)
    ),
    -- a row only reaches confirmed or waitlisted by entering the code
    CONSTRAINT signups_verified_when_active CHECK (
        (status NOT IN ('confirmed', 'waitlisted')) OR (verified_at IS NOT NULL)
    )
);

-- One live signup per email per event, case-insensitive. This is what stops a
-- double signup when two requests arrive at the same instant: the second one
-- fails on the index and the API answers 409.
CREATE UNIQUE INDEX ux_active_email
    ON signups (event_id, lower(email))
    WHERE status IN ('held', 'queued', 'confirmed', 'waitlisted');

-- Serves both hot reads: counting seats in use, and picking the next person to
-- promote (status = 'waitlisted' ordered by submitted_at, seq).
CREATE INDEX ix_signups_event_status_submitted
    ON signups (event_id, status, submitted_at, seq);

-- Codes are stored as HMAC-SHA256 under a server secret, never in the clear.
CREATE TABLE otp_codes (
    id          uuid        PRIMARY KEY,
    signup_id   uuid        NOT NULL REFERENCES signups (id) ON DELETE CASCADE,
    purpose     text        NOT NULL CHECK (purpose IN ('signup', 'cancel')),
    code_hash   bytea       NOT NULL,
    expires_at  timestamptz NOT NULL,
    attempts    integer     NOT NULL DEFAULT 0 CHECK (attempts >= 0),
    sent_at     timestamptz NOT NULL,
    consumed_at timestamptz
);

-- Reads always want the newest code for one signup and purpose.
CREATE INDEX ix_otp_latest
    ON otp_codes (signup_id, purpose, sent_at DESC);
