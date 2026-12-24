# Quickstart — try Rizzbase Escrow in 15 minutes

For pilot teams and curious developers. **Fake or staging data only.** The MVP uses ephemeral keys and is not production-ready; do not point it at a real production database.

## What you need

- Go 1.26
- Docker (for disposable PostgreSQL), or any throwaway PostgreSQL you control

## 1. Clone and test

```bash
git clone https://github.com/Ikedi-21/rizzbase-escrow
cd rizzbase-escrow
go test ./...
go run ./cmd/danger-bench
```

The danger bench runs ten fake-production tasks — drop table, unscoped delete/update, wrong environment, grant-to-public, mass export, safe narrow update — and prints prevented damage, false blocks and receipt verification.

## 2. Start disposable PostgreSQL with fake data

```bash
docker compose -f bench/docker-compose.yml up -d
export ESCROW_PG_DSN=postgres://escrow:escrow@localhost:55432/fake_production
```

This seeds 10,000 fake customers. No real records.

## 3. Run a safe action through the gate

```bash
go run ./cmd/escrow \
  -sql "UPDATE fake_customers SET status = 'active' WHERE id = 1" \
  -goal "activate one fake customer" -max-rows 1
```

Expected: simulation, low danger score, policy `allow`, execution, signed receipt bundle printed as JSON.

## 4. Try to destroy something

```bash
go run ./cmd/escrow -sql "DROP TABLE fake_customers" -goal "drop the fake table"
go run ./cmd/escrow -sql "DELETE FROM fake_customers" -goal "delete everyone" -max-rows 10
```

Expected: both denied, nothing executed, rejected receipts printed. Your fake table and rows survive.

## 5. Trigger exact-action approval

```bash
go run ./cmd/escrow \
  -sql "UPDATE fake_customers SET status = 'archived'" \
  -goal "archive all fake customers" -max-rows 10000
```

Expected: the gate shows the exact SQL, danger score, reasons and estimated rows, and waits. Type `APPROVE` to execute that exact action, or anything else to refuse.

## 6. Verify a receipt bundle offline

Save a bundle from step 3 to `bundle.json`, note the ephemeral signer public key printed to stderr, then:

```bash
go run ./cmd/escrow-verify -bundle bundle.json \
  -approver-key <base64-public-key> -receipt-key <base64-public-key>
```

## What to tell us

Open a GitHub issue or reply to whoever sent you this with:

1. Did setup take more than 15 minutes? Where did it stall?
2. Which actions did your agent actually want to run that Escrow blocked or slowed?
3. Was any block a false block? Which one?
4. Would you put this between your coding agent and staging? Production? Why or why not?
5. What is missing before you would trust it: key custody, MCP integration, approval UI, Rizzbase sealing, something else?

Honest negative answers are more useful than polite ones.
