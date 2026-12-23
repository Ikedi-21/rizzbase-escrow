# Contributing

Thank you for helping build Rizzbase Escrow. This project values detailed documentation, explicit threat modelling and reproducible proof over broad claims.

## Workflow

1. Create a branch for your change. Do not push directly to `main`.
2. Keep each pull request focused on one outcome.
3. Document what changed, why it changed, how it was tested and what remains uncertain.
4. Update the relevant product, architecture, specification, threat-model or roadmap document when behaviour or trust boundaries change.
5. Wait for review and merge through a pull request.

Suggested branch names:

- `docs/<topic>`
- `feat/<topic>`
- `fix/<topic>`
- `test/<topic>`
- `chore/<topic>`

## Pull-request expectations

Every pull request should include:

- summary of the change;
- problem or decision it addresses;
- files or components affected;
- security and privacy impact;
- tests or manual verification performed;
- documentation updated;
- known limitations and follow-up work;
- screenshots or sample output where they help review, using fake data only.

Security-sensitive changes must also state:

- which trust boundary changes;
- which abuse case is prevented or introduced;
- how replay, expiry, wrong-environment and tamper cases are handled;
- whether receipts, logs or exports could leak sensitive data.

## Documentation standard

Documentation is part of the product. Prefer:

- precise definitions over slogans;
- explicit non-goals and residual risk;
- reproducible examples with fake data;
- decision records for irreversible or security-critical choices;
- honest status labels such as draft, proposed, implemented or verified.

Do not claim production protection, audit status, benchmark results or compatibility that has not been tested.

## Testing standard

Changes should include tests proportional to risk. Security-critical logic needs negative tests as well as success cases, including:

- denied policy;
- expired approval;
- replayed authority;
- wrong target environment;
- tampered intent, simulation, policy, approval and receipt;
- simulation timeout or inconclusive result;
- rollback failure and unknown execution outcome.

## Secrets and data

Never commit secrets, private keys, tokens, real customer records or production exports. Use fake data in fixtures, screenshots, benchmarks and issues.

## Licence

By contributing, you agree that your contribution is licensed under Apache-2.0, the licence used by this project.
