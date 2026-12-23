# Rizzbase Escrow

**An open-source, local-first security gate between AI agents and databases.**

Rizzbase Escrow prevents an AI agent from making an irreversible or privacy-breaking database change without first declaring its intent, simulating the change, passing policy and danger checks, receiving approval when risk is high, and acting through a short-lived scoped key. Every outcome returns as a signed receipt with a rollback path, sealed in Rizzbase.

> No agent gets broad production power. Every risky action is simulated, judged, approved, executed once, receipted and reversible.

## Status

Phase 3 PostgreSQL MVP gate. This repository contains the product definition, architecture, threat model, draft intent/receipt specification, roadmap, decision records, JSON schemas, a Go record core (canonical CBOR, SHA-256, Ed25519, offline verification), deterministic danger scoring with deny-by-default policy, the ten-task danger bench, and a PostgreSQL gate implementing intent → simulation → danger score → policy → exact-action approval → single-use scoped authority → bounded execution → signed receipt → rollback. Keys are ephemeral in the MVP CLI and bench results are model results until the bench passes against disposable PostgreSQL through the gate. Escrow does **not** yet provide production protection. Do not rely on it to guard a real database until a tested release is published and independently reviewed.

## The problem

AI agents now write migrations, run SQL and administer real systems. The common setup gives the agent broad database credentials and hopes it behaves. That creates four failures:

1. **Excessive privilege.** One mistaken or manipulated agent can drop tables, delete without a `WHERE` clause, reset the wrong database, grant public access or export customer records.
2. **No preflight.** The owner often sees damage after execution. There is no structured intent, simulation, blast-radius estimate or danger score before the irreversible step.
3. **Approval is not bound to the action.** A human may approve a vague plan, after which the agent can execute something broader or different.
4. **Weak proof and recovery.** Ordinary logs may be incomplete or mutable, may leak sensitive context to a vendor cloud, and may not prove who approved what or how to reverse it.

Developers are left with a bad choice: slow agents down by manually controlling everything, or trust them with more authority than a careful team would give a new engineer.

## The solution

The agent never receives broad production credentials. Instead:

1. The agent submits a structured **intent record**: goal, evidence, proposed change, target database, expected affected records, blast radius and rollback plan.
2. Escrow **simulates** the change in a transaction or sealed branch and calculates a danger score.
3. **Policy** decides whether the action is allowed at all. Deny is the default.
4. Low-risk actions can proceed automatically. High-risk actions require **human approval of the exact action**.
5. Escrow issues a **short-lived, single-action scoped key** rather than handing over standing credentials.
6. Execution produces a **signed receipt**: what was proposed, what simulation showed, who approved it, what changed and how to reverse it.
7. The owner can **revoke** future authority and **roll back** where the target system permits it.

Intent records, approvals and receipts are sealed in Rizzbase so sensitive production context can stay local and portable instead of being sent to another vendor cloud.

## Why Rizzbase?

Rizzbase Escrow is being built to support and prove Rizzbase’s privacy and security model. It exercises the primitives Rizzbase needs to be trusted:

- scoped, short-lived agent keys;
- sealed local records and change feeds;
- exact-action approval;
- signed, hash-linked receipts;
- revocation and rollback;
- offline verification;
- ciphertext-only sync or export.

The reusable outputs — intent format, receipt format, policy model, verifier and danger bench — should strengthen Rizzbase itself and give developers a public way to test its security claims.

## First users

The first release targets developers and small teams using coding agents against PostgreSQL. AI app builders and agencies shipping client systems are the next audience. Larger platform and regulated teams come only after the open-source core has public proof and review.

## What this is not

- Not another database.
- Not an agent-memory product.
- Not generic identity and access management.
- Not only a backup tool.
- Not a cloud monitoring service that requires sending production context away.
- Not a guarantee that approved SQL is correct. It makes authority narrow, visible, receipted and reversible.

## Planned stack

Rizzbase already has a Go engine and CLI, TypeScript/Python/Go SDKs and a React/Wails Studio. Escrow should match that codebase:

- **Go core and CLI** for the escrow engine, policy checks, scoped keys, receipt verification and rollback.
- **Deny-by-default policy**, evaluated through Cedar bindings, Open Policy Agent or a small deterministic Go policy core that can run and verify offline.
- **Established cryptography only:** Ed25519, SHA-256 hash chains and AES-256-GCM alignment with Rizzbase; X25519 or Argon2id only through reviewed libraries if required.
- **PostgreSQL first** through a Go driver such as pgx, because transactions, savepoints, roles and `EXPLAIN` make simulation and rollback realistic.
- **TypeScript MCP server** so agents can submit intent through a standard interface.
- **React and Vite local approval UI** for reviewing exact actions before approval.
- **Apache-2.0 licence** proposed for Escrow; Rizzbase itself is MIT, so licence alignment still needs a maintainer decision.

See [docs/RIZZBASE_INTEGRATION.md](docs/RIZZBASE_INTEGRATION.md) and [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md).

## Documentation

- [PRODUCT.md](PRODUCT.md) — what we are building, who it serves, MVP scope and non-goals.
- [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) — components, trust boundaries, data flow and implementation choices.
- [docs/THREAT_MODEL.md](docs/THREAT_MODEL.md) — assets, adversaries, abuse cases, mitigations and residual risk.
- [docs/SPEC.md](docs/SPEC.md) — draft intent-record and signed-receipt formats.
- [docs/DANGER_BENCH.md](docs/DANGER_BENCH.md) — the public proof: ten fake-production tasks and pass criteria.
- [docs/ROADMAP.md](docs/ROADMAP.md) — build order, validation gates and what is deliberately excluded.
- [docs/QUICKSTART.md](docs/QUICKSTART.md) — try Escrow in 15 minutes on fake data: danger bench, safe update, denied destruction, exact-action approval.
- [docs/VALIDATION.md](docs/VALIDATION.md) — Phase 4 pilot offer, outreach messages, demo script and validation exit gate.
- [docs/PHASE_1_PLAN.md](docs/PHASE_1_PLAN.md) — detailed implementation plan for schemas, canonical encoding, signing, offline verification and negative tests.
- [docs/RIZZBASE_INTEGRATION.md](docs/RIZZBASE_INTEGRATION.md) — public Rizzbase codebase findings, Go stack alignment and integration boundary.
- [docs/decisions/](docs/decisions/README.md) — decision records for core language, encoding, cryptography, PostgreSQL-first scope and the proposed Rizzbase integration boundary.
- [schemas/](schemas/intent.schema.json) — machine-readable JSON schemas for intent, simulation, policy-decision, approval, authority-consumption and receipt records.
- [SECURITY.md](SECURITY.md) — how to report vulnerabilities and the project’s security rules.
- [CONTRIBUTING.md](CONTRIBUTING.md) — branch, pull-request, documentation and testing expectations.

## Proof before platform

The first milestone is not a dashboard or a hosted service. It is a public danger bench with ten fake-production tasks, run with and without Escrow, publishing prevented damage, false blocks, approval time and rollback success.

If Escrow cannot prevent the destructive cases while letting a safe narrow update pass cleanly, that must be fixed before building anything else.

## Development

Requires Go 1.26, matching the Rizzbase engine line.

```bash
gofmt -l .
go vet ./...
go test ./...
```

The offline verifier checks a JSON bundle projection by re-canonicalising every record to CBOR before hash and signature verification:

```bash
go run ./cmd/escrow-verify -bundle bundle.json \
  -approver-key <base64-ed25519-public-key> \
  -receipt-key <base64-ed25519-public-key>
```

Run the danger bench (fake data only; model results until the PostgreSQL flow lands):

```bash
go run ./cmd/danger-bench
go run ./cmd/danger-bench -format json
```

Disposable PostgreSQL for real-database bench runs:

```bash
docker compose -f bench/docker-compose.yml up -d
ESCROW_TEST_PG_DSN=postgres://escrow:escrow@localhost:55432/fake_production go test ./...
```

Submit one action through the PostgreSQL gate (fake data only until key custody lands):

```bash
ESCROW_PG_DSN=postgres://escrow:escrow@localhost:55432/fake_production \
  go run ./cmd/escrow \
  -sql "UPDATE fake_customers SET status = 'active' WHERE id = 1" \
  -goal "activate one fake customer" -max-rows 1
```

## Contributing

Contributions are welcome, especially around the specification, threat model, danger bench and PostgreSQL simulation. Please read [CONTRIBUTING.md](CONTRIBUTING.md) first. Security-sensitive changes need tests, a threat-model update and explicit review.

## Licence

Apache-2.0. See [LICENSE](LICENSE).
