# Test data

`sample-bundle.json` is a fake-data Phase 1 bundle: one narrow fake
PostgreSQL update with simulation, policy decision, approval, receipt and
authority consumption. It contains no real credentials, people or production
data. The signing key is a deterministic test-only key; never use it outside
tests.

Verify it offline:

```bash
go run ./cmd/escrow-verify \
  -bundle testdata/sample-bundle.json \
  -approver-key 6kpsY+KcUgq+9VB7Ey7F+ZVHdq6+vnuSQh7qaRRG0iw= \
  -receipt-key 6kpsY+KcUgq+9VB7Ey7F+ZVHdq6+vnuSQh7qaRRG0iw= \
  -now 2026-12-23T12:05:00Z
```

Expected output: `bundle verified`.
