# Part 1

## 1. A time the requirements were unclear

At work I'm building the AI trading side of a US stock app, at the fintech
company I'm at now, and my boss asked for a screen where users can copy one of our AI trading
agents: users set the rules like a pro trader, the AI runs by itself, users see
every trade and why. That's a direction, not a specification. Instead of
coding, I used AI to research how the problem is already solved — standard
practice for copy trading, and which settings comparable products expose, hide
and explain. That turned open questions into concrete options, which I built
into mockups from our existing screens: five versions in one afternoon, each
simpler than the last, because traders give up at a wall of settings. Showing
my boss a screen asks "is this what you meant?" far more precisely than words
do, so we built only once the fifth version was approved. What we couldn't
cover yet I wrote down as a known gap.

## 2. AI-generated code that was wrong or risky

In our AI trading arena, the agent loop was written by an AI agent, and it sent
the whole conversation back to the model on every tool call. Everything worked
and the agents still traded, so the tests didn't catch it. I caught it because
I measure while I build: cost per night and the size of each call were part of
what I was testing, not something I looked at afterwards.

I put a hard cap on first, so a runaway night couldn't cost real money while I
worked. Then I fixed the cause — each call now gets a fresh, short state — and
the huge calls almost disappeared. The cap stayed as a backstop, not as the
fix: cutting an agent off mid-run hides the problem rather than solving it.

## 3. The fastest you shipped something real

A new set of trading rules for the AI arena, agreed one afternoon and needed
live before that night's US session. I changed only what the rules themselves
needed — the thresholds, the risk limits and one bug in the risk calculation —
and deferred everything that wanted new code: the screen that would have shown
the new signals, and a backtest over past sessions. It was on staging that
evening and traded the night live. The next morning we read that night's trades
and used them to decide what to build properly, which is also how we found that
two of the thresholds were too tight. The deferred screen shipped in the next
release, by then showing the signals the live night had proved were worth
watching.

## 4. Keeping quality high when AI writes a lot of code

Most of the control happens before any code: a development plan with the phases
and what counts as done for each, and the stack and architecture settled up
front — then I turn that architecture into the rules and skills the agents work
under, so a new session starts bound to it instead of inventing its own. I never
let one session both write and judge: one builds, another session or another
model reviews it against those criteria. UI gets a mockup I approve first, and
rules that must never break, like risk limits on a trading agent, live in code
rather than in a prompt. Then I collect fixes, test locally, deploy once and
compare against the previous version instead of shipping bug by bug — and when
it goes wrong anyway, as when agents left dozens of unmerged branches on a
personal project, I stop adding features and run a cleanup phase.

## Links

This submission: <https://github.com/hungntsee/seats>

Portfolio: <https://nguyentienhung.website>

Most of my recent work is private, so briefly: the AI trading arena and the
copy-agent screen at the fintech company I'm at now; AI Marketing, a multi-tenant platform that
pulls ad data from Meta and Google and ties ad spend to revenue; a 3D map of
Phu Quoc built with AI agents; and an offline Windows app that turns scanned
paper records into folders and an Excel index.
