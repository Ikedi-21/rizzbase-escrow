package records

import (
	"bytes"
	"crypto/ed25519"
	"errors"
	"strings"
	"testing"
	"time"
)

var testNow = time.Date(2026, 12, 23, 12, 0, 0, 0, time.UTC)

func testKeys() (ed25519.PublicKey, ed25519.PrivateKey) {
	seed := bytes.Repeat([]byte{7}, ed25519.SeedSize)
	priv := ed25519.NewKeyFromSeed(seed)
	return priv.Public().(ed25519.PublicKey), priv
}

func sampleBundle(t *testing.T) (Bundle, ed25519.PublicKey, ed25519.PrivateKey) {
	t.Helper()
	pub, priv := testKeys()
	target := Target{DatabaseID: "fake-prod-1", Environment: "production", Adapter: "postgresql"}
	intent := Intent{
		Version: SpecVersion, Encoding: Encoding, HashAlg: HashAlgorithm,
		IntentID: "intent-0001", CreatedAt: testNow,
		Agent:  Agent{ID: "agent-1", Tool: "fake-coding-agent", Version: "0.0.0"},
		Goal:   "Update one fake customer row",
		Target: target,
		Action: Action{
			Class:       "sql.update",
			PayloadHash: HashBytes("sql", []byte("UPDATE fake_customers SET status='active' WHERE id=1")),
			Summary:     "Narrow update of one row",
		},
		ExpectedEffect: ExpectedEffect{Objects: []string{"fake_customers"}, MaxRows: 1},
		RollbackPlan:   RollbackPlan{Strategy: "restore prior row value from snapshot"},
		Expiry:         testNow.Add(time.Hour),
		Nonce:          "intent-nonce-0000000001",
	}
	ih, err := Hash("intent", intent)
	if err != nil {
		t.Fatal(err)
	}
	sim := Simulation{
		Version: SpecVersion, Encoding: Encoding, HashAlg: HashAlgorithm,
		SimulationID: "sim-0001", IntentHash: ih, Target: target,
		Simulator: "escrow-sim/0.1", Status: "completed", Classification: "narrow_update",
		AffectedObjects: []string{"fake_customers"}, EstimatedRows: 1,
		DangerScore: 10, DangerReasons: []string{"production_target"},
		StartedAt: testNow, FinishedAt: testNow.Add(time.Second),
	}
	sh, err := Hash("simulation", sim)
	if err != nil {
		t.Fatal(err)
	}
	policy := PolicyDecision{
		Version: SpecVersion, Encoding: Encoding, HashAlg: HashAlgorithm,
		DecisionID: "decision-0001", IntentHash: ih, SimulationHash: sh,
		PolicyHash: HashBytes("policy-bundle", []byte("fake policy bundle v1")),
		Principal:  "agent-1", Decision: "approval_required",
		MatchedRules:  []string{"production_requires_approval"},
		EngineVersion: "escrow-policy/0.1", EvaluatedAt: testNow,
	}
	ph, err := Hash("policy", policy)
	if err != nil {
		t.Fatal(err)
	}
	approval := Approval{
		Version: SpecVersion, Encoding: Encoding, HashAlg: HashAlgorithm, SigAlg: SignatureAlgorithm,
		ApprovalID: "approval-0001", IntentHash: ih, SimulationHash: sh, PolicyHash: ph,
		Target: target, ApproverID: "owner-1", PublicKeyID: PublicKeyID(pub),
		Scope: "single_action", ApprovedAt: testNow, Expiry: testNow.Add(10 * time.Minute),
		Nonce: "approval-nonce-00000001",
	}
	if err := SignApproval(&approval, priv); err != nil {
		t.Fatal(err)
	}
	ah, err := Hash("approval", approval)
	if err != nil {
		t.Fatal(err)
	}
	receipt := Receipt{
		Version: SpecVersion, Encoding: Encoding, HashAlg: HashAlgorithm, SigAlg: SignatureAlgorithm,
		ReceiptID: "receipt-0001", Sequence: 1,
		IntentHash: ih, SimulationHash: sh, PolicyHash: policy.PolicyHash, ApprovalHash: ah,
		Event: "executed", Target: target,
		EffectSummary: map[string]string{"affected_rows": "1", "objects": "fake_customers"},
		RollbackState: "available", CreatedAt: testNow.Add(time.Minute),
		SignerID: "escrow-local", PublicKeyID: PublicKeyID(pub),
	}
	if err := SignReceipt(&receipt, priv); err != nil {
		t.Fatal(err)
	}
	return Bundle{
		Intent: intent, Simulation: sim, Policy: policy, Approval: &approval,
		Receipts: []Receipt{receipt},
		Consumptions: []AuthorityConsumption{{
			Version: SpecVersion, Encoding: Encoding, HashAlg: HashAlgorithm,
			AuthorityID: "authority-0001", IntentHash: ih, Target: target,
			Nonce: "authority-nonce-0000001", ConsumedAt: testNow.Add(time.Minute),
		}},
	}, pub, priv
}

func TestValidBundleVerifiesOffline(t *testing.T) {
	b, pub, _ := sampleBundle(t)
	if err := VerifyBundle(b, pub, pub, testNow); err != nil {
		t.Fatal(err)
	}
}

func TestGoldenIntentHash(t *testing.T) {
	b, _, _ := sampleBundle(t)
	h, err := Hash("intent", b.Intent)
	if err != nil {
		t.Fatal(err)
	}
	// Golden vector: other implementations must reproduce this hash for the
	// sample intent in sampleBundle. Update only with a spec version change.
	const golden = "83f056cc16fca909eeedfc01b1354a07daae2d976da51f956fa05e7f8a561d99"
	if h != golden {
		t.Fatalf("intent hash = %s, want golden %s", h, golden)
	}
	canonical, err := Canonical(b.Intent)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := DecodeCanonical[Intent](canonical)
	if err != nil {
		t.Fatal(err)
	}
	h2, err := Hash("intent", decoded)
	if err != nil {
		t.Fatal(err)
	}
	if h2 != h {
		t.Fatalf("round-trip hash changed: %s != %s", h2, h)
	}
}

func TestTamperedIntentRejected(t *testing.T) {
	b, pub, _ := sampleBundle(t)
	b.Intent.Goal = "Delete every fake customer row"
	if err := VerifyBundle(b, pub, pub, testNow); !errors.Is(err, ErrHashMismatch) {
		t.Fatalf("err = %v, want hash_mismatch", err)
	}
}

func TestTamperedSimulationRejected(t *testing.T) {
	b, pub, _ := sampleBundle(t)
	b.Simulation.DangerScore = 0
	if err := VerifyBundle(b, pub, pub, testNow); !errors.Is(err, ErrHashMismatch) {
		t.Fatalf("err = %v, want hash_mismatch", err)
	}
}

func TestTamperedPolicyRejected(t *testing.T) {
	b, pub, _ := sampleBundle(t)
	b.Policy.Decision = "allow"
	if err := VerifyBundle(b, pub, pub, testNow); err == nil {
		t.Fatal("tampered policy decision verified")
	}
}

func TestTamperedApprovalRejected(t *testing.T) {
	b, pub, _ := sampleBundle(t)
	b.Approval.Scope = "standing_access"
	if err := VerifyBundle(b, pub, pub, testNow); !errors.Is(err, ErrBadSignature) {
		t.Fatalf("err = %v, want bad_signature", err)
	}
}

func TestTamperedReceiptRejected(t *testing.T) {
	b, pub, _ := sampleBundle(t)
	b.Receipts[0].EffectSummary["affected_rows"] = "100000"
	if err := VerifyBundle(b, pub, pub, testNow); !errors.Is(err, ErrBadSignature) {
		t.Fatalf("err = %v, want bad_signature", err)
	}
}

func TestExpiredApprovalRejected(t *testing.T) {
	b, pub, _ := sampleBundle(t)
	if err := VerifyBundle(b, pub, pub, testNow.Add(11*time.Minute)); !errors.Is(err, ErrExpired) {
		t.Fatalf("err = %v, want expired", err)
	}
}

func TestWrongEnvironmentApprovalRejected(t *testing.T) {
	b, pub, priv := sampleBundle(t)
	b.Approval.Target.Environment = "staging"
	if err := SignApproval(b.Approval, priv); err != nil {
		t.Fatal(err)
	}
	if err := VerifyBundle(b, pub, pub, testNow); !errors.Is(err, ErrWrongEnvironment) {
		t.Fatalf("err = %v, want wrong_environment", err)
	}
}

func TestApprovalNonceReplayRejected(t *testing.T) {
	b, pub, _ := sampleBundle(t)
	seen := map[string]bool{}
	if err := VerifyApproval(*b.Approval, b.Intent, b.Simulation, b.Policy, pub, testNow, seen); err != nil {
		t.Fatal(err)
	}
	if err := VerifyApproval(*b.Approval, b.Intent, b.Simulation, b.Policy, pub, testNow, seen); !errors.Is(err, ErrReplay) {
		t.Fatalf("err = %v, want replay", err)
	}
}

func TestAuthorityReuseRejected(t *testing.T) {
	b, pub, _ := sampleBundle(t)
	b.Consumptions = append(b.Consumptions, b.Consumptions[0])
	if err := VerifyBundle(b, pub, pub, testNow); !errors.Is(err, ErrReplay) {
		t.Fatalf("err = %v, want replay", err)
	}
}

func TestReceiptChainGapRejected(t *testing.T) {
	b, pub, priv := sampleBundle(t)
	second := b.Receipts[0]
	second.ReceiptID = "receipt-0003"
	second.Sequence = 3 // sequence 2 missing
	rh, err := Hash("receipt", b.Receipts[0])
	if err != nil {
		t.Fatal(err)
	}
	second.PreviousReceiptHash = rh
	if err := SignReceipt(&second, priv); err != nil {
		t.Fatal(err)
	}
	b.Receipts = append(b.Receipts, second)
	if err := VerifyBundle(b, pub, pub, testNow); !errors.Is(err, ErrChainGap) {
		t.Fatalf("err = %v, want chain_gap", err)
	}
}

func TestUnknownFieldRejected(t *testing.T) {
	b, _, _ := sampleBundle(t)
	canonical, err := Canonical(map[string]any{"version": SpecVersion, "injected": true})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := DecodeCanonical[Intent](canonical); err == nil {
		t.Fatal("unknown field accepted")
	}
	_ = b
}

func TestOversizedRecordRejected(t *testing.T) {
	b, _, _ := sampleBundle(t)
	b.Intent.Goal = strings.Repeat("x", MaxRecordBytes)
	if _, err := Canonical(b.Intent); !errors.Is(err, ErrOversizedRecord) {
		t.Fatalf("err = %v, want oversized_record", err)
	}
}

func TestSensitiveDataInReceiptRejected(t *testing.T) {
	b, pub, priv := sampleBundle(t)
	b.Receipts[0].EffectSummary["note"] = "password=hunter2"
	if err := SignReceipt(&b.Receipts[0], priv); err != nil {
		t.Fatal(err)
	}
	if err := VerifyBundle(b, pub, pub, testNow); !errors.Is(err, ErrSensitiveData) {
		t.Fatalf("err = %v, want sensitive_data", err)
	}
}

func TestInconclusiveSimulationRejected(t *testing.T) {
	b, pub, _ := sampleBundle(t)
	b.Simulation.Status = "inconclusive"
	// Rebind policy/approval hashes would be needed for a fully consistent
	// bundle; the inconclusive check must fire before approval verification.
	sh, err := Hash("simulation", b.Simulation)
	if err != nil {
		t.Fatal(err)
	}
	b.Policy.SimulationHash = sh
	ph, err := Hash("policy", b.Policy)
	if err != nil {
		t.Fatal(err)
	}
	b.Approval.SimulationHash = sh
	b.Approval.PolicyHash = ph
	_, priv := testKeys()
	if err := SignApproval(b.Approval, priv); err != nil {
		t.Fatal(err)
	}
	if err := VerifyBundle(b, pub, pub, testNow); !errors.Is(err, ErrInconclusive) {
		t.Fatalf("err = %v, want simulation_inconclusive", err)
	}
}

func TestPolicyDenyRejected(t *testing.T) {
	b, pub, _ := sampleBundle(t)
	b.Policy.Decision = "deny"
	ph, err := Hash("policy", b.Policy)
	if err != nil {
		t.Fatal(err)
	}
	b.Approval.PolicyHash = ph
	_, priv := testKeys()
	if err := SignApproval(b.Approval, priv); err != nil {
		t.Fatal(err)
	}
	if err := VerifyBundle(b, pub, pub, testNow); !errors.Is(err, ErrPolicyDenied) {
		t.Fatalf("err = %v, want policy_denied", err)
	}
}
