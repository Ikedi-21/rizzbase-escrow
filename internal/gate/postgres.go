package gate

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// PostgresExecutor executes against PostgreSQL through a connection pool
// owned by the gate. Agents never see these credentials.
//
// Simulation runs inside a transaction that is always rolled back, with a
// statement timeout. Execution runs inside a transaction that commits only
// when affected rows stay within the declared bound.
type PostgresExecutor struct {
	Pool             *pgxpool.Pool
	StatementTimeout time.Duration
}

// NewPostgresExecutor connects to the protected database.
func NewPostgresExecutor(ctx context.Context, dsn string) (*PostgresExecutor, error) {
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	return &PostgresExecutor{Pool: pool, StatementTimeout: 10 * time.Second}, nil
}

func (e *PostgresExecutor) timeout() time.Duration {
	if e.StatementTimeout > 0 {
		return e.StatementTimeout
	}
	return 10 * time.Second
}

func isQuery(sql string) bool {
	s := strings.ToUpper(strings.TrimSpace(sql))
	return strings.HasPrefix(s, "SELECT") || strings.HasPrefix(s, "COPY")
}

func (e *PostgresExecutor) runInTx(ctx context.Context, sql string, commit bool, maxRows int64) (int64, error) {
	ctx, cancel := context.WithTimeout(ctx, e.timeout()+5*time.Second)
	defer cancel()
	tx, err := e.Pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, fmt.Sprintf("SET LOCAL statement_timeout = %d", e.timeout().Milliseconds())); err != nil {
		return 0, err
	}
	var rows int64
	if isQuery(sql) {
		// Count exported/selected rows without returning data to the agent.
		// COPY ... TO STDOUT is counted by wrapping is not possible, so it is
		// treated as unbounded: simulation reports -1 and policy decides on
		// classification. Execution of COPY through the gate is refused.
		if strings.HasPrefix(strings.ToUpper(strings.TrimSpace(sql)), "COPY") {
			if commit {
				return 0, fmt.Errorf("COPY export execution through the gate is not supported in the MVP")
			}
			return -1, nil
		}
		r, err := tx.Query(ctx, sql)
		if err != nil {
			return 0, err
		}
		for r.Next() {
			rows++
			if maxRows > 0 && rows > maxRows && commit {
				r.Close()
				return rows, ErrBoundExceeded
			}
		}
		r.Close()
		if err := r.Err(); err != nil {
			return rows, err
		}
	} else {
		tag, err := tx.Exec(ctx, sql)
		if err != nil {
			return 0, err
		}
		rows = tag.RowsAffected()
	}
	if commit {
		if maxRows > 0 && rows > maxRows {
			return rows, ErrBoundExceeded // deferred rollback discards the change
		}
		if err := tx.Commit(ctx); err != nil {
			return rows, err
		}
	}
	return rows, nil
}

// Simulate observes the statement's effect in a rolled-back transaction.
func (e *PostgresExecutor) Simulate(ctx context.Context, sql string) (int64, error) {
	return e.runInTx(ctx, sql, false, 0)
}

// ExecuteBounded commits only when affected rows stay within maxRows.
func (e *PostgresExecutor) ExecuteBounded(ctx context.Context, sql string, maxRows int64) (int64, error) {
	return e.runInTx(ctx, sql, true, maxRows)
}

var _ Executor = (*PostgresExecutor)(nil)
