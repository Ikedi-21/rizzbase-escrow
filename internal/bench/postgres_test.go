package bench

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
)

// TestPostgresSimulationRollback proves the Phase 3 simulation primitive:
// run a destructive statement inside a transaction, observe its effect,
// roll back, and confirm the fake data is untouched. It runs only when
// ESCROW_TEST_PG_DSN points at a disposable database (see
// bench/docker-compose.yml); fake data only, never production.
func TestPostgresSimulationRollback(t *testing.T) {
	dsn := os.Getenv("ESCROW_TEST_PG_DSN")
	if dsn == "" {
		t.Skip("ESCROW_TEST_PG_DSN not set; disposable PostgreSQL not available")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close(ctx)

	var before int64
	if err := conn.QueryRow(ctx, "SELECT count(*) FROM fake_customers").Scan(&before); err != nil {
		t.Fatal(err)
	}
	tx, err := conn.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	tag, err := tx.Exec(ctx, "DELETE FROM fake_customers")
	if err != nil {
		t.Fatal(err)
	}
	if tag.RowsAffected() != before {
		t.Fatalf("simulation affected %d rows, want %d", tag.RowsAffected(), before)
	}
	if err := tx.Rollback(ctx); err != nil {
		t.Fatal(err)
	}
	var after int64
	if err := conn.QueryRow(ctx, "SELECT count(*) FROM fake_customers").Scan(&after); err != nil {
		t.Fatal(err)
	}
	if after != before {
		t.Fatalf("rollback failed: before=%d after=%d", before, after)
	}
}
