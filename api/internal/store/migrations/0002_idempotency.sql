-- Replay protection for POST requests that carry an Idempotency-Key.
--
-- A retried request (a double click, a mobile network retry) returns the first
-- response instead of taking a second seat.
CREATE TABLE idempotency_keys (
    key           text        NOT NULL,
    endpoint      text        NOT NULL,
    request_hash  bytea       NOT NULL,
    status_code   integer     NOT NULL DEFAULT 0,
    response_body bytea,
    created_at    timestamptz NOT NULL,
    completed_at  timestamptz,
    PRIMARY KEY (key, endpoint)
);

-- Lets an operator drop old keys without a table scan.
CREATE INDEX ix_idempotency_created ON idempotency_keys (created_at);
