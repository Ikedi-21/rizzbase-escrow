# Phase 3 plan — PostgreSQL MVP gate

Status: in progress, 23 December 2026.

Phase 3 connects the verified record core (Phase 1) and danger/policy layer (Phase 2) to one complete protected flow:

`intent → simulation → danger score → policy → approval when needed → single-use scoped authority → bounded execution → signed receipt → rollback`

## Delivered on the Phase 3 branch

- `internal/gate` — the gate itself:
  - danger analysis before simulation, so destructive actions (score ≥ 90) are denied without being run even in a rolled-back transaction;
  - simulation inside a transaction that always rolls back, with statement timeout;
  - re-analysis with simulated row counts, so exceeding the declared effect bound denies;
  - deny-by-default policy; inconclusive simulation can never allow;
  - exact-action human approval bound to intent, simulation and policy hashes, verified before execution;
  - single-use scoped authority bound to one intent, consumed on execution, replay rejected;
  - bounded execution: the transaction commits only when affected rows stay within the declared bound, otherwise it rolls back;
  - signed, hash-linked receipts for executed, rejected and failed outcomes;
  - rollback through an inverse statement on the same bounded path, recorded as a `rolled_back` receipt.
- `internal/gate.PostgresExecutor` — pgx-backed executor. Agents never see database credentials; the gate owns the connection pool.
- `cmd/escrow` — CLI submitting one SQL action through the gate, with terminal exact-action approval (type `APPROVE`) and the signed bundle printed as JSON.
- Unit tests with a fake executor, plus real-PostgreSQL tests gated on `ESCROW_TEST_PG_DSN` covering narrow update execution, unscoped-delete and drop-table denial with data intact, approved unscoped update and rollback. Verified 23 December 2026 against a disposable PostgreSQL 16.4 cluster seeded with 10,000 fake customers: 51 tests passing, no skips, and the CLI executed a narrow update while denying `DROP TABLE`.

## Honest limits

- Keys are ephemeral per CLI invocation. OS-keychain custody, rotation and hardware-key approval are future work; do not claim production readiness.
- Rollback supports safe inverse statements. Destructive DDL rollback remains backup-restore.
- `COPY` export execution through the gate is refused in the MVP; classification and policy still apply.
- SQL classification is deterministic pattern analysis combined with transaction simulation, not a full SQL parser or dependency analysis.
- No MCP server, approval UI, Rizzbase Project sealing or revocation service yet. Records are emitted as JSON bundles; sealing them in Rizzbase follows the proposed integration boundary in decision record 0005.
- Protection claims require that agents hold no direct production credentials.

## Exit gate

Phase 3 is complete when:

- the danger bench passes against disposable PostgreSQL through this gate, not the model;
- approval, scoped authority, receipt and rollback are exercised end to end on fake data;
- documentation matches implemented behaviour;
- the founder has reviewed the integration boundary and key-custody direction.

## Next phase

Phase 4 is developer validation: recruit teams using coding agents with PostgreSQL, observe setup friction, false blocks and approval fatigue, and seek five teams willing to protect a real project and two paid pilots — or park/re-scope honestly.
