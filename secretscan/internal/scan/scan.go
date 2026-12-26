// Package scan finds likely leaked secrets in text files.
package scan

import (
	"bufio"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// Rule is a named secret pattern.
type Rule struct {
	Name string
	Re   *regexp.Regexp
}

// Finding is one match.
type Finding struct {
	Path  string
	Line  int
	Rule  string
	Match string // redacted
}

// DefaultRules covers common high-signal secret shapes.
func DefaultRules() []Rule {
	return []Rule{
		{"AWS Access Key", regexp.MustCompile(`AKIA[0-9A-Z]{16}`)},
		{"GitHub Token", regexp.MustCompile(`ghp_[0-9A-Za-z]{36}`)},
		{"Slack Token", regexp.MustCompile(`xox[baprs]-[0-9A-Za-z-]{10,}`)},
		{"Google API Key", regexp.MustCompile(`AIza[0-9A-Za-z\-_]{35}`)},
		{"Private Key Block", regexp.MustCompile(`-----BEGIN (RSA |EC |OPENSSH |DSA |PGP )?PRIVATE KEY-----`)},
		{"Generic Secret Assignment", regexp.MustCompile(`(?i)(password|passwd|secret|api[_-]?key|token)\s*[:=]\s*['"][^'"]{8,}['"]`)},
		{"JWT", regexp.MustCompile(`eyJ[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{10,}`)},
	}
}

var skipDirs = map[string]bool{
	".git": true, "node_modules": true, "vendor": true,
	"dist": true, "build": true, ".idea": true,
}

// Scanner walks a tree applying rules.
type Scanner struct {
	Rules     []Rule
	MaxSizeKB int64 // skip files larger than this; 0 = 1024
}

// New returns a Scanner with default rules.
func New() *Scanner {
	return &Scanner{Rules: DefaultRules(), MaxSizeKB: 1024}
}

// ScanDir walks root and returns findings.
func (s *Scanner) ScanDir(root string) ([]Finding, error) {
	var out []Finding
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil // skip unreadable entries
		}
		if d.IsDir() {
			if skipDirs[d.Name()] {
				return filepath.SkipDir
			}
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return nil
		}
		max := s.MaxSizeKB
		if max == 0 {
			max = 1024
		}
		if info.Size() > max*1024 {
			return nil
		}
		f, err := os.Open(path)
		if err != nil {
			return nil
		}
		defer f.Close()
		found, _ := s.ScanReader(path, f)
		out = append(out, found...)
		return nil
	})
	return out, err
}

// ScanReader scans one reader line by line.
func (s *Scanner) ScanReader(path string, r io.Reader) ([]Finding, error) {
	var out []Finding
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	line := 0
	for sc.Scan() {
		line++
		text := sc.Text()
		// Allow suppressing a line with an inline "secretscan:ignore" marker,
		// the way gitleaks/trivy support allow-lists for known-safe examples.
		if strings.Contains(text, "secretscan:ignore") {
			continue
		}
		for _, rule := range s.Rules {
			if m := rule.Re.FindString(text); m != "" {
				out = append(out, Finding{
					Path:  path,
					Line:  line,
					Rule:  rule.Name,
					Match: redact(m),
				})
			}
		}
	}
	return out, sc.Err()
}

// redact keeps the shape but hides the secret.
func redact(s string) string {
	if len(s) <= 8 {
		return strings.Repeat("*", len(s))
	}
	return s[:4] + strings.Repeat("*", len(s)-8) + s[len(s)-4:]
}
