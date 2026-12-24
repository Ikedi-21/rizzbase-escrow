# Roadmap

Status: draft for review, 23 December 2026.

## Phase 0 — Foundation and definition

Goal: agree what is being built before code creates accidental commitments.

- Product definition and non-goals.
- Architecture and trust boundaries.
- Threat model.
- Draft intent and receipt specification.
- Danger-bench tasks and pass criteria.
- Repository workflow: branch, pull request, review, merge.

Exit gate: maintainer merges the foundation pull request or records requested changes.

## Phase 1 — Specification and verifier

Detailed plan: [PHASE_1_PLAN.md](PHASE_1_PLAN.md).

Goal: make the trust surface concrete and testable.

- Finalise canonical intent, simulation, policy-decision, approval and receipt records.
- Publish golden test vectors.
- Build offline receipt-chain verifier.
- Add tamper, replay, expiry and wrong-environment tests.

Exit gate: a third party can verify sample receipts offline and tampered records fail.

## Phase 2 — Danger bench harness

Detailed plan: [PHASE_2_PLAN.md](PHASE_2_PLAN.md).

Goal: prove the problem and measure prevention before building a broad product.

- Disposable PostgreSQL seed databases with fake data.
- Ten danger-bench tasks.
- Run tasks with direct access and through a minimal Escrow gate.
- Publish prevented damage, false blocks, approval time and rollback results.

Exit gate: destructive tasks do not execute silently and the safe narrow update passes cleanly.

## Phase 3 — PostgreSQL MVP gate

Detailed plan: [PHASE_3_PLAN.md](PHASE_3_PLAN.md).

Goal: one complete protected flow.

`intent → simulation → danger score → approval when needed → scoped key → execution → signed receipt → rollback`

- PostgreSQL simulation in a rolled-back transaction.
- Deterministic danger scoring with reason codes.
- Policy integration: deterministic Go policy core first; Cedar bindings or Open Policy Agent only if they preserve offline verification and deny-by-default outcomes.
- Local approval UI.
- Short-lived scoped authority and executor.
- Revocation and rollback for supported actions.
- MCP submission path for agents.

Exit gate: danger bench passes through the real MVP flow, not a scripted shortcut.

## Phase 4 — Developer validation

Plan, outreach and demo script: [VALIDATION.md](VALIDATION.md). Pilot quickstart: [QUICKSTART.md](QUICKSTART.md).

Goal: learn whether teams will trust and pay for the gate.

- Recruit developer teams using coding agents with PostgreSQL.
- Observe setup friction, false blocks and approval fatigue.
- Test bypass routes and deployment guidance.
- Seek five teams willing to protect a real project and two paid pilots.

Exit gate: paid-pilot demand exists, or the project is parked or re-scoped honestly.

## Phase 5 — Hardening and ecosystem

Only after validation:

- independent security review;
- signed releases, SBOM and reproducible builds;
- Python SDK;
- MySQL and SQLite adapters;
- team policy packs and hosted approval relay;
- audit export and incident replay;
- external receipt anchoring;
- hardware-key approval.

## Deliberately excluded until validated

- Hosted cloud control plane as a requirement.
- Billing and enterprise administration.
- Broad database support.
- Agent-memory features.
- Claims of protection where agents retain direct production credentials.
