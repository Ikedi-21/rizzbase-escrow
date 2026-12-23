# 0005 — Rizzbase integration boundary

Status: proposed, 23 December 2026. Needs founder and maintainer agreement.

## Context

Escrow records should be sealed in a dedicated Rizzbase Project. Rizzbase SDKs talk to a separately installed, checksum-verified engine; the engine is never downloaded automatically. Directly importing engine internals would couple Escrow to APIs that may not be public or stable.

## Options

- Import `rizzbase/engine/core` directly.
- Use the installed-engine process-client pattern like the existing SDKs.
- Reimplement `.rizz` storage inside Escrow.

## Decision (proposed)

Start with the installed-engine process-client pattern and stable V1 `.rizz` files. Escrow queues writes in its Go daemon to respect single-writer locking, checks record-size limits before writing, and pins/verifies engine version compatibility.

## Consequences

Looser coupling and clearer security review, at the cost of process-management complexity. Reimplementing storage is rejected: it would fork the security-critical format.

## Review trigger

The founder offers a stable public Go API for embedding, or process-client limits block the danger bench.
