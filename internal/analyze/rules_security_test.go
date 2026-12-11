package analyze_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/repoan/repoan/internal/analyze"
	"github.com/repoan/repoan/internal/model"
	"github.com/repoan/repoan/internal/scan"
)

// scanAndAnalyze creates the given entries below a temporary directory,
// scans it like `repoan analyze` does and runs the SecurityAnalyzer.
// Entries ending in "/" are created as (empty) directories, all others as files.
func scanAndAnalyze(t *testing.T, entries []string) []model.Finding {
	t.Helper()
	root := t.TempDir()

	for _, entry := range entries {
		p := filepath.Join(root, filepath.FromSlash(entry))
		if entry[len(entry)-1] == '/' {
			if err := os.MkdirAll(p, 0o755); err != nil {
				t.Fatalf("mkdir %s: %v", entry, err)
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatalf("mkdir for %s: %v", entry, err)
		}
		if err := os.WriteFile(p, []byte("content"), 0o644); err != nil {
			t.Fatalf("write %s: %v", entry, err)
		}
	}

	tree, err := scan.Scan(scan.ScanOptions{Root: root})
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	snap := &model.Snapshot{
		RepoRoot:  root,
		Timestamp: time.Now(),
		Files:     []*model.FileItem{tree},
	}

	findings, err := (&analyze.SecurityAnalyzer{}).Analyze(context.Background(), snap)
	if err != nil {
		t.Fatalf("analyze: %v", err)
	}
	return findings
}

func findingsByPath(findings []model.Finding) map[string][]model.Finding {
	byPath := make(map[string][]model.Finding)
	for _, f := range findings {
		p := model.NormalizePath(f.Path)
		byPath[p] = append(byPath[p], f)
	}
	return byPath
}

// TestSecurityAnalyzer_ProductFixtures covers the fixture table from PRODUCT.md.
func TestSecurityAnalyzer_ProductFixtures(t *testing.T) {
	// The directory ".env/" cannot share a parent with the file ".env",
	// so it lives in a subdirectory.
	findings := scanAndAnalyze(t, []string{
		".env.example",
		".env.sample",
		"id_rsa.pub",
		"config/.env/",
		".env",
		"id_rsa",
		"server.pem",
	})
	byPath := findingsByPath(findings)

	tests := []struct {
		path string
		want int
	}{
		{".env.example", 0},
		{".env.sample", 0},
		{"id_rsa.pub", 0},
		{"config/.env", 0},
		{"config", 0},
		{".env", 1},
		{"id_rsa", 1},
		{"server.pem", 1},
	}
	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			got := byPath[tt.path]
			if len(got) != tt.want {
				t.Fatalf("findings for %q = %d, want %d (%+v)", tt.path, len(got), tt.want, got)
			}
			for _, f := range got {
				if f.RuleID != "REP-SEC-001" {
					t.Errorf("RuleID = %q, want REP-SEC-001", f.RuleID)
				}
				if f.Severity != model.SevHigh {
					t.Errorf("Severity = %q, want %q", f.Severity, model.SevHigh)
				}
			}
		})
	}

	if len(findings) != 3 {
		t.Errorf("total findings = %d, want 3: %+v", len(findings), findings)
	}
}

// TestSecurityAnalyzer_DirectoryWithSecretName checks that directories are
// never reported, even if their name looks like a secret, while sensitive
// files inside them still are.
func TestSecurityAnalyzer_DirectoryWithSecretName(t *testing.T) {
	findings := scanAndAnalyze(t, []string{
		"secrets.pem/",
		"keys/id_rsa/",
		"nested.pem/inner/.npmrc",
	})
	byPath := findingsByPath(findings)

	for _, dir := range []string{"secrets.pem", "keys/id_rsa", "nested.pem", "nested.pem/inner"} {
		if n := len(byPath[dir]); n != 0 {
			t.Errorf("directory %q produced %d findings, want 0", dir, n)
		}
	}
	if n := len(byPath["nested.pem/inner/.npmrc"]); n != 1 {
		t.Errorf("file nested.pem/inner/.npmrc produced %d findings, want 1", n)
	}
	if len(findings) != 1 {
		t.Errorf("total findings = %d, want 1: %+v", len(findings), findings)
	}
}

// TestSecurityAnalyzer_OneFindingPerFile checks that a file matching more
// than one pattern yields exactly one finding.
func TestSecurityAnalyzer_OneFindingPerFile(t *testing.T) {
	// ".env.pem" contains ".env" and ".pem"; "id_rsa.pem" contains "id_rsa"
	// and ".pem"; ".npmrc.pem" contains ".npmrc" and ".pem".
	findings := scanAndAnalyze(t, []string{".env.pem", "id_rsa.pem", ".npmrc.pem"})
	byPath := findingsByPath(findings)

	for _, p := range []string{".env.pem", "id_rsa.pem", ".npmrc.pem"} {
		if n := len(byPath[p]); n != 1 {
			t.Errorf("findings for %q = %d, want 1", p, n)
		}
	}
	if len(findings) != 3 {
		t.Errorf("total findings = %d, want 3: %+v", len(findings), findings)
	}
}

// TestSecurityAnalyzer_FingerprintUnchanged guards baseline compatibility.
func TestSecurityAnalyzer_FingerprintUnchanged(t *testing.T) {
	findings := scanAndAnalyze(t, []string{".env", "server.pem", "id_rsa"})
	byPath := findingsByPath(findings)

	want := map[string]string{
		".env":       model.FingerprintStable("REP-SEC-001", ".env", 0, ".env"),
		"server.pem": model.FingerprintStable("REP-SEC-001", "server.pem", 0, ".pem"),
		"id_rsa":     model.FingerprintStable("REP-SEC-001", "id_rsa", 0, "id_rsa"),
	}
	for p, fp := range want {
		got := byPath[p]
		if len(got) != 1 {
			t.Fatalf("findings for %q = %d, want 1", p, len(got))
		}
		if got[0].Fingerprint != fp {
			t.Errorf("fingerprint for %q = %s, want %s", p, got[0].Fingerprint, fp)
		}
	}
}
