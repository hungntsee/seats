# Part 1

<!--
These are your answers from the plan, as written there. Before submitting,
check the two things you flagged: whether the agent loop was really
AI-written and whose idea the cost cap was; and whether "real" fits something
that went to staging on the 16th and to main on the 18th.
-->

## 1. A time the requirements were unclear

At work I'm building the AI Trading feature for TopOneLogic, a US stock app. My
boss asked for a screen where users can copy one of our AI trading agents, and
the whole request was three points: users set the rules like a pro trader, the
AI runs by itself, and users see every trade and why it was made. Three points
is a direction, not a specification. The decisions were all in the gaps: what
"like a pro trader" becomes as controls on a screen, how much a user is allowed
to change, what has to be shown for every trade.

I didn't start coding. I started by using AI to research how the problem is
already solved — what counts as standard practice for copy trading and
automated strategies, and how comparable products handle the same screen: which
settings they expose, which they keep out of the way, how they explain why a
trade was made, and what they are obliged to disclose. That gave me defaults
and vocabulary to argue from instead of inventing my own, and it turned several
of my open questions into concrete options worth putting in front of my boss.

Then I built those options into mockups from our existing screens and went
through five versions the same afternoon. Each one got simpler, because traders
give up when they see a wall of settings. The mockups were the question itself:
showing my boss a screen is a much more precise way to ask "is this what you
meant?" than asking in words, and it exposed the places where what he had in
mind and what I had understood were different, while that was still cheap.

We only built it once the fifth version was approved, and the part we couldn't
cover yet I wrote down as a known gap instead of half-building it.

## 2. AI-generated code that was wrong or risky

In our AI trading arena, the agent loop that the AI wrote sent the whole
conversation back to the model on every tool call. Everything worked and the
agents still traded, so tests didn't catch it. I noticed because the cost per
night and the size of each call kept growing. I didn't want a hard cost cap as
the fix, because cutting an agent off mid-run only hides the problem. We
changed it so each call gets a fresh, short state, and the huge calls almost
disappeared.

## 3. The fastest you shipped something real

The fastest was a new set of trading rules for the AI arena. We agreed on the
rules in the afternoon, and they had to be live before that night's US market
session, so I had a few hours. I only changed the rules, the risk limits and
one bug in the risk calculation. Anything that needed new code, like the system
doing a partial sell at the first target or agents learning from past trades, I
pushed to later, and that night the agents handled the partial sell themselves.
It went to staging that evening, and the next morning we checked the first
night's trades before deciding what to build properly.

## 4. Keeping quality high when AI writes a lot of code

I don't let the same AI session write the code and also judge it. One session
builds, and another session or another model reviews against clear criteria.
For UI, I approve a mockup before any code, and rules that must never break,
like risk limits on a trading agent, go in code instead of the prompt. I
collect fixes, test them locally, deploy once and compare with the previous
version, instead of shipping bug by bug. On my personal Phu Quoc 3D map
project, agents had left dozens of unmerged branches, so I stopped adding
features and did a cleanup phase first.

## Links

Portfolio: <https://nguyentienhung.website>

Most of my recent work is private, so briefly: the AI Trading arena and the
copy-agent screen at TopOneLogic; AI Marketing, a multi-tenant platform that
pulls ad data from Meta and Google and ties ad spend to revenue; a 3D map of
Phu Quoc built with AI agents; and an offline Windows app that turns scanned
paper records into folders and an Excel index.
