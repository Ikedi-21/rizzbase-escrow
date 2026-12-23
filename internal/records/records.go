// Package records defines the Rizzbase Escrow trust surface: intent,
// simulation, policy-decision, approval, scoped-authority consumption and
// receipt records, their canonical CBOR encoding, SHA-256 hashing, Ed25519
// signing and offline verification.
//
// Phase 1 scope: records and verification only. Nothing in this package
// executes database actions or issues credentials.
package records

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/fxamacker/cbor/v2"
)

const (
	// SpecVersion is the only record version this package accepts.
	SpecVersion = "0.1"
	// HashAlgorithm identifies the record hash in every record.
	HashAlgorithm = "sha256"
	// SignatureAlgorithm identifies approval and receipt signatures.
	SignatureAlgorithm = "ed25519"
	// Encoding identifies the canonical encoding used before hashing/signing.
	Encoding = "cbor-canonical"
	// MaxRecordBytes bounds canonical record size before hashing or signing.
	// It matches the 64 KiB per-operation request limit documented by
	// Rizzbase, so a record that passes here can be sealed in a Project.
	MaxRecordBytes = 64 * 1024
)

// Error codes are stable strings so verifiers and UIs can branch on them.
var (
	ErrUnknownField      = errors.New("unknown_field")
	ErrOversizedRecord   = errors.New("oversized_record")
	ErrInvalidRecord     = errors.New("invalid_record")
	ErrHashMismatch      = errors.New("hash_mismatch")
	ErrBadSignature      = errors.New("bad_signature")
	ErrExpired           = errors.New("expired")
	ErrReplay            = errors.New("replay")
	ErrWrongEnvironment  = errors.New("wrong_environment")
	ErrChainGap          = errors.New("chain_gap")
	ErrSensitiveData     = errors.New("sensitive_data")
	ErrInconclusive      = errors.New("simulation_inconclusive")
	ErrPolicyDenied      = errors.New("policy_denied")
	ErrApprovalRequired  = errors.New("approval_required")
	ErrNonCanonicalInput = errors.New("non_canonical_input")
)

var (
	encMode cbor.EncMode
	decMode cbor.DecMode
)

func init() {
	var err error
	encMode, err = cbor.EncOptions{
		Sort:          cbor.SortCanonical,
		ShortestFloat: cbor.ShortestFloat16,
		NaNConvert:    cbor.NaNConvertQuiet,
		InfConvert:    cbor.InfConvertFloat16,
	}.EncMode()
	if err != nil {
		panic(err)
	}
	decMode, err = cbor.DecOptions{
		DupMapKey:         cbor.DupMapKeyEnforcedAPF,
		ExtraReturnErrors: cbor.ExtraDecErrorUnknownField,
		MaxNestedLevels:   16,
		MaxArrayElements:  4096,
		MaxMapPairs:       4096,
	}.DecMode()
	if err != nil {
		panic(err)
	}
}

// Target identifies the database an action would touch. Environment is part
// of the signed intent: staging approval never authorises production.
type Target struct {
	DatabaseID  string `json:"database_id" cbor:"database_id"`
	Environment string `json:"environment" cbor:"environment"`
	Adapter     string `json:"adapter" cbor:"adapter"`
}

// Agent identifies the submitting agent. It is evidence, not authority.
type Agent struct {
	ID      string `json:"id" cbor:"id"`
	Tool    string `json:"tool" cbor:"tool"`
	Version string `json:"version,omitempty" cbor:"version,omitempty"`
}

// Action is the canonical proposed change. PayloadHash binds the exact SQL
// or operation payload without forcing sensitive literals into the record.
type Action struct {
	Class       string `json:"class" cbor:"class"`
	PayloadHash string `json:"payload_hash" cbor:"payload_hash"`
	Summary     string `json:"summary" cbor:"summary"`
}

// ExpectedEffect bounds blast radius before execution.
type ExpectedEffect struct {
	Objects      []string `json:"objects" cbor:"objects"`
	MaxRows      int64    `json:"max_rows" cbor:"max_rows"`
	Irreversible bool     `json:"irreversible" cbor:"irreversible"`
}

// RollbackPlan states how the action can be reversed, or why it cannot.
type RollbackPlan struct {
	Strategy string   `json:"strategy" cbor:"strategy"`
	Steps    []string `json:"steps,omitempty" cbor:"steps,omitempty"`
}

// Intent declares what an agent wants to do before authority is issued.
type Intent struct {
	Version        string         `json:"version" cbor:"version"`
	Encoding       string         `json:"encoding" cbor:"encoding"`
	HashAlg        string         `json:"hash_alg" cbor:"hash_alg"`
	IntentID       string         `json:"intent_id" cbor:"intent_id"`
	CreatedAt      time.Time      `json:"created_at" cbor:"created_at"`
	Agent          Agent          `json:"agent" cbor:"agent"`
	Goal           string         `json:"goal" cbor:"goal"`
	Evidence       []string       `json:"evidence,omitempty" cbor:"evidence,omitempty"`
	Target         Target         `json:"target" cbor:"target"`
	Action         Action         `json:"action" cbor:"action"`
	ExpectedEffect ExpectedEffect `json:"expected_effect" cbor:"expected_effect"`
	RollbackPlan   RollbackPlan   `json:"rollback_plan" cbor:"rollback_plan"`
	Expiry         time.Time      `json:"expiry" cbor:"expiry"`
	Nonce          string         `json:"nonce" cbor:"nonce"`
}

// Simulation is the preflight result bound to one intent hash.
type Simulation struct {
	Version         string    `json:"version" cbor:"version"`
	Encoding        string    `json:"encoding" cbor:"encoding"`
	HashAlg         string    `json:"hash_alg" cbor:"hash_alg"`
	SimulationID    string    `json:"simulation_id" cbor:"simulation_id"`
	IntentHash      string    `json:"intent_hash" cbor:"intent_hash"`
	Target          Target    `json:"target" cbor:"target"`
	Simulator       string    `json:"simulator" cbor:"simulator"`
	Status          string    `json:"status" cbor:"status"` // completed | timed_out | inconclusive
	Classification  string    `json:"classification" cbor:"classification"`
	AffectedObjects []string  `json:"affected_objects,omitempty" cbor:"affected_objects,omitempty"`
	EstimatedRows   int64     `json:"estimated_rows" cbor:"estimated_rows"`
	DangerScore     int       `json:"danger_score" cbor:"danger_score"` // 0..100, deterministic
	DangerReasons   []string  `json:"danger_reasons,omitempty" cbor:"danger_reasons,omitempty"`
	Warnings        []string  `json:"warnings,omitempty" cbor:"warnings,omitempty"`
	StartedAt       time.Time `json:"started_at" cbor:"started_at"`
	FinishedAt      time.Time `json:"finished_at" cbor:"finished_at"`
}

// PolicyDecision records deny-by-default policy evaluation.
type PolicyDecision struct {
	Version        string    `json:"version" cbor:"version"`
	Encoding       string    `json:"encoding" cbor:"encoding"`
	HashAlg        string    `json:"hash_alg" cbor:"hash_alg"`
	DecisionID     string    `json:"decision_id" cbor:"decision_id"`
	IntentHash     string    `json:"intent_hash" cbor:"intent_hash"`
	SimulationHash string    `json:"simulation_hash" cbor:"simulation_hash"`
	PolicyHash     string    `json:"policy_hash" cbor:"policy_hash"`
	Principal      string    `json:"principal" cbor:"principal"`
	Decision       string    `json:"decision" cbor:"decision"` // allow | deny | approval_required
	MatchedRules   []string  `json:"matched_rules,omitempty" cbor:"matched_rules,omitempty"`
	EngineVersion  string    `json:"engine_version" cbor:"engine_version"`
	EvaluatedAt    time.Time `json:"evaluated_at" cbor:"evaluated_at"`
}

// Approval is a human signature over exact hashes, target and expiry.
type Approval struct {
	Version        string    `json:"version" cbor:"version"`
	Encoding       string    `json:"encoding" cbor:"encoding"`
	HashAlg        string    `json:"hash_alg" cbor:"hash_alg"`
	SigAlg         string    `json:"sig_alg" cbor:"sig_alg"`
	ApprovalID     string    `json:"approval_id" cbor:"approval_id"`
	IntentHash     string    `json:"intent_hash" cbor:"intent_hash"`
	SimulationHash string    `json:"simulation_hash" cbor:"simulation_hash"`
	PolicyHash     string    `json:"policy_hash" cbor:"policy_hash"`
	Target         Target    `json:"target" cbor:"target"`
	ApproverID     string    `json:"approver_id" cbor:"approver_id"`
	PublicKeyID    string    `json:"public_key_id" cbor:"public_key_id"`
	Scope          string    `json:"scope" cbor:"scope"`
	ApprovedAt     time.Time `json:"approved_at" cbor:"approved_at"`
	Expiry         time.Time `json:"expiry" cbor:"expiry"`
	Nonce          string    `json:"nonce" cbor:"nonce"`
	Note           string    `json:"note,omitempty" cbor:"note,omitempty"`
	Signature      []byte    `json:"signature,omitempty" cbor:"signature,omitempty"`
}

// AuthorityConsumption proves a single-use scoped authority was spent.
// The authority itself is never recorded; only its identifier and nonce.
type AuthorityConsumption struct {
	Version     string    `json:"version" cbor:"version"`
	Encoding    string    `json:"encoding" cbor:"encoding"`
	HashAlg     string    `json:"hash_alg" cbor:"hash_alg"`
	AuthorityID string    `json:"authority_id" cbor:"authority_id"`
	IntentHash  string    `json:"intent_hash" cbor:"intent_hash"`
	Target      Target    `json:"target" cbor:"target"`
	Nonce       string    `json:"nonce" cbor:"nonce"`
	ConsumedAt  time.Time `json:"consumed_at" cbor:"consumed_at"`
}

// Receipt is an append-only, hash-linked, signed outcome record.
type Receipt struct {
	Version             string            `json:"version" cbor:"version"`
	Encoding            string            `json:"encoding" cbor:"encoding"`
	HashAlg             string            `json:"hash_alg" cbor:"hash_alg"`
	SigAlg              string            `json:"sig_alg" cbor:"sig_alg"`
	ReceiptID           string            `json:"receipt_id" cbor:"receipt_id"`
	Sequence            uint64            `json:"sequence" cbor:"sequence"`
	PreviousReceiptHash string            `json:"previous_receipt_hash,omitempty" cbor:"previous_receipt_hash,omitempty"`
	IntentHash          string            `json:"intent_hash" cbor:"intent_hash"`
	SimulationHash      string            `json:"simulation_hash,omitempty" cbor:"simulation_hash,omitempty"`
	PolicyHash          string            `json:"policy_hash,omitempty" cbor:"policy_hash,omitempty"`
	ApprovalHash        string            `json:"approval_hash,omitempty" cbor:"approval_hash,omitempty"`
	Event               string            `json:"event" cbor:"event"`
	Target              Target            `json:"target" cbor:"target"`
	EffectSummary       map[string]string `json:"effect_summary,omitempty" cbor:"effect_summary,omitempty"`
	RollbackState       string            `json:"rollback_state,omitempty" cbor:"rollback_state,omitempty"`
	CreatedAt           time.Time         `json:"created_at" cbor:"created_at"`
	SignerID            string            `json:"signer_id" cbor:"signer_id"`
	PublicKeyID         string            `json:"public_key_id" cbor:"public_key_id"`
	Signature           []byte            `json:"signature,omitempty" cbor:"signature,omitempty"`
}

// Canonical returns the canonical CBOR encoding of a record.
func Canonical(v any) ([]byte, error) {
	b, err := encMode.Marshal(v)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidRecord, err)
	}
	if len(b) > MaxRecordBytes {
		return nil, fmt.Errorf("%w: %d bytes", ErrOversizedRecord, len(b))
	}
	return b, nil
}

// DecodeCanonical strictly decodes canonical CBOR into T, rejecting unknown
// fields, duplicate map keys, oversized input and non-canonical re-encoding.
func DecodeCanonical[T any](data []byte) (T, error) {
	var out T
	if len(data) > MaxRecordBytes {
		return out, fmt.Errorf("%w: %d bytes", ErrOversizedRecord, len(data))
	}
	if err := decMode.Unmarshal(data, &out); err != nil {
		if strings.Contains(err.Error(), "unknown field") {
			return out, fmt.Errorf("%w: %v", ErrUnknownField, err)
		}
		return out, fmt.Errorf("%w: %v", ErrInvalidRecord, err)
	}
	re, err := Canonical(out)
	if err != nil {
		return out, err
	}
	if !bytes.Equal(re, data) {
		return out, ErrNonCanonicalInput
	}
	return out, nil
}

// Hash returns the domain-separated SHA-256 hash of a record's canonical
// encoding, hex encoded. Domain separation prevents a hash computed for one
// record type being replayed as another.
func Hash(domain string, v any) (string, error) {
	b, err := Canonical(v)
	if err != nil {
		return "", err
	}
	h := sha256.New()
	h.Write([]byte("rizzbase-escrow/v0.1/" + domain + "\x00"))
	h.Write(b)
	return hex.EncodeToString(h.Sum(nil)), nil
}

// HashBytes hashes raw payload bytes (for example exact SQL text) the same way.
func HashBytes(domain string, payload []byte) string {
	h := sha256.New()
	h.Write([]byte("rizzbase-escrow/v0.1/" + domain + "\x00"))
	h.Write(payload)
	return hex.EncodeToString(h.Sum(nil))
}

func sign(domain string, v any, key ed25519.PrivateKey) ([]byte, error) {
	if len(key) != ed25519.PrivateKeySize {
		return nil, fmt.Errorf("%w: bad private key size", ErrInvalidRecord)
	}
	b, err := Canonical(v)
	if err != nil {
		return nil, err
	}
	msg := append([]byte("rizzbase-escrow/v0.1/"+domain+"\x00"), b...)
	return ed25519.Sign(key, msg), nil
}

func verify(domain string, v any, pub ed25519.PublicKey, sig []byte) error {
	if len(pub) != ed25519.PublicKeySize {
		return fmt.Errorf("%w: bad public key size", ErrInvalidRecord)
	}
	b, err := Canonical(v)
	if err != nil {
		return err
	}
	msg := append([]byte("rizzbase-escrow/v0.1/"+domain+"\x00"), b...)
	if !ed25519.Verify(pub, msg, sig) {
		return ErrBadSignature
	}
	return nil
}

// SignApproval signs the approval with its Signature field cleared.
func SignApproval(a *Approval, key ed25519.PrivateKey) error {
	a.Signature = nil
	sig, err := sign("approval", *a, key)
	if err != nil {
		return err
	}
	a.Signature = sig
	return nil
}

// SignReceipt signs the receipt with its Signature field cleared.
func SignReceipt(r *Receipt, key ed25519.PrivateKey) error {
	r.Signature = nil
	sig, err := sign("receipt", *r, key)
	if err != nil {
		return err
	}
	r.Signature = sig
	return nil
}

// PublicKeyID derives a short stable identifier from a public key.
func PublicKeyID(pub ed25519.PublicKey) string {
	sum := sha256.Sum256(pub)
	return "ed25519:" + hex.EncodeToString(sum[:8])
}

var (
	hashRe  = regexp.MustCompile(`^[0-9a-f]{64}$`)
	emailRe = regexp.MustCompile(`[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}`)
)

var forbiddenMarkers = []string{
	"password", "passwd", "api_key", "apikey", "api-key", "secret",
	"private key", "private_key", "access_token", "refresh_token",
	"bearer ", "-----begin", "credential",
}

// ScanSensitive rejects credential-like or personal-data markers in
// human-readable record fields. It is a guardrail, not a proof of absence.
func ScanSensitive(field, value string) error {
	lower := strings.ToLower(value)
	for _, m := range forbiddenMarkers {
		if strings.Contains(lower, m) {
			return fmt.Errorf("%w: %s contains %q marker", ErrSensitiveData, field, m)
		}
	}
	if emailRe.MatchString(value) {
		return fmt.Errorf("%w: %s contains an email address", ErrSensitiveData, field)
	}
	return nil
}

func checkHeader(version, encoding, hashAlg string) error {
	if version != SpecVersion {
		return fmt.Errorf("%w: unsupported version %q", ErrInvalidRecord, version)
	}
	if encoding != Encoding {
		return fmt.Errorf("%w: unsupported encoding %q", ErrInvalidRecord, encoding)
	}
	if hashAlg != HashAlgorithm {
		return fmt.Errorf("%w: unsupported hash_alg %q", ErrInvalidRecord, hashAlg)
	}
	return nil
}

func checkTarget(t Target) error {
	if t.DatabaseID == "" || t.Adapter == "" {
		return fmt.Errorf("%w: target database_id and adapter are required", ErrInvalidRecord)
	}
	switch t.Environment {
	case "development", "staging", "production":
		return nil
	default:
		return fmt.Errorf("%w: unknown environment %q", ErrInvalidRecord, t.Environment)
	}
}

func checkNonce(n string) error {
	if len(n) < 22 {
		return fmt.Errorf("%w: nonce too short", ErrInvalidRecord)
	}
	return nil
}

func checkHash(field, h string) error {
	if !hashRe.MatchString(h) {
		return fmt.Errorf("%w: %s is not a sha256 hex hash", ErrInvalidRecord, field)
	}
	return nil
}

// Validate checks an intent's structure and expiry at time now.
func (in Intent) Validate(now time.Time) error {
	if err := checkHeader(in.Version, in.Encoding, in.HashAlg); err != nil {
		return err
	}
	if in.IntentID == "" || in.Agent.ID == "" || in.Goal == "" {
		return fmt.Errorf("%w: intent_id, agent.id and goal are required", ErrInvalidRecord)
	}
	if err := checkTarget(in.Target); err != nil {
		return err
	}
	if in.Action.Class == "" {
		return fmt.Errorf("%w: action.class is required", ErrInvalidRecord)
	}
	if err := checkHash("action.payload_hash", in.Action.PayloadHash); err != nil {
		return err
	}
	if in.ExpectedEffect.MaxRows < 0 {
		return fmt.Errorf("%w: expected_effect.max_rows must be >= 0", ErrInvalidRecord)
	}
	if in.RollbackPlan.Strategy == "" {
		return fmt.Errorf("%w: rollback_plan.strategy is required", ErrInvalidRecord)
	}
	if err := checkNonce(in.Nonce); err != nil {
		return err
	}
	if !in.Expiry.After(now) {
		return fmt.Errorf("%w: intent expired", ErrExpired)
	}
	for field, v := range map[string]string{"goal": in.Goal, "action.summary": in.Action.Summary} {
		if err := ScanSensitive(field, v); err != nil {
			return err
		}
	}
	for _, e := range in.Evidence {
		if err := ScanSensitive("evidence", e); err != nil {
			return err
		}
	}
	_, err := Canonical(in)
	return err
}

// ValidateAgainst checks simulation binding to its intent.
func (s Simulation) ValidateAgainst(in Intent) error {
	if err := checkHeader(s.Version, s.Encoding, s.HashAlg); err != nil {
		return err
	}
	ih, err := Hash("intent", in)
	if err != nil {
		return err
	}
	if s.IntentHash != ih {
		return fmt.Errorf("%w: simulation intent_hash", ErrHashMismatch)
	}
	if s.Target != in.Target {
		return fmt.Errorf("%w: simulation target differs from intent", ErrWrongEnvironment)
	}
	switch s.Status {
	case "completed", "timed_out", "inconclusive":
	default:
		return fmt.Errorf("%w: unknown simulation status %q", ErrInvalidRecord, s.Status)
	}
	if s.DangerScore < 0 || s.DangerScore > 100 {
		return fmt.Errorf("%w: danger_score out of range", ErrInvalidRecord)
	}
	if s.FinishedAt.Before(s.StartedAt) {
		return fmt.Errorf("%w: simulation finished before it started", ErrInvalidRecord)
	}
	_, err = Canonical(s)
	return err
}

// ValidateAgainst checks policy-decision binding to intent and simulation.
func (p PolicyDecision) ValidateAgainst(in Intent, s Simulation) error {
	if err := checkHeader(p.Version, p.Encoding, p.HashAlg); err != nil {
		return err
	}
	ih, err := Hash("intent", in)
	if err != nil {
		return err
	}
	sh, err := Hash("simulation", s)
	if err != nil {
		return err
	}
	if p.IntentHash != ih || p.SimulationHash != sh {
		return fmt.Errorf("%w: policy decision binding", ErrHashMismatch)
	}
	if err := checkHash("policy_hash", p.PolicyHash); err != nil {
		return err
	}
	switch p.Decision {
	case "allow", "deny", "approval_required":
	default:
		return fmt.Errorf("%w: unknown policy decision %q", ErrInvalidRecord, p.Decision)
	}
	_, err = Canonical(p)
	return err
}

// VerifyApproval checks exact-action binding, environment, expiry and the
// approver signature. seenNonces, when non-nil, enforces replay resistance
// across approvals presented to the same verifier.
func VerifyApproval(a Approval, in Intent, s Simulation, p PolicyDecision, pub ed25519.PublicKey, now time.Time, seenNonces map[string]bool) error {
	if err := checkHeader(a.Version, a.Encoding, a.HashAlg); err != nil {
		return err
	}
	if a.SigAlg != SignatureAlgorithm {
		return fmt.Errorf("%w: unsupported sig_alg %q", ErrInvalidRecord, a.SigAlg)
	}
	ih, err := Hash("intent", in)
	if err != nil {
		return err
	}
	sh, err := Hash("simulation", s)
	if err != nil {
		return err
	}
	ph, err := Hash("policy", p)
	if err != nil {
		return err
	}
	if a.IntentHash != ih || a.SimulationHash != sh {
		return fmt.Errorf("%w: approval binding", ErrHashMismatch)
	}
	// Approval.policy_hash binds the policy-decision record hash, which in
	// turn binds the policy bundle hash.
	if a.PolicyHash != ph {
		return fmt.Errorf("%w: approval policy_hash", ErrHashMismatch)
	}
	if a.Target != in.Target {
		return fmt.Errorf("%w: approval target differs from intent", ErrWrongEnvironment)
	}
	if err := checkNonce(a.Nonce); err != nil {
		return err
	}
	if seenNonces != nil && seenNonces[a.Nonce] {
		return fmt.Errorf("%w: approval nonce reused", ErrReplay)
	}
	if !a.Expiry.After(now) {
		return fmt.Errorf("%w: approval expired", ErrExpired)
	}
	if a.Expiry.After(in.Expiry) {
		return fmt.Errorf("%w: approval outlives intent", ErrExpired)
	}
	if err := ScanSensitive("note", a.Note); err != nil {
		return err
	}
	unsigned := a
	unsigned.Signature = nil
	if err := verify("approval", unsigned, pub, a.Signature); err != nil {
		return err
	}
	if seenNonces != nil {
		seenNonces[a.Nonce] = true
	}
	return nil
}

// VerifyReceiptChain checks sequence, hash linkage, signatures and
// redaction for an ordered receipt chain.
func VerifyReceiptChain(receipts []Receipt, pub ed25519.PublicKey) error {
	var prevHash string
	var prevSeq uint64
	for i, r := range receipts {
		if err := checkHeader(r.Version, r.Encoding, r.HashAlg); err != nil {
			return err
		}
		if r.SigAlg != SignatureAlgorithm {
			return fmt.Errorf("%w: unsupported sig_alg %q", ErrInvalidRecord, r.SigAlg)
		}
		if err := checkTarget(r.Target); err != nil {
			return err
		}
		switch r.Event {
		case "approved", "rejected", "executed", "failed", "outcome_unknown", "revoked", "rolled_back":
		default:
			return fmt.Errorf("%w: unknown receipt event %q", ErrInvalidRecord, r.Event)
		}
		if i == 0 {
			if r.PreviousReceiptHash != "" && prevHash == "" {
				// A partial chain may start mid-history; linkage is then
				// checked from the second presented receipt onward.
			}
		} else {
			if r.Sequence != prevSeq+1 {
				return fmt.Errorf("%w: sequence %d after %d", ErrChainGap, r.Sequence, prevSeq)
			}
			if r.PreviousReceiptHash != prevHash {
				return fmt.Errorf("%w: previous_receipt_hash at sequence %d", ErrChainGap, r.Sequence)
			}
		}
		for k, v := range r.EffectSummary {
			if err := ScanSensitive("effect_summary."+k, k+"="+v); err != nil {
				return err
			}
		}
		unsigned := r
		unsigned.Signature = nil
		if err := verify("receipt", unsigned, pub, r.Signature); err != nil {
			return fmt.Errorf("receipt %d: %w", r.Sequence, err)
		}
		h, err := Hash("receipt", r)
		if err != nil {
			return err
		}
		prevHash = h
		prevSeq = r.Sequence
	}
	return nil
}

// VerifyConsumptions rejects reused scoped-authority identifiers or nonces.
func VerifyConsumptions(consumptions []AuthorityConsumption) error {
	seenAuthority := map[string]bool{}
	seenNonce := map[string]bool{}
	for _, c := range consumptions {
		if err := checkHeader(c.Version, c.Encoding, c.HashAlg); err != nil {
			return err
		}
		if c.AuthorityID == "" {
			return fmt.Errorf("%w: authority_id is required", ErrInvalidRecord)
		}
		if err := checkNonce(c.Nonce); err != nil {
			return err
		}
		if seenAuthority[c.AuthorityID] || seenNonce[c.Nonce] {
			return fmt.Errorf("%w: scoped authority reused", ErrReplay)
		}
		seenAuthority[c.AuthorityID] = true
		seenNonce[c.Nonce] = true
	}
	return nil
}

// Bundle is the offline verification unit: one intent with its simulation,
// policy decision, optional approval, receipts and authority consumptions.
type Bundle struct {
	Intent       Intent                 `json:"intent"`
	Simulation   Simulation             `json:"simulation"`
	Policy       PolicyDecision         `json:"policy"`
	Approval     *Approval              `json:"approval,omitempty"`
	Receipts     []Receipt              `json:"receipts,omitempty"`
	Consumptions []AuthorityConsumption `json:"consumptions,omitempty"`
}

// VerifyBundle runs the full Phase 1 offline verification. approverPub may
// be nil only when no approval is present and policy allows without one.
// receiptPub may be nil only when no receipts are present.
func VerifyBundle(b Bundle, approverPub, receiptPub ed25519.PublicKey, now time.Time) error {
	if err := b.Intent.Validate(now); err != nil {
		return err
	}
	if err := b.Simulation.ValidateAgainst(b.Intent); err != nil {
		return err
	}
	if b.Simulation.Status != "completed" {
		return fmt.Errorf("%w: status %q must not be treated as safe", ErrInconclusive, b.Simulation.Status)
	}
	if b.Simulation.EstimatedRows > b.Intent.ExpectedEffect.MaxRows {
		return fmt.Errorf("%w: simulation exceeds expected effect bound", ErrPolicyDenied)
	}
	if err := b.Policy.ValidateAgainst(b.Intent, b.Simulation); err != nil {
		return err
	}
	switch b.Policy.Decision {
	case "deny":
		return ErrPolicyDenied
	case "approval_required":
		if b.Approval == nil {
			return ErrApprovalRequired
		}
	}
	if b.Approval != nil {
		if approverPub == nil {
			return fmt.Errorf("%w: approver public key required", ErrInvalidRecord)
		}
		if err := VerifyApproval(*b.Approval, b.Intent, b.Simulation, b.Policy, approverPub, now, map[string]bool{}); err != nil {
			return err
		}
	}
	if err := VerifyConsumptions(b.Consumptions); err != nil {
		return err
	}
	if len(b.Receipts) > 0 {
		if receiptPub == nil {
			return fmt.Errorf("%w: receipt public key required", ErrInvalidRecord)
		}
		ih, err := Hash("intent", b.Intent)
		if err != nil {
			return err
		}
		for _, r := range b.Receipts {
			if r.IntentHash != ih {
				return fmt.Errorf("%w: receipt intent_hash", ErrHashMismatch)
			}
			if r.Target != b.Intent.Target {
				return fmt.Errorf("%w: receipt target differs from intent", ErrWrongEnvironment)
			}
		}
		if err := VerifyReceiptChain(b.Receipts, receiptPub); err != nil {
			return err
		}
	}
	return nil
}
