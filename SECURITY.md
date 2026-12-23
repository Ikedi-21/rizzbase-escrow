# Security policy

Rizzbase Escrow is security software. Vulnerabilities, bypasses and unsafe defaults are treated as product defects, not public-relations problems.

## Current status

The project is in early design and foundation stage. It must not be relied on to protect a production database until a tested release is published and independently reviewed.

## Reporting a vulnerability

Please do not open a public issue for a vulnerability that could expose credentials, bypass approval, tamper with receipts or damage a database.

Use GitHub private vulnerability reporting for this repository if available. Include:

- affected version or commit;
- component and trust boundary involved;
- reproduction steps using fake data only;
- expected and actual behaviour;
- impact and any known workaround;
- whether the issue is already public.

Do not include real credentials, customer records or production data in a report.

## Security rules for contributors

- Never commit secrets, private keys, tokens or real customer data.
- Use established cryptographic libraries. Do not invent primitives or protocols without review.
- Default to deny when policy, simulation or approval state is uncertain.
- Bind approval and scoped authority to exact action, target, policy, simulation and expiry.
- Keep receipts and logs free of credentials and unnecessary personal data.
- Treat agent input, SQL, database contents and dependency output as untrusted.
- Add tests for bypass, replay, expiry, wrong-environment and tamper cases.
- Update `docs/THREAT_MODEL.md` when a change alters assets, actors, trust boundaries or residual risk.
- Publish failures and limitations honestly, including false blocks and rollback failures.

## Supported versions

No supported production version exists yet. Security fixes will be described here once releases begin.
