package scan

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestScanReaderFindsSecrets(t *testing.T) {
	s := New()
	input := strings.Join([]string{
		"clean line",
		"aws = " + "AKIA" + "IOSFODNN7EXAMPLE",
		`password = ` + `"supersecret123"`,
		"nothing here",
	}, "\n")
	found, err := s.ScanReader("x.txt", strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	if len(found) != 2 {
		t.Fatalf("got %d findings, want 2: %+v", len(found), found)
	}
	if found[0].Rule != "AWS Access Key" || found[0].Line != 2 {
		t.Errorf("unexpected first finding: %+v", found[0])
	}
}

func TestRedact(t *testing.T) {
	sample := "AKIA" + "IOSFODNN7EXAMPLE"
	if got := redact(sample); strings.Contains(got, "OSFODNN") {
		t.Errorf("secret not redacted: %s", got)
	}
	if got := redact("short"); got != "*****" {
		t.Errorf("short redact = %q", got)
	}
}

func TestInlineIgnore(t *testing.T) {
	s := New()
	input := "token = " + "ghp_" + strings.Repeat("a", 36) + " // secretscan:ignore"
	found, err := s.ScanReader("x.go", strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	if len(found) != 0 {
		t.Fatalf("expected ignore marker to suppress, got %+v", found)
	}
}

func TestScanDirSkipsGit(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	// secret inside .git should be skipped
	_ = os.WriteFile(filepath.Join(dir, ".git", "config"), []byte("ghp_"+strings.Repeat("a", 36)), 0o644)
	// secret in a normal file should be found
	_ = os.WriteFile(filepath.Join(dir, "app.env"), []byte("ghp_"+strings.Repeat("b", 36)), 0o644)

	found, err := New().ScanDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(found) != 1 {
		t.Fatalf("got %d, want 1 (git skipped): %+v", len(found), found)
	}
	if filepath.Base(found[0].Path) != "app.env" {
		t.Errorf("found in wrong file: %s", found[0].Path)
	}
}
