# Rizzbase integration findings

Status: reviewed 23 December 2026 from the public Rizzbase repository supplied by the maintainer: https://github.com/pazti/rizzbase

The repository currently redirects to `Rizzbase/Rizzbase`. This document records only public facts needed to align Rizzbase Escrow with the existing codebase. It does not grant access to, or change, the Rizzbase repository.

## Collaboration model

Ikedinachi is building Escrow for Rizzbase, and he and the Rizzbase founder have spoken and are working on it together. Escrow should therefore be designed as a companion project that can be reviewed, adopted or integrated by Rizzbase, not as an unrelated fork or competing database.

That collaboration changes the engineering choices, not the product solution. The main solution remains: no agent gets broad production power; every risky action is simulated, judged, approved, executed once, receipted and reversible. Matching Rizzbase’s Go engine, SDK patterns, security posture and documentation style makes that solution easier to review, integrate and trust.

Working principles:

- Keep Escrow in its own repository until the founder and Ikedinachi agree on adoption or integration.
- Prefer interfaces Rizzbase already supports before inventing new boundaries.
- Record integration decisions for founder review instead of silently coupling Escrow to internal APIs.
- Treat licence alignment, release ownership and security-reporting routes as joint decisions.
- Do not change the Rizzbase repository without explicit maintainer direction.

## What Rizzbase is today

Rizzbase is a working local encrypted document database, not only an idea.

Public repository evidence shows:

- **Core:** Go engine and CLI.
- **SDKs:** Node.js/TypeScript, Python and Go.
- **Desktop:** Wails Studio with a React interface, using the local Go core.
- **Web preview:** React, Vite and Tailwind CSS using sample data.
- **Storage:** V1 encrypted `.rizz` file; V2 preview authenticated encrypted pages in a `.rizz` directory.
- **Vocabulary:** Project, Lobby and Yap, with neutral Collection and Document aliases.
- **Encryption:** AES-256-GCM.
- **Key derivation:** PBKDF2-HMAC-SHA256 with 600,000 iterations.
- **Release line:** engine and published Node/Python packages at 1.3.0 in the reviewed README; security fixes supported on 1.3.x.
- **Licence:** MIT.
- **Conformance:** fixtures and runners for format and SDK behaviour.
- **Cloud:** encrypted sync, storage, roles and auth in gated early access; local use needs no account or server.

## Stack decision for Escrow

The earlier Rust-core proposal is superseded for planning purposes. Escrow should match Rizzbase:

- **Go core and CLI** for intent handling, policy checks, danger scoring, scoped authority, execution, receipts and verification.
- **Go PostgreSQL driver** such as pgx for simulation, transactions, savepoints, roles and `EXPLAIN`.
- **TypeScript MCP server** for agent submission, matching the existing Node/TypeScript SDK audience.
- **React and Vite approval UI**, matching the existing Studio/web stack. Wails can be considered later if a desktop approval app is needed.
- **Established Go cryptography:** Ed25519 and SHA-256 from the standard library where suitable; AES-256-GCM alignment with Rizzbase; X25519 or Argon2id only through reviewed `golang.org/x/crypto` packages if the design requires them.
- **Policy:** evaluate Cedar bindings, Open Policy Agent and a small deterministic Go policy core. The MVP must not depend on a policy engine that cannot be embedded, tested and verified offline.

Rust remains present in the Rizzbase repository for the Doctor tool, but it is not the main engine language. Escrow should not force a second core language without a measured reason.

## Integration boundary

Escrow should treat Rizzbase as the sealed local record store, not as the production database being protected.

Recommended boundary:

```text
AI agent
  -> TypeScript MCP interface
  -> Go Escrow daemon / CLI
  -> Rizzbase Project (.rizz) for sealed intent, approval and receipt records
  -> PostgreSQL simulation and executor
  -> signed receipt written back to Rizzbase
```

Integration rules:

1. Escrow records live in a dedicated Rizzbase Project or Lobby, separate from application data.
2. Passphrases are supplied through private stdin/API input or a secrets manager, never command-line arguments, logs or receipts.
3. Escrow must respect Rizzbase file locking and single-writer limits. Concurrent agent submissions need a queue in the Go daemon.
4. Record-size limits must be checked before writing. Large evidence should be stored by hash and reference, not copied into receipts.
5. JSON export is plaintext and must never be used for routine receipt export. Receipt export needs a signed, minimised format.
6. V1 whole-file behaviour and V2 preview limits must be measured with realistic intent/receipt volumes before claiming scale.
7. Escrow must pin and verify the Rizzbase engine version and project-format compatibility, following the existing SDK pattern.
8. The SDK/engine must never be downloaded automatically by Escrow. Installation remains explicit and checksum-verified.

## Security alignment

Escrow should reuse Rizzbase’s security posture:

- fail closed on wrong passphrase or damaged ciphertext;
- no recovery back door;
- owner-only file permissions where the platform supports them;
- no secrets in arguments, source, logs, issues or Git history;
- fake data only in tests, benchmarks and screenshots;
- private vulnerability reporting;
- honest limits for hostile processes running as the same user.

Escrow adds controls Rizzbase does not claim by itself:

- exact-action approval;
- deterministic danger scoring;
- deny-by-default policy;
- short-lived single-action authority;
- signed hash-linked receipts;
- revocation and rollback records;
- offline receipt verification.

## Open integration questions

1. Should Escrow import `rizzbase/engine/core` directly, or talk to the installed engine through the existing process-client pattern?
2. Which Rizzbase format should Escrow target first: stable V1 file or V2 paged preview?
3. Can a dedicated Escrow Project be opened safely while Studio or another SDK process has it open?
4. What record volume and write frequency can V1/V2 handle for intent and receipt chains?
5. Should receipt-chain anchoring use Rizzbase Cloud ciphertext sync later, or remain export-only?
6. Which licence should Escrow use, given Rizzbase is MIT and Escrow currently proposes Apache-2.0?

## Immediate consequence

Phase 1 should now produce Go decision records and a Go verifier prototype, not a Rust workspace. The first code milestone is a Go package that can canonicalise, hash, sign and verify intent/approval/receipt records, with golden vectors that TypeScript and Python implementations can later match.
