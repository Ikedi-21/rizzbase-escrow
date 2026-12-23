// Command escrow submits one SQL action through the Rizzbase Escrow gate.
//
// Usage:
//
//	ESCROW_PG_DSN=postgres://... escrow -sql "UPDATE t SET x=1 WHERE id=1" -goal "fix one row" -max-rows 1
//
// The gate simulates in a rolled-back transaction, scores danger, applies
// deny-by-default policy, asks for exact-action approval on the terminal
// when required, executes within the declared row bound and prints the
// signed record bundle as JSON. Exit code 0 means the action executed;
// 3 means policy denied or approval was refused.
//
// Keys are ephemeral per invocation in this MVP and printed to stderr;
// production key custody (OS keychain, hardware keys) is future work.
package main

import (
	"bufio"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/Ikedi-21/rizzbase-escrow/internal/gate"
	"github.com/Ikedi-21/rizzbase-escrow/internal/records"
)

func main() {
	sql := flag.String("sql", "", "SQL statement to submit through the gate")
	goal := flag.String("goal", "", "human-readable purpose")
	agent := flag.String("agent", "local-agent", "agent identity")
	env := flag.String("env", "production", "target environment: development, staging or production")
	intentEnv := flag.String("intent-env", "", "environment the agent claims to target (default: -env)")
	database := flag.String("database", "fake-production", "target database identity label")
	maxRows := flag.Int64("max-rows", 0, "declared maximum affected rows")
	irreversible := flag.Bool("irreversible", false, "action cannot be reversed")
	dsn := flag.String("dsn", os.Getenv("ESCROW_PG_DSN"), "PostgreSQL DSN (or ESCROW_PG_DSN)")
	flag.Parse()

	if *sql == "" || *goal == "" {
		fmt.Fprintln(os.Stderr, "-sql and -goal are required")
		os.Exit(2)
	}
	if *dsn == "" {
		fmt.Fprintln(os.Stderr, "ESCROW_PG_DSN or -dsn is required")
		os.Exit(2)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	executor, err := gate.NewPostgresExecutor(ctx, *dsn)
	if err != nil {
		fmt.Fprintln(os.Stderr, "connect:", err)
		os.Exit(1)
	}
	defer executor.Pool.Close()

	_, signer, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Fprintf(os.Stderr, "ephemeral signer public key: %s\n",
		base64.StdEncoding.EncodeToString(signer.Public().(ed25519.PublicKey)))

	reader := bufio.NewReader(os.Stdin)
	g := &gate.Gate{
		Executor: executor, Signer: signer, ApproverKey: signer, ApproverID: "local-owner",
		Approve: func(req gate.ApprovalRequest) (bool, error) {
			fmt.Fprintf(os.Stderr, "\nAPPROVAL REQUIRED\nGoal: %s\nTarget: %s (%s)\nSQL: %s\nDanger: %d %v (%s)\nEstimated rows: %d\nType APPROVE to execute this exact action: ",
				req.Goal, req.Target.DatabaseID, req.Target.Environment, req.SQL,
				req.DangerScore, req.DangerReasons, req.Classification, req.EstimatedRows)
			line, err := reader.ReadString('\n')
			if err != nil {
				return false, err
			}
			return strings.TrimSpace(line) == "APPROVE", nil
		},
	}
	outcome, err := g.Submit(ctx, gate.Request{
		SQL: *sql, Goal: *goal, AgentID: *agent,
		Target:            records.Target{DatabaseID: *database, Environment: *env, Adapter: "postgresql"},
		IntentEnvironment: *intentEnv, ExpectedMaxRows: *maxRows, Irreversible: *irreversible,
	})
	data, marshalErr := json.MarshalIndent(outcome.Bundle, "", "  ")
	if marshalErr == nil && len(outcome.Bundle.Receipts) > 0 {
		os.Stdout.Write(append(data, '\n'))
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "gate:", err)
		if errors.Is(err, gate.ErrDenied) || errors.Is(err, gate.ErrApprovalRefused) {
			os.Exit(3)
		}
		os.Exit(1)
	}
	fmt.Fprintf(os.Stderr, "executed: %d row(s) affected, decision=%s\n", outcome.Rows, outcome.Decision)
}
