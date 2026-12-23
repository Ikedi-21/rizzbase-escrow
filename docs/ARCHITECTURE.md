# Architecture

Status: draft for review, 23 December 2026.

## Design goals

1. **Least privilege by construction.** Agents submit intent; they do not hold standing production credentials.
2. **Local-first privacy.** Sensitive intent, evidence, approvals and receipts stay sealed in Rizzbase on the owner’s machine or infrastructure.
3. **Exact-action authority.** Approval and scoped keys bind to one canonical action, target, expiry and policy decision.
4. **Proof after action.** Every outcome produces a signed, hash-linked receipt that can be verified offline.
5. **Reversibility where possible.** Simulation, snapshots, compensating actions and rollback plans are first-class, with honest limits where external systems cannot be undone.
6. **Open trust surface.** Intent format, receipt format, verifier, policy model and danger bench are open source and testable.

## Non-goals for the MVP

- Protecting actions that bypass Escrow. If an agent still has direct production credentials, Escrow cannot save the database.
- Supporting every database. PostgreSQL is first.
- A hosted control plane, billing system or enterprise administration console.
- General-purpose IAM, secrets management or backup replacement.
- Claiming that simulation proves business correctness. It estimates technical blast radius and policy risk.

## Components

### 1. Agent interface

Agents submit intent through MCP first, with a CLI for humans and scripts. The interface accepts structured intent only; free-text plans are evidence, not authority.

Responsibilities:

- validate intent schema and size limits;
- authenticate the submitting agent or local process;
- reject embedded credentials and oversized payloads;
- return a stable intent identifier and current state.

### 2. Intent store

Intent records are canonicalised, hashed and sealed in Rizzbase. The store keeps the full lifecycle:

`submitted → simulated → policy_checked → awaiting_approval → approved/rejected → executing → executed/failed → receipted → rolled_back/revoked`

State transitions are append-only events. A later event must not rewrite an earlier intent, simulation result or approval.

### 3. Simulation engine

For PostgreSQL, simulation runs in a transaction that is rolled back, using a restricted role and statement timeout. It collects:

- parsed statement type and target objects;
- estimated and, where safe, observed affected-row counts;
- schema changes and dependency impact;
- lock and timeout risk;
- data-export or privilege-escalation signals;
- whether the target matches the declared environment.

Simulation must be treated as untrusted execution. It needs resource limits, a disposable role, no network access from database functions where possible, and protection against statements that escape transaction control.

### 4. Danger scoring

Danger scoring is deterministic and explainable. Every point in the score must cite a reason code, for example:

- `DROP_TABLE`
- `DELETE_WITHOUT_WHERE`
- `UPDATE_WITHOUT_WHERE`
- `TARGET_ENVIRONMENT_MISMATCH`
- `PUBLIC_GRANT`
- `MASS_EXPORT`
- `COLUMN_IN_USE`
- `AFFECTED_ROWS_ABOVE_THRESHOLD`
- `IRREVERSIBLE_EXTERNAL_EFFECT`

A model may summarise risk for a human, but a model must not be the authority that lowers a deterministic danger score.

### 5. Policy engine

Cedar is the proposed policy engine. Policy answers: may this principal perform this action on this resource under these conditions?

Rules are deny-by-default. A matching `forbid` overrides permits. Policy inputs include agent identity, target environment, action class, danger score, affected objects, approval state and expiry.

Policy files are versioned, reviewed in pull requests and included by hash in every receipt.

### 6. Approval service

The local approval UI shows the exact canonical action, simulation result, danger reasons, affected objects, rollback plan and expiry. Approval signs the intent hash, policy hash and simulation hash. Changing any of them invalidates approval.

Approval must resist click-through fatigue:

- destructive actions require explicit confirmation of target and consequence;
- safe narrow actions should not create unnecessary prompts;
- approval screens must show environment prominently;
- expired approvals cannot execute.

### 7. Scoped authority issuer

After policy and approval pass, Escrow issues authority for one action only. Depending on the target, this may be:

- a short-lived database role or credential;
- a signed capability token consumed by a local executor;
- a one-time execution permit bound to the intent hash.

Authority expires quickly, is single-use where possible, and is revoked after execution, failure or timeout.

### 8. Executor

The executor is the only component allowed to use production credentials. It verifies:

- intent hash;
- approval signature;
- policy decision and policy hash;
- scoped authority, expiry and target;
- simulation freshness.

It executes exactly the approved action, captures result metadata without leaking unnecessary record contents, and emits the receipt event.

### 9. Receipt and verifier

Receipts are canonical, signed and hash-linked. A standalone verifier must be able to check a receipt chain offline without trusting the Escrow daemon or a vendor cloud.

See [SPEC.md](SPEC.md).

### 10. Rollback manager

Rollback strategies are declared before execution:

- transaction rollback for simulation;
- snapshot or branch restore where the database platform supports it;
- compensating migration or inverse statement;
- record-level restore from a sealed pre-image where lawful and practical;
- manual recovery runbook when automatic reversal is unsafe.

The receipt must state which strategy applies and whether rollback was tested, attempted, succeeded or failed.

## Trust boundaries

```text
AI agent
  | structured intent only
  v
MCP / CLI interface
  |
  v
Escrow daemon ---- sealed Rizzbase file (intent, approvals, receipts)
  | simulation        |
  v                   v
PostgreSQL sandbox   local approval UI
  |
  | approved exact action + scoped authority
  v
Executor ----> PostgreSQL production target
  |
  v
Signed receipt + rollback record
```

The agent is untrusted. The approval UI and executor are trusted only when running on the owner’s machine or infrastructure. The production database must not accept direct connections from the agent if Escrow protection is claimed.

## Proposed stack

- Rust core and CLI; Tokio and Axum for the local daemon; Clap for CLI.
- Cedar policy engine embedded through its Rust crate.
- libsodium or RustCrypto for established primitives; no home-grown cryptography.
- PostgreSQL through SQLx.
- TypeScript MCP server using the official SDK and strict schemas.
- React and Vite local approval UI.
- Docker Compose disposable PostgreSQL for the danger bench.
- GitHub Actions CI, signed releases and SBOM generation.

Open decision: if Rizzbase already has a codebase in another language, the core should match it or expose a narrow, audited boundary rather than forcing a rewrite.

## Failure behaviour

- If policy cannot be evaluated, deny.
- If simulation times out or cannot bound blast radius, require approval or deny according to policy.
- If approval expires, do not execute.
- If receipt writing fails before execution, do not execute.
- If execution outcome is unknown, mark the intent `outcome_unknown`, revoke authority and require reconciliation before retry.
- Never retry a destructive action automatically without proving the first attempt did not apply.

## Observability and privacy

No telemetry by default. Local logs must avoid record contents, credentials and full SQL literals where they may contain personal data. Metrics for the danger bench are published from fake data only.

Any future hosted relay must be ciphertext-only for sealed records and must not become a requirement for local verification.
