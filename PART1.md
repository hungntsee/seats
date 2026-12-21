# Part 1

<!--
One thing left to check before submitting: whether "real" fits something that
went to staging on the 16th and to main on the 18th.
-->

## 1. A time the requirements were unclear

At work I'm building the AI Trading feature for TopOneLogic, a US stock app. My
boss asked for a screen where users can copy one of our AI trading agents, and
the whole request was three points: users set the rules like a pro trader, the
AI runs by itself, and users see every trade and why it was made. Three points
is a direction, not a specification. The decisions were all in the gaps: what
"like a pro trader" becomes as controls on a screen, how much a user may
change, what has to be shown for every trade.

I didn't start coding. I used AI to research how the problem is already solved
— what counts as standard practice for copy trading and automated strategies,
and how comparable products handle the same screen: which settings they expose,
which they keep out of the way, how they explain why a trade was made, what
they have to disclose. That gave me defaults and vocabulary to argue from
instead of inventing my own, and turned open questions into concrete options.

Then I built those options into mockups from our existing screens and went
through five versions the same afternoon, each simpler than the last, because
traders give up at a wall of settings. The mockups were the question itself:
showing my boss a screen is a far more precise way to ask "is this what you
meant?" than asking in words. We built only once the fifth version was
approved, and what we couldn't cover yet I wrote down as a known gap instead of
half-building it.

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

A new set of trading rules for the AI arena. We agreed on them in the afternoon
and they had to be live before that night's US session, so I had a few hours. I
changed only the rules, the risk limits and one bug in the risk calculation;
anything needing new code — a partial sell at the first target, agents learning
from past trades — I pushed to later. It went to staging that evening, and the
next morning we checked the first night's trades before deciding what to build
properly.

The arena itself was the same instinct at a larger size. My boss gave me a week
for it, so I split the release rather than the week: version one with the
basics, live and watched for a week, then an upgrade that raised the quality of
the analysis and of the trades, finished the flow, and added copy-agent. The
smaller first version is what made the deadline real, and a week of watching
live trades is what told us what the upgrade should contain.

## 4. Keeping quality high when AI writes a lot of code

Most of it happens before any code. I write a development plan: the phases, the
process, and what counts as done for each phase as acceptance criteria. The
tech stack and the architecture are settled there too, and from the agreed
architecture I write the rules and skills the agents work under — so a new
session starts bound to that architecture and design system instead of
inventing its own.

While the code is being written, I don't let one session both write and judge.
One builds, another session or another model reviews against those criteria.
For UI, I approve a mockup before any code, and rules that must never break,
like risk limits on a trading agent, live in code rather than in a prompt. I
collect fixes, test locally, deploy once and compare against the previous
version instead of shipping bug by bug. On my personal Phu Quoc 3D map project,
agents had left dozens of unmerged branches, so I stopped adding features and
did a cleanup phase first.

## Links

Portfolio: <https://nguyentienhung.website>

Most of my recent work is private, so briefly: the AI Trading arena and the
copy-agent screen at TopOneLogic; AI Marketing, a multi-tenant platform that
pulls ad data from Meta and Google and ties ad spend to revenue; a 3D map of
Phu Quoc built with AI agents; and an offline Windows app that turns scanned
paper records into folders and an Excel index.
