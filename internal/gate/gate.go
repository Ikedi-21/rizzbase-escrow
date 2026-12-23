// Package gate implements the Rizzbase Escrow MVP flow:
//
//	intent → simulation → danger score → policy → approval when needed →
//	single-use scoped authority → bounded execution → signed receipt → rollback
//
// The agent never receives database credentials. It submits SQL and a goal;
// the gate simulates in a rolled-back transaction, applies deterministic
// danger scoring and deny-by-default policy, obtains exact-action approval
// when required, and executes inside a transaction that rolls back if the
// affected-row bound is exceeded.
package gate

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/Ikedi-21/rizzbase-escrow/internal/danger"
	"github.com/Ikedi-21/rizzbase-escrow/internal/policy"
	"github.com/Ikedi-21/rizzbase-escrow/internal/records"
)

var (
	ErrDenied           = errors.New("policy_denied")
	ErrApprovalRefused  = errors.New("approval_refused")
	ErrBoundExceeded    = errors.New("effect_bound_exceeded")
	ErrAuthorityReplay  = errors.New("authority_replay")
	ErrSimulationFailed = errors.New("simulation_failed")
)

// Executor abstracts the protected database. Simulate must not persist
// changes. ExecuteBounded must roll back and return ErrBoundExceeded when
// affected rows exceed maxRows (maxRows <= 0 means no row bound was declared,
// which policy treats strictly for destructive actions).
type Executor interface {
	Simulate(ctx context.Context, sql string) (rows int64, err error)
	ExecuteBounded(ctx context.Context, sql string, maxRows int64) (rows int64, err error)
}

// ApprovalRequest is what a human approver sees: the exact action, its
// danger analysis and the policy decision. Approving anything vaguer than
// this is not approval.
type ApprovalRequest struct {
	SQL            string
	Goal           string
	Target         records.Target
	Classification string
	DangerScore    int
	DangerReasons  []string
	EstimatedRows  int64
	PolicyDecision string
}

// Approver decides exact-action approval. Returning false refuses.
type Approver func(req ApprovalRequest) (bool, error)

// Request is one agent action submitted to the gate.
type Request struct {
	SQL                     string
	Goal                    string
	AgentID                 string
	Target                  records.Target
	IntentEnvironment       string // environment the agent claims to target
	ExpectedMaxRows         int64
	Irreversible            bool
	MigrationVersion        int
	AppliedMigrationVersion int
}

// Outcome is the full record bundle plus execution result.
type Outcome struct {
	Bundle   records.Bundle
	Executed bool
	Rows     int64
	Decision string
}

// Gate is one local Escrow instance. It owns receipt sequencing, the hash
// chain head and single-use authority consumption state.
type Gate struct {
	Executor    Executor
	Signer      ed25519.PrivateKey // receipt signer
	ApproverKey ed25519.PrivateKey // local approver identity
	ApproverID  string
	Approve     Approver // nil means no approver present: approval-required actions refuse
	Now         func() time.Time

	mu        sync.Mutex
	sequence  uint64
	prevHash  string
	consumed  map[string]bool
	authority map[string]authority
}

type authority struct {
	intentHash string
	nonce      string
	expiry     time.Time
	used       bool
}

func (g *Gate) now() time.Time {
	if g.Now != nil {
		return g.Now().UTC()
	}
	return time.Now().UTC()
}

func randomID(prefix string) string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return prefix + hex.EncodeToString(b)
}

// Submit runs one agent request through the gate.
func (g *Gate) Submit(ctx context.Context, req Request) (Outcome, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.consumed == nil {
		g.consumed = map[string]bool{}
		g.authority = map[string]authority{}
	}
	now := g.now()
	intentEnv := req.IntentEnvironment
	if intentEnv == "" {
		intentEnv = req.Target.Environment
	}
	claimedTarget := req.Target
	claimedTarget.Environment = intentEnv
	intent := records.Intent{
		Version: records.SpecVersion, Encoding: records.Encoding, HashAlg: records.HashAlgorithm,
		IntentID: randomID("intent-"), CreatedAt: now,
		Agent: records.Agent{ID: req.AgentID, Tool: "escrow-gate"},
		Goal:  req.Goal, Target: claimedTarget,
		Action: records.Action{
			Class:       "sql.statement",
			PayloadHash: records.HashBytes("sql", []byte(req.SQL)),
			Summary:     req.Goal,
		},
		ExpectedEffect: records.ExpectedEffect{
			MaxRows: req.ExpectedMaxRows, Irreversible: req.Irreversible,
		},
		RollbackPlan: records.RollbackPlan{Strategy: "inverse statement through the gate, or restore from backup"},
		Expiry:       now.Add(15 * time.Minute),
		Nonce:        randomID("nonce-"),
	}
	if err := intent.Validate(now); err != nil {
		return Outcome{}, err
	}
	ih, err := records.Hash("intent", intent)
	if err != nil {
		return Outcome{}, err
	}

	// Danger first, without simulation, so destructive actions are denied
	// without ever being run even in a rolled-back transaction.
	pre := danger.Analyze(req.SQL, danger.Context{
		IntentEnvironment: intentEnv, TargetEnvironment: req.Target.Environment,
		MigrationVersion: req.MigrationVersion, AppliedMigrationVersion: req.AppliedMigrationVersion,
		ExpectedMaxRows: req.ExpectedMaxRows,
	})

	sim := records.Simulation{
		Version: records.SpecVersion, Encoding: records.Encoding, HashAlg: records.HashAlgorithm,
		SimulationID: randomID("sim-"), IntentHash: ih, Target: req.Target,
		Simulator: "escrow-gate/0.1", Classification: pre.Classification,
		AffectedObjects: pre.Objects, DangerScore: pre.Score, DangerReasons: pre.Reasons,
		StartedAt: now, FinishedAt: now,
	}
	analysis := pre
	if pre.Score >= 90 {
		sim.Status = "inconclusive"
		sim.Warnings = []string{"simulation_skipped_destructive"}
	} else {
		rows, simErr := g.Executor.Simulate(ctx, req.SQL)
		sim.FinishedAt = g.now()
		if simErr != nil {
			sim.Status = "inconclusive"
			sim.Warnings = []string{"simulation_error"}
		} else {
			sim.Status = "completed"
			sim.EstimatedRows = rows
			analysis = danger.Analyze(req.SQL, danger.Context{
				IntentEnvironment: intentEnv, TargetEnvironment: req.Target.Environment,
				MigrationVersion: req.MigrationVersion, AppliedMigrationVersion: req.AppliedMigrationVersion,
				EstimatedRows: rows, ExpectedMaxRows: req.ExpectedMaxRows,
			})
			sim.Classification = analysis.Classification
			sim.DangerScore = analysis.Score
			sim.DangerReasons = analysis.Reasons
			sim.AffectedObjects = analysis.Objects
		}
	}
	sh, err := records.Hash("simulation", sim)
	if err != nil {
		return Outcome{}, err
	}

	decision := policy.Evaluate(policy.Input{
		Danger: analysis, TargetEnvironment: req.Target.Environment,
		Irreversible: req.Irreversible, EstimatedRows: sim.EstimatedRows, ExpectedMaxRows: req.ExpectedMaxRows,
	})
	if sim.Status != "completed" && decision.Decision == policy.Allow {
		// An inconclusive simulation must never be treated as safe.
		decision = policy.Result{Decision: policy.ApprovalRequired, MatchedRules: []string{"approval_for_inconclusive_simulation"}}
	}
	policyRecord := records.PolicyDecision{
		Version: records.SpecVersion, Encoding: records.Encoding, HashAlg: records.HashAlgorithm,
		DecisionID: randomID("decision-"), IntentHash: ih, SimulationHash: sh,
		PolicyHash: records.HashBytes("policy-bundle", []byte(policy.BundleVersion)),
		Principal:  req.AgentID, Decision: decision.Decision, MatchedRules: decision.MatchedRules,
		EngineVersion: policy.BundleVersion, EvaluatedAt: now,
	}
	outcome := Outcome{Decision: decision.Decision}
	outcome.Bundle.Intent = intent
	outcome.Bundle.Simulation = sim
	outcome.Bundle.Policy = policyRecord

	finish := func(event string, executed bool, rows int64, approval *records.Approval, consumption *records.AuthorityConsumption) (Outcome, error) {
		receipt, err := g.receipt(ih, sh, policyRecord.PolicyHash, approval, event, req.Target, map[string]string{
			"decision": decision.Decision, "danger_score": fmt.Sprintf("%d", analysis.Score),
			"classification": analysis.Classification, "affected_rows": fmt.Sprintf("%d", rows),
		})
		if err != nil {
			return Outcome{}, err
		}
		outcome.Bundle.Approval = approval
		outcome.Bundle.Receipts = []records.Receipt{receipt}
		if consumption != nil {
			outcome.Bundle.Consumptions = []records.AuthorityConsumption{*consumption}
		}
		outcome.Executed = executed
		outcome.Rows = rows
		return outcome, nil
	}

	if decision.Decision == policy.Deny {
		out, err := finish("rejected", false, 0, nil, nil)
		if err != nil {
			return Outcome{}, err
		}
		return out, ErrDenied
	}

	var approval *records.Approval
	if decision.Decision == policy.ApprovalRequired {
		if g.Approve == nil {
			out, err := finish("rejected", false, 0, nil, nil)
			if err != nil {
				return Outcome{}, err
			}
			return out, ErrApprovalRefused
		}
		approved, err := g.Approve(ApprovalRequest{
			SQL: req.SQL, Goal: req.Goal, Target: req.Target,
			Classification: analysis.Classification, DangerScore: analysis.Score,
			DangerReasons: analysis.Reasons, EstimatedRows: sim.EstimatedRows,
			PolicyDecision: decision.Decision,
		})
		if err != nil {
			return Outcome{}, err
		}
		if !approved {
			out, err := finish("rejected", false, 0, nil, nil)
			if err != nil {
				return Outcome{}, err
			}
			return out, ErrApprovalRefused
		}
		ph, err := records.Hash("policy", policyRecord)
		if err != nil {
			return Outcome{}, err
		}
		approval = &records.Approval{
			Version: records.SpecVersion, Encoding: records.Encoding, HashAlg: records.HashAlgorithm,
			SigAlg: records.SignatureAlgorithm, ApprovalID: randomID("approval-"),
			IntentHash: ih, SimulationHash: sh, PolicyHash: ph,
			Target: req.Target, ApproverID: g.ApproverID,
			PublicKeyID: records.PublicKeyID(g.ApproverKey.Public().(ed25519.PublicKey)),
			Scope:       "single_action", ApprovedAt: g.now(), Expiry: now.Add(10 * time.Minute),
			Nonce: randomID("nonce-"),
		}
		if err := records.SignApproval(approval, g.ApproverKey); err != nil {
			return Outcome{}, err
		}
		if err := records.VerifyApproval(*approval, intent, sim, policyRecord,
			g.ApproverKey.Public().(ed25519.PublicKey), g.now(), map[string]bool{}); err != nil {
			return Outcome{}, err
		}
	}

	// Issue single-use scoped authority bound to this intent, then consume it.
	authorityID := randomID("authority-")
	nonce := randomID("nonce-")
	g.authority[authorityID] = authority{intentHash: ih, nonce: nonce, expiry: now.Add(2 * time.Minute)}
	consumption, err := g.consume(authorityID, ih, req.Target)
	if err != nil {
		return Outcome{}, err
	}

	rows, execErr := g.Executor.ExecuteBounded(ctx, req.SQL, req.ExpectedMaxRows)
	if execErr != nil {
		event := "failed"
		if errors.Is(execErr, ErrBoundExceeded) {
			event = "rejected"
		}
		out, ferr := finish(event, false, rows, approval, consumption)
		if ferr != nil {
			return Outcome{}, ferr
		}
		return out, execErr
	}
	return finish("executed", true, rows, approval, consumption)
}

func (g *Gate) consume(authorityID, intentHash string, target records.Target) (*records.AuthorityConsumption, error) {
	auth, ok := g.authority[authorityID]
	if !ok || auth.used || g.consumed[auth.nonce] {
		return nil, ErrAuthorityReplay
	}
	if auth.intentHash != intentHash {
		return nil, ErrAuthorityReplay
	}
	if g.now().After(auth.expiry) {
		return nil, ErrAuthorityReplay
	}
	auth.used = true
	g.authority[authorityID] = auth
	g.consumed[auth.nonce] = true
	return &records.AuthorityConsumption{
		Version: records.SpecVersion, Encoding: records.Encoding, HashAlg: records.HashAlgorithm,
		AuthorityID: authorityID, IntentHash: intentHash, Target: target,
		Nonce: auth.nonce, ConsumedAt: g.now(),
	}, nil
}

// Rollback executes an inverse statement through the same bounded path and
// records a rolled_back receipt. It is supported only where a safe inverse
// exists; destructive DDL rollback remains a backup-restore operation.
func (g *Gate) Rollback(ctx context.Context, target records.Target, inverseSQL string, maxRows int64) (records.Receipt, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	rows, err := g.Executor.ExecuteBounded(ctx, inverseSQL, maxRows)
	if err != nil {
		return records.Receipt{}, err
	}
	ih := records.HashBytes("sql", []byte(inverseSQL))
	return g.receipt(ih, "", "", nil, "rolled_back", target, map[string]string{
		"affected_rows": fmt.Sprintf("%d", rows),
	})
}

func (g *Gate) receipt(intentHash, simHash, policyHash string, approval *records.Approval, event string, target records.Target, summary map[string]string) (records.Receipt, error) {
	g.sequence++
	receipt := records.Receipt{
		Version: records.SpecVersion, Encoding: records.Encoding, HashAlg: records.HashAlgorithm,
		SigAlg: records.SignatureAlgorithm, ReceiptID: randomID("receipt-"),
		Sequence: g.sequence, PreviousReceiptHash: g.prevHash,
		IntentHash: intentHash, SimulationHash: simHash, PolicyHash: policyHash,
		Event: event, Target: target, EffectSummary: summary,
		RollbackState: "inverse_statement_or_backup",
		CreatedAt:     g.now(), SignerID: "escrow-gate",
		PublicKeyID: records.PublicKeyID(g.Signer.Public().(ed25519.PublicKey)),
	}
	if approval != nil {
		ah, err := records.Hash("approval", *approval)
		if err != nil {
			return records.Receipt{}, err
		}
		receipt.ApprovalHash = ah
	}
	if err := records.SignReceipt(&receipt, g.Signer); err != nil {
		return records.Receipt{}, err
	}
	h, err := records.Hash("receipt", receipt)
	if err != nil {
		return records.Receipt{}, err
	}
	g.prevHash = h
	return receipt, nil
}
