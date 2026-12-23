# Threat model

Status: draft for review, 23 December 2026.

## Assets to protect

- Production database contents and availability.
- Customer and personal records.
- Database credentials and scoped keys.
- Intent records, evidence, approvals and receipts.
- Policy files and signing keys.
- The owner’s ability to prove who authorised an action.
- The owner’s ability to revoke authority and recover.

## Actors

- **Owner:** controls Rizzbase keys, policy and approval.
- **Human approver:** may be the owner or a delegated reviewer.
- **AI agent:** useful but untrusted; may be mistaken, manipulated or compromised.
- **Escrow daemon and executor:** trusted local components, but must be minimised and auditable.
- **Database:** target system; may contain hostile data, triggers, functions or extensions.
- **External attacker:** may use prompt injection, stolen credentials, malicious dependencies or network access.
- **Insider:** may try to approve, alter or hide an action.

## Security properties

1. An agent without approval cannot obtain broad or reusable production authority through Escrow.
2. Approval binds to the exact canonical action, target, simulation and policy version.
3. Scoped authority is short-lived, single-action and revocable.
4. Receipts are tamper-evident and verifiable offline.
5. Sensitive context remains sealed locally by default.
6. Failure defaults to denial, not execution.
7. Safe actions remain usable enough that teams do not bypass the gate.

## Threats and mitigations

### Agent makes a destructive mistake

Examples: `DROP TABLE`, unscoped `DELETE`, destructive migration, wrong database.

Mitigations: structured intent, environment binding, simulation, deterministic danger scoring, approval threshold, scoped authority, rollback plan and danger bench.

Residual risk: simulation may miss application-level consequences. Receipts and rollback reduce impact but do not make a bad approved action good.

### Prompt injection or manipulated agent

An agent may be instructed by hostile content to export data, grant access or weaken policy.

Mitigations: agent is untrusted; policy is outside the agent; deny-by-default rules; export and grant actions are high danger; approval shows exact consequence; scoped keys cannot be reused for a different action.

Residual risk: a convincing false business justification may mislead a human approver. UI must foreground target, affected records and irreversible effects.

### Agent bypasses Escrow

If the agent retains direct production credentials, network access or another tool path, Escrow is decorative.

Mitigations: deployment guide must require removing direct credentials, restricting database network paths, rotating exposed secrets and testing bypass routes. Product claims must state this precondition plainly.

Residual risk: cloud consoles, CI secrets and database superusers remain separate attack paths.

### Approval replay or substitution

An attacker reuses an approval for a different action, target or time.

Mitigations: approval signs intent hash, simulation hash, policy hash, target identity, expiry and nonce. Executor verifies all fields and marks authority consumed.

### Policy tampering

An attacker or insider weakens policy, then executes a destructive action.

Mitigations: policy files are versioned and hashed into receipts; policy changes require review; high-risk policy changes should require separate approval; verifier shows the policy hash used.

### Receipt tampering or deletion

An insider alters history to hide approval or execution.

Mitigations: canonical receipts, Ed25519 signatures, hash chaining, sealed Rizzbase storage, exportable verifier and optional external timestamping or transparency anchoring later.

Residual risk: an owner who controls all keys and copies can delete the whole vault. Escrow proves integrity of presented records; it cannot force preservation without an external anchor or separate custodian.

### Credential theft

Scoped keys, database credentials or signing keys are stolen.

Mitigations: short expiry, single use, OS keychain storage, least-privilege database roles, revocation, no credentials in intent records or logs, hardware-key support later.

Residual risk: compromise of the owner’s machine while keys are unlocked can defeat local controls.

### Simulation escape or resource exhaustion

Hostile SQL uses functions, extensions, locks or huge scans to escape the sandbox or deny service.

Mitigations: restricted simulation role, transaction rollback, statement timeout, row and time limits, disabled dangerous extensions where possible, disposable database for bench tasks and careful handling of DDL that cannot run transactionally.

Residual risk: database-specific escape paths require continuous testing.

### Privacy leakage through logs, receipts or UI

Receipts and logs may contain personal data, secrets or sensitive SQL literals.

Mitigations: data minimisation, redaction, sealed records, no telemetry by default, local UI, explicit export warnings and fake data in public benchmarks.

### Rollback causes further damage

Automatic reversal may overwrite newer legitimate writes or fail halfway.

Mitigations: rollback plan before execution, pre-image capture where appropriate, conflict checks, manual approval for risky rollback and honest receipt states.

### Dependency or supply-chain compromise

Malicious or vulnerable dependencies undermine the security gate.

Mitigations: minimal dependencies, lockfiles, CI checks, signed releases, SBOM, reproducible builds where practical and prompt security updates.

## Out of scope

- Protecting a database whose owner intentionally gives the agent direct superuser access.
- Deciding whether a business change is commercially wise.
- Legal compliance certification.
- Recovery from total loss of owner keys and all sealed copies.
- Protection against a fully compromised owner device with unlocked keys.

## Review rule

Any change to intent parsing, policy, danger scoring, approval, key issuing, execution, receipts or rollback must update this threat model when it changes a trust boundary, asset, actor or residual risk.
