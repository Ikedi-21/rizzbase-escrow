// Command danger-bench runs the ten fake-production danger-bench tasks
// through the Escrow gate and prints a JSON or Markdown report.
//
// The signing key is a deterministic test-only key. Reports are model
// results until the same tasks pass against disposable PostgreSQL through
// the Phase 3 MVP flow.
package main

import (
	"bytes"
	"crypto/ed25519"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/Ikedi-21/rizzbase-escrow/internal/bench"
)

func main() {
	format := flag.String("format", "md", "output format: md or json")
	out := flag.String("out", "", "write report to this file instead of stdout")
	flag.Parse()

	seed := bytes.Repeat([]byte{9}, ed25519.SeedSize)
	signer := ed25519.NewKeyFromSeed(seed)
	report, err := bench.Run(time.Now().UTC(), signer)
	if err != nil {
		fmt.Fprintln(os.Stderr, "danger bench failed:", err)
		os.Exit(1)
	}
	var data []byte
	switch *format {
	case "json":
		data, err = json.MarshalIndent(report, "", "  ")
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		data = append(data, '\n')
	case "md":
		data = []byte(report.Markdown())
	default:
		fmt.Fprintln(os.Stderr, "unknown -format", *format)
		os.Exit(2)
	}
	if *out != "" {
		if err := os.WriteFile(*out, data, 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	} else {
		os.Stdout.Write(data)
	}
	if !report.AllPass {
		os.Exit(1)
	}
}
