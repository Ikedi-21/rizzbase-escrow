# 0002 — Canonical encoding: CBOR

Status: accepted for Phase 1, 23 December 2026. Founder review welcome.

## Context

Approvals and receipts sign exact records. JSON field order, number formatting and duplicate keys make raw JSON unsafe as the signed form.

## Options

- Canonical CBOR (RFC 8949 deterministic encoding) with JSON as inspection projection.
- Canonical JSON (JCS, RFC 8785).
- Custom length-prefixed encoding.

## Decision

Canonical CBOR through the established `github.com/fxamacker/cbor/v2` library, with strict decoding: unknown fields, duplicate map keys, oversized input and non-canonical re-encoding are rejected. JSON is only a projection for inspection and tooling; verification re-canonicalises before hashing.

## Consequences

Other implementations must match published golden vectors. Record size is bounded at 64 KiB, matching Rizzbase's documented per-operation request limit, so records can be sealed in a Project.

## Review trigger

A second implementation cannot match the golden vectors, or Rizzbase adopts a different canonical form for sealed records.
