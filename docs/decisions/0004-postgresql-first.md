# 0004 — PostgreSQL first

Status: accepted for Phase 1, 23 December 2026. Founder review welcome.

## Context

Escrow protects databases agents act on. Simulation and rollback need transactions, savepoints, roles and `EXPLAIN`. Rizzbase itself is the sealed record store, not the protected production database.

## Options

- PostgreSQL first, other adapters after validation.
- SQLite first for local simplicity.
- Multiple adapters from the start.

## Decision

PostgreSQL is the first and only MVP adapter, through a Go driver such as pgx. Phase 1 builds no execution at all; it proves records and verification first.

## Consequences

Danger-bench proof targets the database where agent damage is most consequential. MySQL/SQLite users wait until the trust surface is proven.

## Review trigger

Validation shows first users overwhelmingly need another database, or PostgreSQL simulation cannot bound blast radius for the danger-bench cases.
