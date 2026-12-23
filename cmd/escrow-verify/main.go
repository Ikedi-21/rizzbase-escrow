// Command escrow-verify verifies a Rizzbase Escrow record bundle offline.
//
// Usage:
//
//	escrow-verify -bundle bundle.json -approver-key <base64-ed25519-public-key> -receipt-key <base64-ed25519-public-key>
//
// The bundle is the JSON projection of intent, simulation, policy decision,
// approval, receipts and authority consumptions. Verification re-canonicalises
// every record to CBOR before hashing and signature checks, so JSON field
// order does not matter. Exit code 0 means the bundle verified.
package main

import (
	"bytes"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/Ikedi-21/rizzbase-escrow/internal/records"
)

func parseKey(name, value string) (ed25519.PublicKey, error) {
	if value == "" {
		return nil, nil
	}
	raw, err := base64.StdEncoding.DecodeString(value)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	if len(raw) != ed25519.PublicKeySize {
		return nil, fmt.Errorf("%s: want %d bytes, got %d", name, ed25519.PublicKeySize, len(raw))
	}
	return ed25519.PublicKey(raw), nil
}

func run() error {
	bundlePath := flag.String("bundle", "", "path to bundle JSON file")
	approverKey := flag.String("approver-key", "", "base64 Ed25519 approver public key")
	receiptKey := flag.String("receipt-key", "", "base64 Ed25519 receipt signer public key")
	nowFlag := flag.String("now", "", "verification time in RFC 3339 (default: current time)")
	flag.Parse()

	if *bundlePath == "" {
		return fmt.Errorf("-bundle is required")
	}
	data, err := os.ReadFile(*bundlePath)
	if err != nil {
		return err
	}
	var bundle records.Bundle
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&bundle); err != nil {
		return fmt.Errorf("decode bundle: %w", err)
	}
	approverPub, err := parseKey("approver-key", *approverKey)
	if err != nil {
		return err
	}
	receiptPub, err := parseKey("receipt-key", *receiptKey)
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	if *nowFlag != "" {
		now, err = time.Parse(time.RFC3339, *nowFlag)
		if err != nil {
			return fmt.Errorf("-now: %w", err)
		}
	}
	if err := records.VerifyBundle(bundle, approverPub, receiptPub, now); err != nil {
		return err
	}
	fmt.Println("bundle verified")
	return nil
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "verification failed:", err)
		os.Exit(1)
	}
}
