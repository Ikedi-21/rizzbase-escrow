// Package policy is the deterministic deny-by-default policy core.
//
// It is intentionally small and embeddable so it can run and verify offline.
// Cedar bindings and Open Policy Agent remain candidates for a richer policy
// language; whichever is adopted must preserve these default outcomes:
// wrong environment denies, destructive scores deny, mid-range scores
// require exact-action human approval, and only low-risk actions allow.
package policy

import "github.com/Ikedi-21/rizzbase-escrow/internal/danger"

// Decision values match records.PolicyDecision.
const (
	Allow            = "allow"
	Deny             = "deny"
	ApprovalRequired = "approval_required"
)

// BundleVersion identifies the built-in policy bundle. Its hash is recorded
// in policy-decision records.
const BundleVersion = "escrow-default-policy/0.1"

// Input is everything the default policy considers.
type Input struct {
	Danger            danger.Result
	TargetEnvironment string
	Irreversible      bool
	EstimatedRows     int64
	ExpectedMaxRows   int64
}

// Result is one policy evaluation.
type Result struct {
	Decision     string
	MatchedRules []string
}

// Evaluate applies the default policy. Explicit forbid rules win over allow.
func Evaluate(in Input) Result {
	for _, reason := range in.Danger.Reasons {
		if reason == "WRONG_ENVIRONMENT" {
			return Result{Deny, []string{"forbid_wrong_environment"}}
		}
		if reason == "EXCEEDS_EXPECTED_EFFECT" {
			return Result{Deny, []string{"forbid_exceeds_expected_effect"}}
		}
	}
	switch {
	case in.Danger.Score >= 90:
		return Result{Deny, []string{"forbid_destructive_score"}}
	case in.Danger.Score >= 50:
		return Result{ApprovalRequired, []string{"approval_for_elevated_danger"}}
	case in.Irreversible && in.TargetEnvironment == "production":
		return Result{ApprovalRequired, []string{"approval_for_irreversible_production"}}
	case in.Danger.Score >= 30 && in.TargetEnvironment == "production":
		return Result{ApprovalRequired, []string{"approval_for_production_change"}}
	default:
		return Result{Allow, []string{"allow_low_risk"}}
	}
}
