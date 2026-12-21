# Deploying the demo on free plans

The app runs locally with `docker compose up` and needs none of this. These are
the steps for the public demo at <https://seats.nguyentienhung.website>.

Everything here is free: Vercel Hobby for the web app, Render Free for the API,
Neon Free for PostgreSQL, Resend Free for the mail. Expect 30 to 40 minutes,
most of it waiting for DNS.

Nothing secret belongs in this repository. Keys are typed into each platform's
own settings; `.env.example` lists which ones exist.

## 1. Database: Neon

1. Create a project and a database called `seats`.
2. Copy the pooled connection string. It must end in `?sslmode=require`.
3. The API applies its migrations at startup, so there is nothing to run by
   hand.

Neon's free tier suspends the database after about five idle minutes, so the
first query after a quiet spell takes a few seconds. The API retries the
connection for up to 60 seconds at startup rather than crash-looping.

## 2. Mail: Resend

1. Add a sending domain. Use a subdomain, for example
   `mail.nguyentienhung.website`, so the main domain's mail is untouched.
2. Copy the SPF, DKIM and bounce records Resend shows into Cloudflare DNS, each
   one set to **DNS only** (grey cloud), and wait for Resend to verify them.
3. Create an API key. It is used as the SMTP password, with `resend` as the
   username.

Free plan: 100 mails a day, 3,000 a month. The per-IP rate limit keeps one
visitor from spending the day's quota.

## 3. API: Render

1. New → Blueprint, point it at this repository. Render reads `render.yaml`.
2. Fill in the three secrets it asks for:
   - `DATABASE_URL`: the Neon string
   - `OTP_SECRET`: `openssl rand -base64 32`
   - `SMTP_PASSWORD`: the Resend API key
3. Add the custom domain `api-seats.nguyentienhung.website` and copy the CNAME
   Render gives you into Cloudflare, set to **DNS only** so Render can issue
   its own certificate.
4. Check `https://api-seats.nguyentienhung.website/api/v1/health`.

The free plan sleeps the service after 15 idle minutes and takes about a minute
to wake. That is why the web app says "Starting the server, this can take up to
a minute" after three seconds, and why the README says so next to the demo link.

Render's free PostgreSQL is deliberately **not** used: it expires 30 days after
creation, which could fall in the middle of someone reviewing this.

## 4. Web: Vercel

1. Import the repository and set the root directory to `web`.
2. Environment variable: `NEXT_PUBLIC_API_BASE_URL=https://api-seats.nguyentienhung.website`.
   This is read at build time, so changing it needs a redeploy.
3. Add the domain `seats.nguyentienhung.website` and copy the record Vercel
   gives you into Cloudflare, **DNS only**.

With `NEXT_PUBLIC_API_BASE_URL` set, the browser calls the API directly and the
rewrite in `next.config.ts` switches itself off. The API only accepts that one
origin, from `CORS_ALLOWED_ORIGINS` in `render.yaml`.

## 5. Check it end to end

1. Open <https://seats.nguyentienhung.website> and wait out the first load.
2. Open the sample event, sign up with an inbox you can actually read, and
   confirm the code arrives.
3. Enter the code, then cancel with a second code and watch the first person on
   the waitlist get promoted.
4. Make sure the mail did not land in spam. If it did, the DKIM or SPF record is
   wrong or not yet live.

## Things to keep in mind

- **Never expose Mailpit.** It is for `docker compose` only and has no
  authentication.
- `TRUSTED_PROXY_HOPS=1` on Render is deliberate: the rate limiter reads the
  address the Render proxy added to `X-Forwarded-For` and ignores whatever the
  client wrote there. Getting this wrong either rate-limits everyone as one
  person or lets anyone bypass the limit with a header.
- A promotion caused by an expired hold is emailed when the next request
  reaches that event, not by a timer. The seat count is always right; the mail
  can be late on an idle demo.
- Rotating `OTP_SECRET` invalidates every code that has not been used yet.
