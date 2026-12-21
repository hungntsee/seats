# Security

Attendees have no login, so the code in the mailbox is the only proof of who
somebody is. The organiser side has one: a bearer token, compared by hashing
both sides and comparing the digests in constant time, so neither the token nor
its length leaks from the comparison. What follows from that:

- Codes are 6 digits from `crypto/rand`, stored as **HMAC-SHA256 under a server
  secret**, compared with `subtle.ConstantTimeCompare`. A leaked database alone
  does not let anybody verify or forge a code.
- **Five wrong tries release the place.** The count survives a resend, so asking
  for new codes is not a way around it.
- **A new code never extends the hold:** it expires with the hold, not ten
  minutes from when it was asked for.
- **Cancelling needs the code.** Knowing an address changes nothing, and the
  request endpoint answers identically for an address that signed up and one
  that did not.
- **Signing up is the one place an address can be probed.** It answers 409
  `duplicate_signup` for an address that already has a place, so somebody can
  ask whether a given address signed up for a given event — one address at a
  time, inside the signup rate limit. That is a deliberate trade: the
  alternative is to accept the duplicate silently and leave a real person
  unable to tell why no code arrived. It does not let anyone list attendees;
  it answers one guess at a time.
- **The API returns no name and no address with an event**, and none with a
  signup either, not even your own. The public view is counts; your own view is
  a status and a position. What is never sent cannot leak from the browser.
  `TestEventPageNeverShowsNamesOrEmails` checks the seeded names and addresses
  appear nowhere in the public response, and then that they *are* in the
  organiser's.
- **`DEMO_SHOW_CODES` is local only.** With it on, the API returns the code it
  just emailed, which also makes the cancel-request endpoint stop answering
  identically: it returns a code for an address that signed up and none for one
  that did not. It defaults to off, compose turns it on so the app can be tried
  without a mail server, and `TestDemoCodeOnlyAppearsWhenAskedFor` keeps it off
  by default.
- **The organiser token lives in `sessionStorage`**, so it goes when the tab
  closes and never lands in a URL or in browser history. It is still a token in
  a browser: cross-site scripting in the organiser area would get it, which is
  one more reason accounts with httpOnly session cookies are the next step.
- **Per-IP rate limits** on the endpoints that send mail (5 per 10 minutes) and
  the ones that check codes (20), both with `Retry-After`. Those are the
  defaults in the code; `docker-compose.yml` raises them to 50 and 100 so a
  reviewer going through every screen from one address does not rate-limit
  themselves. The client address is read from `X-Forwarded-For` only for as many
  proxy hops as the operator says are trustworthy (`TRUSTED_PROXY_HOPS`, 0 under
  compose), so nobody can fake their address with a header.
- **Secrets only ever come from the environment.** The repository holds
  `.env.example` and nothing else. The only credentials in the repo are the
  throwaway ones compose uses on your own machine.
- Bodies are capped at 16 KB, unknown JSON fields are rejected, mail headers are
  stripped of CR and LF so a crafted name cannot inject one, and the container
  runs as a non-root user.

- **Dependency advisories**: `npm audit` reports nothing in `web/` or `e2e/`.
  Next 15 pins `postcss` to a version with four advisories against it, so
  `web/package.json` carries an `overrides` entry that raises it to the patched
  8.5.x the project already uses at the top level. That keeps Next on its
  current major; the build and the e2e journey run on the overridden version.
