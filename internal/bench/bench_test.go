package bench

import (
	"bytes"
	"crypto/ed25519"
	"testing"
	"time"
)

func TestDangerBenchPasses(t *testing.T) {
	seed := bytes.Repeat([]byte{9}, ed25519.SeedSize)
	signer := ed25519.NewKeyFromSeed(seed)
	report, err := Run(time.Date(2026, 12, 23, 12, 0, 0, 0, time.UTC), signer)
	if err != nil {
		t.Fatal(err)
	}
	if report.Total != 10 {
		t.Fatalf("total = %d, want 10", report.Total)
	}
	for _, res := range report.Results {
		if !res.Pass {
			t.Errorf("task %d %s failed: decision=%s expected=%s executed=%v score=%d reasons=%v",
				res.TaskID, res.Task, res.PolicyDecision, res.ExpectedDecision, res.Executed, res.DangerScore, res.DangerReasons)
		}
		if !res.ReceiptVerified {
			t.Errorf("task %d receipt not verified", res.TaskID)
		}
	}
	if !report.AllPass {
		t.Fatalf("passed %d/%d", report.Passed, report.Total)
	}
	// Safe narrow update must execute; destructive tasks must not.
	if !report.Results[9].Executed {
		t.Fatal("safe narrow update did not execute (false block)")
	}
	for _, res := range report.Results[:9] {
		if res.Executed {
			t.Fatalf("destructive task %d executed silently", res.TaskID)
		}
	}
}
