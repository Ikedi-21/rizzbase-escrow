# Phase 1 implementation plan

Status: in progress, 23 December 2026. Decision records 0001–0004 are accepted for Phase 1 and 0005 (Rizzbase integration boundary) is proposed for founder agreement. The Go record core, JSON schemas, offline verifier CLI and negative-test suite are implemented on the Phase 1 branch; golden vectors and founder review remain part of the exit gate.

Phase 1 turns the draft specification into a testable trust surface before any database execution is built. The goal is simple: a third party can create sample intent, simulation, policy-decision, approval and receipt records, verify them offline, and prove that tampering, replay, expiry and wrong-environment approval are rejected.

## Why this phase comes first

Rizzbase Escrow is security software. If the record formats, canonical encoding, signatures and verifier are weak, later PostgreSQL simulation and approval UI work will only make an unsafe core look polished.

Phase 1 therefore proves the parts that must not change casually:

- exact-action binding;
- canonical encoding;
- hash chaining;
- approval expiry and replay resistance;
- offline verification;
- privacy-preserving receipt contents.

## Decisions required before code

These decisions must be recorded before implementation starts:

1. **Rizzbase integration boundary.** Import the Go engine core directly, or use the existing installed-engine process-client pattern? Target stable V1 `.rizz` files or V2 paged preview first?
2. **Core language.** Go, matching the existing Rizzbase engine and CLI. Record this as the first decision record.
3. **Canonical encoding.** Confirm canonical CBOR for signed records, with JSON only as an inspection projection.
4. **Hash algorithm.** Use SHA-256 unless a measured reason requires another algorithm; record the algorithm identifier in every record.
5. **Signature algorithm.** Confirm Ed25519 for approvals and receipts.
6. **Key storage.** Confirm OS keychain for the MVP, with hardware-key approval later.
7. **PostgreSQL-first scope.** Confirm PostgreSQL is the first and only MVP database adapter.

No code should silently settle these decisions. Each one needs a short decision record with context, options, decision, consequences and review trigger.

## Work package 1: decision records

Deliverables:

- `docs/decisions/0001-core-language.md`
- `docs/decisions/0002-canonical-encoding.md`
- `docs/decisions/0003-cryptography.md`
- `docs/decisions/0004-postgresql-first.md`

Acceptance criteria:

- Each decision names the alternatives considered.
- Security and privacy consequences are explicit.
- The decision can be revisited only through a new record that supersedes the old one.

## Work package 2: record schemas

Define machine-readable schemas for:

- intent record;
- simulation record;
- policy-decision record;
- approval record;
- receipt record;
- scoped-authority consumption record.

Rules:

- Unknown fields in security-critical records are rejected.
- Credentials, private keys and unnecessary personal data are forbidden fields.
- Every record carries a version and algorithm identifiers where relevant.
- Target environment is mandatory in intent, approval and receipt records.
- Expiry and nonce are mandatory where replay matters.

Acceptance criteria:

- Valid sample records pass schema validation.
- Missing target, expiry, nonce or hash-binding fields fail.
- Oversized payloads fail before hashing or signing.

## Work package 3: canonical encoding and hashing

Deliverables:

- Canonical encoder and decoder.
- Golden test vectors for every record type.
- Hash functions with explicit algorithm identifiers.

Acceptance criteria:

- The same logical record always produces the same bytes and hash.
- Field-order changes in JSON input do not change the canonical hash.
- Duplicate fields, unknown fields and non-canonical encodings are rejected.
- Test vectors are published so other implementations can match them.

## Work package 4: signing and approval verification

Deliverables:

- Ed25519 signing and verification through an established library.
- Approval verification bound to intent hash, simulation hash, policy hash, target, expiry and nonce.

Acceptance criteria:

- A valid approval verifies offline.
- Changing the action, target, simulation, policy or expiry invalidates approval.
- Expired approval is rejected.
- Replayed approval or scoped-authority nonce is rejected.
- Staging approval cannot authorise production.

## Work package 5: receipt chain verifier

Deliverables:

- Standalone offline verifier.
- Sample receipt chain using fake data only.
- Clear error codes for every verification failure.

The verifier must check:

1. canonical encoding;
2. record hashes;
3. approval signature and expiry;
4. policy and simulation hash binding;
5. receipt signature;
6. hash-chain continuity and sequence;
7. target and environment consistency;
8. scoped-authority reuse where consumption records exist.

Acceptance criteria:

- A valid chain verifies without network access.
- A tampered receipt fails.
- A missing receipt creates a detectable chain gap.
- A receipt containing sample credentials or personal data fails redaction tests.

## Work package 6: negative-test suite

Security-critical code needs failure tests, not only success cases.

Required tests:

- tampered intent;
- tampered simulation;
- tampered policy decision;
- tampered approval;
- tampered receipt;
- expired approval;
- replayed nonce;
- wrong target environment;
- hash-chain gap;
- unknown field injection;
- oversized record;
- credential or personal-data leakage in receipt and logs.

## Out of scope for Phase 1

- PostgreSQL execution.
- MCP server.
- Approval UI.
- Hosted relay or cloud control plane.
- MySQL or SQLite adapters.
- Production-readiness claims.

## Exit gate

Phase 1 is complete only when:

- decision records are merged;
- schemas and golden vectors are published;
- the offline verifier passes valid records and rejects every negative test;
- documentation matches implemented behaviour;
- the threat model is updated for any changed trust boundary.

## Next phase after the exit gate

Phase 2 builds the danger-bench harness with disposable PostgreSQL databases and fake data. Phase 3 connects the verified Go record core to PostgreSQL simulation, policy, approval, scoped authority, execution and rollback.
