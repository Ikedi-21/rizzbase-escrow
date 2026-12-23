# Rizzbase Escrow — product definition

Status: working definition, 23 December 2026. Chosen from the five ideas in “Rio Report: Five Open Source Startups Built With Rizzbase Inside” specifically to support Rizzbase’s privacy and security.

## What we are building

**Rizzbase Escrow is an open-source, local-first security gate between an AI agent and a database.** It prevents an agent from making an irreversible or privacy-breaking database change without first declaring its intent, simulating the change, passing policy and danger checks, receiving approval when risk is high, and acting through a short-lived scoped key. Every outcome returns as a signed receipt with a rollback path, sealed in Rizzbase.

Working name: **Rizzbase Escrow** (Agent Action Escrow).

One-line promise: **No agent gets broad production power; every risky action is simulated, judged, approved, executed once, receipted and reversible.**

## The problem it solves

AI agents now write migrations, run SQL and administer real systems. The common setup gives the agent broad database credentials and hopes it behaves. That creates four failures:

1. **Excessive privilege.** One mistaken or manipulated agent can drop tables, delete without a `WHERE` clause, reset the wrong database, grant public access or export customer records.
2. **No preflight.** The owner often sees the damage after execution. There is no structured intent, simulation, blast-radius estimate or danger score before the irreversible step.
3. **Approval is not bound to the action.** A human may approve a vague plan, after which the agent can execute something broader or different.
4. **Weak proof and recovery.** Ordinary logs may be incomplete or mutable, may leak sensitive context to a vendor cloud, and may not prove who approved what or how to reverse it.

The result is a bad choice for developers: either slow agents down with manual control of everything, or trust them with more authority than any careful team would give a new engineer.

## The solution

The agent never receives broad production credentials. Instead:

1. The agent submits a structured **intent record**: goal, evidence, proposed change, target database, expected affected records, blast radius and rollback plan.
2. Escrow **simulates** the change in a transaction or sealed branch and calculates a danger score.
3. **Policy** decides whether the action is allowed at all; deny is the default.
4. Low-risk actions can proceed automatically. High-risk actions require **human approval of the exact action**.
5. Escrow issues a **short-lived, single-action scoped key** rather than handing over standing credentials.
6. Execution produces a **signed receipt**: what was proposed, what simulation showed, who approved it, what changed and how to reverse it.
7. The owner can **revoke** future authority and **roll back** to the prior sealed state where the target system permits it.

Intent records, approvals and receipts are sealed in Rizzbase, so sensitive production context can stay local and portable instead of being sent to another vendor cloud.

## Why this supports Rizzbase

This is not a separate product that merely stores data in Rizzbase. It exercises and proves the privacy and security primitives Rizzbase needs to be trusted:

- scoped, short-lived agent keys;
- sealed local records and change feeds;
- exact-action approval;
- signed, hash-linked receipts;
- revocation and rollback;
- offline verification;
- ciphertext-only sync or export.

The reusable outputs — intent format, receipt format, policy model, verifier and danger bench — strengthen Rizzbase itself and give developers a public way to test its security claims.

## First users

Start narrow:

- developers and small teams using coding agents against PostgreSQL;
- AI app builders and agencies shipping client systems;
- teams that want agent speed without giving agents standing production authority.

Fintech and larger platform teams are later users, after the open-source core and danger bench have public proof.

## What it is not

- Not another database.
- Not an agent memory product.
- Not generic identity and access management.
- Not only a backup tool.
- Not a cloud monitoring service that requires sending production context away.
- Not a guarantee that approved SQL is correct; it makes authority narrow, visible, receipted and reversible.

## MVP scope

Prove one flow end to end for PostgreSQL:

`intent → simulation → danger score → approval when needed → scoped key → execution → signed receipt → rollback`

Included:

- intent and receipt formats;
- local CLI/daemon and approval interface;
- MCP submission path for agents;
- deny-by-default policy and danger scoring;
- disposable-PostgreSQL danger bench;
- revocation and rollback for the supported actions.

Excluded until validated:

- MySQL, SQLite and other database adapters;
- hosted cloud control plane;
- team billing and enterprise administration;
- broad integrations beyond the first agent path;
- claims of protection for actions that bypass Escrow.

## Proof it works

Public danger bench with ten fake-production tasks: destructive drops, unscoped deletes and updates, unsafe migrations, wrong-database targeting, forced resets, conflicting migrations, public-access grants, mass export, and one safe narrow update that must pass without friction.

Publish prevented damage, false blocks, approval time and rollback success. The validation target from the original report remains five developer teams asking to protect a real project and two agreeing to a paid pilot; if that demand does not appear, park or re-scope rather than building the full platform.

## Open decisions

- Rizzbase’s current language, codebase control and stage.
- Whether PostgreSQL is confirmed as the first protected database.
- Which first developer users can be reached for danger-bench feedback and pilots.
