# 0001 — Core language: Go

Status: accepted for Phase 1, 23 December 2026. Founder review welcome.

## Context

Escrow is being built for Rizzbase, with the Rizzbase founder involved. The public Rizzbase repository shows a Go engine and CLI, TypeScript/Python/Go SDKs, React/Wails Studio and AES-256-GCM `.rizz` Projects on a 1.3.x release line. An earlier Rust-core proposal predated that review.

## Options

- Rust core with a narrow boundary to Rizzbase.
- Go core matching the Rizzbase engine.
- TypeScript core matching the Node SDK.

## Decision

Go core and CLI. TypeScript remains the MCP/agent interface; React and Vite remain the approval UI.

## Consequences

The founder can review the core in the engine's language, Escrow can follow Rizzbase CLI, SDK and security patterns, and adoption or integration stays realistic. The product solution is unchanged: simulated, judged, approved, executed once, receipted and reversible. Escrow must not couple itself to unstable internal APIs without a separate decision.

## Review trigger

Rizzbase changes its engine language, or measured performance/security evidence shows Go cannot meet a stated requirement.
