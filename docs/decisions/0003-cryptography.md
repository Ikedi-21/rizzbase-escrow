# 0003 — Cryptography: SHA-256 and Ed25519

Status: accepted for Phase 1, 23 December 2026. Founder review welcome.

## Context

Escrow needs record hashes, approval signatures and receipt signatures that verify offline, plus sealed storage through Rizzbase (AES-256-GCM with PBKDF2-HMAC-SHA256).

## Options

- SHA-256 + Ed25519 from the Go standard library.
- BLAKE3 + Ed25519 through third-party packages.
- ECDSA P-256 for hardware-key compatibility first.

## Decision

SHA-256 record hashes and Ed25519 approval/receipt signatures, both domain-separated per record type (`rizzbase-escrow/v0.1/<domain>`). Algorithm identifiers are stored in every record. Sealed storage reuses Rizzbase AES-256-GCM Project handling; Escrow does not invent passphrase derivation. OS keychain storage is the MVP key-custody target, hardware keys later.

## Consequences

No home-grown primitives and minimal dependency surface. Key custody, rotation and revocation still need a dedicated design before production claims.

## Review trigger

Hardware-key approval becomes a launch requirement, or a standard-library primitive is deprecated for this use.
