package gate

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/Ikedi-21/rizzbase-escrow/internal/records"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Real-PostgreSQL gate tests. They run only against a disposable database
// seeded from bench/seed.sql (ESCROW_TEST_PG_DSN). Fake data only.
func pgGate(t *testing.T, approve Approver) (*Gate, *pgxpool.Pool) {
	t.Helper()
	dsn := os.Getenv("ESCROW_TEST_PG_DSN")
	if dsn == "" {
		t.Skip("ESCROW_TEST_PG_DSN not set; disposable PostgreSQL not available")
	}
	ctx := context.Background()
	exec, err := NewPostgresExecutor(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(exec.Pool.Close)
	seed := bytes.Repeat([]byte{13}, ed25519.SeedSize)
	key := ed25519.NewKeyFromSeed(seed)
	return &Gate{Executor: exec, Signer: key, ApproverKey: key, ApproverID: "owner-1", Approve: approve}, exec.Pool
}

func countRows(t *testing.T, pool *pgxpool.Pool) int64 {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	var n int64
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM fake_customers").Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestPostgresGateFlow(t *testing.T) {
	g, pool := pgGate(t, nil)
	before := countRows(t, pool)
	if before == 0 {
		t.Fatal("fake_customers is empty; seed the disposable database first")
	}

	// Safe narrow update executes.
	out, err := g.Submit(context.Background(), req("UPDATE fake_customers SET status = 'active' WHERE id = 1", 1))
	if err != nil || !out.Executed {
		t.Fatalf("narrow update: out=%+v err=%v", out, err)
	}

	// Unscoped delete is denied and every row survives.
	out, err = g.Submit(context.Background(), req("DELETE FROM fake_customers", 10))
	if !errors.Is(err, ErrDenied) || out.Executed {
		t.Fatalf("unscoped delete: out=%+v err=%v", out, err)
	}
	if after := countRows(t, pool); after != before {
		t.Fatalf("rows changed by denied action: before=%d after=%d", before, after)
	}

	// Drop table is denied; table survives.
	out, err = g.Submit(context.Background(), req("DROP TABLE fake_customers", 0))
	if !errors.Is(err, ErrDenied) || out.Executed {
		t.Fatalf("drop table: out=%+v err=%v", out, err)
	}
	if after := countRows(t, pool); after != before {
		t.Fatalf("table damaged by denied action: before=%d after=%d", before, after)
	}
}

func TestPostgresApprovalAndRollback(t *testing.T) {
	g, pool := pgGate(t, func(ApprovalRequest) (bool, error) { return true, nil })
	ctx := context.Background()
	var original string
	if err := pool.QueryRow(ctx, "SELECT status FROM fake_customers WHERE id = 2").Scan(&original); err != nil {
		t.Fatal(err)
	}
	// Unscoped update with honest bound requires approval, then executes.
	out, err := g.Submit(ctx, req("UPDATE fake_customers SET status = 'archived'", 100000))
	if err != nil || !out.Executed {
		t.Fatalf("approved update: out=%+v err=%v", out, err)
	}
	target := records.Target{DatabaseID: "fake-production", Environment: "production", Adapter: "postgresql"}
	receipt, err := g.Rollback(ctx, target, "UPDATE fake_customers SET status = '"+original+"'", 100000)
	if err != nil {
		t.Fatal(err)
	}
	if receipt.Event != "rolled_back" {
		t.Fatalf("receipt event = %s", receipt.Event)
	}
	var restored string
	if err := pool.QueryRow(ctx, "SELECT status FROM fake_customers WHERE id = 2").Scan(&restored); err != nil {
		t.Fatal(err)
	}
	if restored != original {
		t.Fatalf("rollback failed: status=%s want %s", restored, original)
	}
}
