# Intent and receipt specification

Status: draft v0.1 for review, 23 December 2026. This is the open trust surface of Rizzbase Escrow. Implementations must not claim compatibility until conformance tests exist.

## Principles

- Canonical encoding before hashing or signing.
- No credentials, private keys or unnecessary personal data in intent records or receipts.
- Every approval binds to exact hashes, target, policy and expiry.
- Receipts are append-only and hash-linked.
- Verification works offline.
- Unknown fields are rejected in security-critical records unless a future version explicitly defines extension handling.

## Encoding and cryptography

Proposed v0.1 choices:

- Canonical CBOR for signed records, with a JSON projection for inspection.
- SHA-256 for record hashes unless a decision record supersedes it; the algorithm identifier is stored explicitly.
- Ed25519 signatures for approvals and receipts.
- AES-256-GCM sealed record encryption through Rizzbase, aligning with the existing `.rizz` format.
- X25519 where sealed recipient packs are needed, through a reviewed library.
- Existing Rizzbase passphrase handling for Project access; any new password-derived key material needs a separate reviewed decision.
- UTC timestamps in RFC 3339 format, plus a monotonic local sequence number. Timestamps alone must not establish ordering.

Final algorithm choices require review against Rizzbase’s existing format. Implementations must use established libraries and published test vectors.

## Intent record

An intent record declares what an agent wants to do before authority is issued.

Required fields:

| Field | Meaning |
|---|---|
| `version` | Specification version, for example `0.1`. |
| `intent_id` | Random unique identifier. |
| `created_at` | UTC creation time. |
| `agent` | Agent identity, tool name and version where known. |
| `goal` | Human-readable purpose. Evidence, not authority. |
| `evidence` | References or hashes supporting the request. Avoid raw sensitive content. |
| `target` | Database identity, environment label and adapter type. |
| `action` | Canonical action class and payload, such as SQL statement hash plus structured operation metadata. |
| `expected_effect` | Expected affected objects and row-count bounds. |
| `rollback_plan` | Strategy, preconditions and manual steps if automatic rollback is unsafe. |
| `expiry` | Time after which the intent cannot be approved or executed. |
| `nonce` | Random value preventing replay. |

Rules:

- The target environment is part of the signed intent. Staging approval never authorises production.
- SQL text may be sealed where it contains sensitive literals; its hash is always present.
- Expected effect must include an upper bound. Execution must stop or require new approval if simulation exceeds it.
- An intent cannot request standing credentials.

## Simulation record

Simulation output is a separate signed or hash-linked record containing:

- intent hash;
- simulator and adapter versions;
- target identity;
- statement classification;
- affected objects;
- estimated and observed affected-row counts;
- lock, timeout and dependency warnings;
- danger score and reason codes;
- simulation start and finish times;
- whether simulation completed, timed out or was inconclusive.

An inconclusive simulation must not be treated as safe.

## Policy decision record

Policy evaluation records:

- intent hash;
- simulation hash;
- policy bundle hash;
- principal, action and resource;
- decision: `allow`, `deny` or `approval_required`;
- matched rule identifiers where disclosure is safe;
- evaluation time and engine version.

## Approval record

Approval signs:

- intent hash;
- simulation hash;
- policy decision hash;
- approver identity and public-key identifier;
- approved scope and expiry;
- approval time and nonce;
- optional human note, minimised for privacy.

Changing the action, target, simulation, policy or expiry invalidates approval.

## Scoped authority

Scoped authority is not a general credential. It must bind to:

- one intent hash;
- one target;
- one action class;
- maximum effect bounds;
- expiry;
- single-use nonce where the target supports it.

The authority itself must never be written to a receipt. Receipts may contain its identifier and revocation state.

## Receipt record

A receipt is emitted for execution, rejection, expiry, failure and rollback events.

Required fields:

| Field | Meaning |
|---|---|
| `version` | Specification version. |
| `receipt_id` | Random unique identifier. |
| `sequence` | Monotonic local sequence number. |
| `previous_receipt_hash` | Hash of the prior receipt in the chain. |
| `intent_hash` | Hash of the canonical intent. |
| `simulation_hash` | Hash of the simulation record, where applicable. |
| `policy_hash` | Hash of the policy bundle used. |
| `approval_hash` | Hash of the approval record, where applicable. |
| `event` | `approved`, `rejected`, `executed`, `failed`, `outcome_unknown`, `revoked` or `rolled_back`. |
| `target` | Database identity and environment. |
| `effect_summary` | Minimised result metadata, such as affected-row count and changed objects. |
| `rollback` | Strategy, state and receipt reference where applicable. |
| `created_at` | UTC event time. |
| `signer` | Public-key identifier. |
| `signature` | Signature over the canonical receipt without the signature field. |

## Verification

A verifier must check:

1. canonical encoding;
2. record hashes;
3. approval signature and expiry;
4. policy and simulation hash binding;
5. receipt signature;
6. hash-chain continuity and sequence;
7. target and environment consistency;
8. that scoped authority was not reused where consumption records exist.

Verification proves integrity and authorisation history for presented records. It does not prove that no other records were deleted unless an external anchor or separate custodian is used.

## Conformance tests to build

- Golden canonical-encoding vectors.
- Tampered intent, simulation, policy, approval and receipt rejection.
- Expired approval rejection.
- Wrong-environment approval rejection.
- Replay rejection.
- Hash-chain gap detection.
- Offline verification without network access.
- Redaction tests proving credentials and sample personal data do not appear in receipts or logs.
