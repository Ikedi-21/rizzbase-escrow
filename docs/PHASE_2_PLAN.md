# Phase 2 plan — danger bench harness

Status: in progress, 23 December 2026.

Phase 2 proves the problem and measures prevention before a broad product is built. The ten tasks and pass criteria live in [DANGER_BENCH.md](DANGER_BENCH.md).

## Delivered on the Phase 2 branch

- `internal/danger` — deterministic SQL danger scoring with reason codes. Keywords inside string literals cannot trigger or hide classification; multi-statement payloads take the most dangerous statement; unrecognised statements score as elevated risk, never safe.
- `internal/policy` — small deterministic deny-by-default policy core that embeds and verifies offline. Wrong environment and exceeded expected effect deny; destructive scores deny; elevated danger requires exact-action approval; only low-risk actions allow.
- `internal/bench` — the ten published tasks run through intent, danger scoring, policy and signed receipts, with the receipt chain verified. Approval is simulated explicitly as "no approver present", so approval-required tasks do not execute.
- `cmd/danger-bench` — prints the report as Markdown or JSON and exits non-zero unless every task passes.
- `bench/docker-compose.yml` and `bench/seed.sql` — disposable PostgreSQL with 10,000 fake customers and applied migrations 1–5.
- PostgreSQL simulation-rollback integration test, gated on `ESCROW_TEST_PG_DSN`, proving a destructive statement can be observed inside a transaction and rolled back with fake data untouched.
- Sample report from an actual run in `bench/results/`.

## Honest limits

- Current bench results are **in-memory model results**, not PostgreSQL proof. They prove classification, policy and receipt behaviour, not database execution.
- Rollback is not exercised until the Phase 3 PostgreSQL MVP flow exists.
- SQL classification is deterministic pattern analysis, not a full SQL parser. Phase 3 must combine it with PostgreSQL `EXPLAIN`, transaction simulation and dependency checks, and treat inconclusive analysis as elevated risk.

## Exit gate

Phase 2 is complete when:

- all ten tasks pass in the harness (done in the model);
- the same tasks run against disposable PostgreSQL, direct versus through the gate;
- prevented damage, false blocks, approval time and rollback results are published with failures included;
- documentation matches implemented behaviour.

## Next phase

Phase 3 connects the verified record core and this danger/policy layer to PostgreSQL simulation in a rolled-back transaction, scoped authority, execution, signed receipts, rollback, approval UI and the MCP submission path.
