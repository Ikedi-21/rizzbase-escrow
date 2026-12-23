# Phase 4 — developer validation plan

Status: starting 23 December 2026. Phases 0–3 are merged; the gate works against disposable PostgreSQL. Phase 4 answers one question: **do real teams want this enough to use it and pay for a pilot?**

## The offer

Do not hand teams a repository and hope. Offer a 15-minute demo on fake data, then a small pilot:

1. **Demo (15 minutes, fake data).** Run the danger bench, execute a safe narrow update, watch `DROP TABLE` and unscoped `DELETE` get denied with signed receipts, trigger exact-action approval. Script below.
2. **Pilot (1–2 weeks, staging only).** The team routes one coding agent's database actions through the gate against staging. We observe setup friction, false blocks and approval fatigue together.
3. **Paid pilot.** Teams that want production protection, key custody, MCP integration or support agree a paid pilot scope. Payment is the validation signal, not compliments.

Never ask a team to point the MVP at production. Keys are ephemeral and there is no key custody yet; say so plainly. Honesty is the pitch.

## Who to approach first

In order of warmth:

1. Teams the Rizzbase founder already knows who use coding agents with PostgreSQL.
2. Developers Ikedinachi knows personally who ship with AI agents.
3. Small agencies and AI app builders shipping client systems on PostgreSQL/Supabase.
4. Public communities: GitHub, X/Twitter build-in-public posts with the danger-bench report, relevant Discord/Slack communities, local developer meetups.

Target profile: uses a coding agent (Claude Code, Cursor, Copilot, etc.), has a PostgreSQL database the agent can reach, and has felt fear or damage from agent actions. If they have never worried, they are not first users.

## Outreach messages

### Warm intro (someone you know)

> Hi [name], I'm building Rizzbase Escrow with the Rizzbase founder — a local-first security gate between AI agents and databases. The agent never gets broad production credentials: every risky action is simulated, scored, approved by a human when needed, executed once within a row bound, and returned as a signed receipt.
>
> It already stops DROP TABLE, unscoped DELETE/UPDATE, wrong-environment actions and mass export in our danger bench, while letting a safe narrow update pass.
>
> Can I show you a 15-minute demo on fake data this week? If it's useful, I'd like to pilot it with your team on staging and learn where it blocks real work. Honest criticism welcome: [repo link]

### Cold message (community / DM)

> Do you let your coding agent touch your PostgreSQL database directly?
>
> We built an open-source gate that sits between the agent and the database: simulation, danger scoring, exact-action human approval, single-use scoped authority, signed receipts, rollback. Danger bench results and a 15-minute quickstart are here: [repo link]
>
> Looking for 5 teams to pilot it on staging and tell us where it gets in the way. Fake/staging data only for now — keys are ephemeral in the MVP and we'd rather be honest than oversell.

### Public post

> Your coding agent has production database credentials. One bad migration and it's gone.
>
> We built Rizzbase Escrow: no agent gets broad production power. Every risky action is simulated, judged, approved, executed once, receipted and reversible.
>
> Danger bench: 10/10 fake-production tasks handled — destructive actions denied or approval-gated, safe update passed, every receipt verified. Repo + quickstart: [link]
>
> Looking for pilot teams using agents with PostgreSQL.

## Demo script (15 minutes)

1. **Problem (2 min).** "Your agent has broad credentials. One mistake drops a table or deletes without WHERE. Approval today is vague and logs don't prove who approved what."
2. **Danger bench (4 min).** `go run ./cmd/danger-bench` — walk the table: prevented damage, no false block, verified receipts.
3. **Safe action (3 min).** Quickstart step 3: narrow update executes with a signed receipt.
4. **Destructive actions (3 min).** Quickstart step 4: DROP and unscoped DELETE denied, data intact, rejected receipts.
5. **Approval (2 min).** Quickstart step 5: exact SQL, danger reasons, estimated rows; approve or refuse.
6. **Ask (1 min).** "Would you pilot this on staging for two weeks? What would have to be true for production? What would you pay for that?"

## What to record for every team

Use `docs/validation-tracker.csv` as the template. Record: team, contact, agent used, database, demo date, pilot agreed, false blocks, approval friction, missing features, paid-pilot signal, verbatim quotes. Quotes matter more than summaries.

## Exit gate

- Five developer teams ask to protect a real project.
- Two agree to a paid pilot.
- If that demand does not appear after genuine outreach, park or re-scope honestly instead of building Phase 5.

## Safety rules

- Fake or staging data only until key custody lands.
- Never collect a pilot team's production credentials or customer data.
- Publish failures and false blocks, not only prevented damage.
- No spam: warm intros and relevant communities, one follow-up maximum.
