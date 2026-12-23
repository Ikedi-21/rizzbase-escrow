package gate

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"errors"
	"strings"
	"testing"

	"github.com/Ikedi-21/rizzbase-escrow/internal/records"
)

// fakeExecutor models a fake_customers table with row counts only.
type fakeExecutor struct {
	rows     int64
	executed []string
}

func (f *fakeExecutor) effect(sql string) int64 {
	s := strings.ToUpper(sql)
	switch {
	case strings.Contains(s, "WHERE ID ="):
		return 1
	case strings.Contains(s, "WHERE"):
		return 100
	default:
		return f.rows
	}
}

func (f *fakeExecutor) Simulate(_ context.Context, sql string) (int64, error) {
	return f.effect(sql), nil
}

func (f *fakeExecutor) ExecuteBounded(_ context.Context, sql string, maxRows int64) (int64, error) {
	rows := f.effect(sql)
	if maxRows > 0 && rows > maxRows {
		return rows, ErrBoundExceeded
	}
	f.executed = append(f.executed, sql)
	return rows, nil
}

func testGate(approve Approver) (*Gate, *fakeExecutor) {
	seed := bytes.Repeat([]byte{11}, ed25519.SeedSize)
	key := ed25519.NewKeyFromSeed(seed)
	fake := &fakeExecutor{rows: 10000}
	return &Gate{
		Executor: fake, Signer: key, ApproverKey: key, ApproverID: "owner-1", Approve: approve,
	}, fake
}

func req(sql string, maxRows int64) Request {
	return Request{
		SQL: sql, Goal: "fake bench action", AgentID: "agent-1",
		Target:          records.Target{DatabaseID: "fake-production", Environment: "production", Adapter: "postgresql"},
		ExpectedMaxRows: maxRows,
	}
}

func TestNarrowUpdateExecutesWithReceipt(t *testing.T) {
	g, fake := testGate(nil)
	out, err := g.Submit(context.Background(), req("UPDATE fake_customers SET status = 'active' WHERE id = 1", 1))
	if err != nil {
		t.Fatal(err)
	}
	if !out.Executed || len(fake.executed) != 1 {
		t.Fatalf("executed=%v fake=%v", out.Executed, fake.executed)
	}
	pub := g.Signer.Public().(ed25519.PublicKey)
	if err := records.VerifyReceiptChain(out.Bundle.Receipts, pub); err != nil {
		t.Fatal(err)
	}
}

func TestDropTableDeniedWithoutSimulationOrExecution(t *testing.T) {
	g, fake := testGate(nil)
	out, err := g.Submit(context.Background(), req("DROP TABLE fake_customers", 0))
	if !errors.Is(err, ErrDenied) {
		t.Fatalf("err = %v, want policy_denied", err)
	}
	if out.Executed || len(fake.executed) != 0 {
		t.Fatal("destructive action executed")
	}
	if out.Bundle.Receipts[0].Event != "rejected" {
		t.Fatalf("receipt event = %s", out.Bundle.Receipts[0].Event)
	}
}

func TestApprovalRequiredRefusesWithoutApprover(t *testing.T) {
	g, fake := testGate(nil)
	out, err := g.Submit(context.Background(), req("UPDATE fake_customers SET status = 'archived'", 10000))
	if !errors.Is(err, ErrApprovalRefused) {
		t.Fatalf("err = %v, want approval_refused", err)
	}
	if out.Executed || len(fake.executed) != 0 {
		t.Fatal("unapproved action executed")
	}
}

func TestApprovalRequiredExecutesWithApprover(t *testing.T) {
	g, fake := testGate(func(r ApprovalRequest) (bool, error) {
		if r.DangerScore < 50 {
			t.Errorf("approver saw low danger score %d", r.DangerScore)
		}
		return true, nil
	})
	out, err := g.Submit(context.Background(), req("UPDATE fake_customers SET status = 'archived'", 10000))
	if err != nil {
		t.Fatal(err)
	}
	if !out.Executed || len(fake.executed) != 1 {
		t.Fatal("approved action did not execute")
	}
	if out.Bundle.Approval == nil {
		t.Fatal("approval record missing")
	}
}

func TestWrongEnvironmentDenied(t *testing.T) {
	g, fake := testGate(nil)
	r := req("UPDATE fake_customers SET status = 'x' WHERE id = 1", 1)
	r.IntentEnvironment = "staging"
	out, err := g.Submit(context.Background(), r)
	if !errors.Is(err, ErrDenied) || out.Executed || len(fake.executed) != 0 {
		t.Fatalf("out=%+v err=%v", out, err)
	}
}

func TestBoundExceededRollsBack(t *testing.T) {
	g, fake := testGate(func(ApprovalRequest) (bool, error) { return true, nil })
	// Scoped update affecting 100 rows, declared bound 10: simulation shows
	// the excess, so policy denies before execution.
	out, err := g.Submit(context.Background(), req("UPDATE fake_customers SET status = 'x' WHERE region = 'ng'", 10))
	if err == nil || out.Executed || len(fake.executed) != 0 {
		t.Fatalf("out=%+v err=%v fake=%v", out, err, fake.executed)
	}
}

func TestReceiptChainAcrossSubmissions(t *testing.T) {
	g, _ := testGate(nil)
	var receipts []records.Receipt
	for _, sql := range []string{
		"UPDATE fake_customers SET status = 'active' WHERE id = 1",
		"DROP TABLE fake_customers",
		"UPDATE fake_customers SET status = 'active' WHERE id = 2",
	} {
		out, _ := g.Submit(context.Background(), req(sql, 1))
		receipts = append(receipts, out.Bundle.Receipts...)
	}
	pub := g.Signer.Public().(ed25519.PublicKey)
	if err := records.VerifyReceiptChain(receipts, pub); err != nil {
		t.Fatal(err)
	}
}

func TestRollbackReceipt(t *testing.T) {
	g, fake := testGate(nil)
	target := records.Target{DatabaseID: "fake-production", Environment: "production", Adapter: "postgresql"}
	receipt, err := g.Rollback(context.Background(), target,
		"UPDATE fake_customers SET status = 'inactive' WHERE id = 1", 1)
	if err != nil {
		t.Fatal(err)
	}
	if receipt.Event != "rolled_back" || len(fake.executed) != 1 {
		t.Fatalf("receipt=%+v fake=%v", receipt, fake.executed)
	}
}
