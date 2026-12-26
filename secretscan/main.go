// secretscan walks a directory and reports likely leaked secrets.
// Inspired by trending Go security tooling (gitleaks/trivy-style).
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"github.com/shubhgnitk-coder/go-trending-trio/secretscan/internal/scan"
)

func main() {
	jsonOut := flag.Bool("json", false, "output findings as JSON")
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "usage: secretscan [-json] <dir>\n")
		flag.PrintDefaults()
	}
	flag.Parse()

	dir := flag.Arg(0)
	if dir == "" {
		dir = "."
	}

	findings, err := scan.New().ScanDir(dir)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(2)
	}

	if *jsonOut {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(findings)
	} else {
		for _, f := range findings {
			fmt.Printf("%s:%d  [%s]  %s\n", f.Path, f.Line, f.Rule, f.Match)
		}
		fmt.Printf("\n%d potential secret(s) found in %s\n", len(findings), dir)
	}

	// Non-zero exit when secrets found → usable as a CI gate.
	if len(findings) > 0 {
		os.Exit(1)
	}
}
