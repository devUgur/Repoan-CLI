package analyze_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/repoan/repoan/internal/model"
	"github.com/repoan/repoan/internal/analyze"
	// Assume necessary imports for scan and FingerprintStable exist or are mocked
	"path/to/scan"
)

func TestRuleRepSec001(t *testing.T) {
	// Setup temporary directory structure as per requirements
	tempDir := t.TempDir()

	// Fixtures generating 0 findings
	fixturesZero := []string{
		"product.env.example",
		"product.env.sample",
		"id_rsa.pub",
		"secrets.pem/", // Directory with secret-name
	}
	// Fixtures generating exactly 1 finding
	fixturesOne := []string{
		".env",
		"id_rsa",
		"server.pem",
	}

	// Create required files/directories in tempDir
	for _, path := range fixturesZero {
		if filepath.HasSuffix(path, "/") {
			os.MkdirAll(filepath.Join(tempDir, path), 0755)
		} else {
			os.WriteFile(filepath.Join(tempDir, path), []byte("content"), 0644)
		}
	}
	for _, path := range fixturesOne {
		os.WriteFile(filepath.Join(tempDir, path), []byte("content"), 0644)
	}

	// Mock Snapshot creation using scan.Scan
	snap, err := scan.Scan(tempDir) // Assume scan.Scan returns *model.Snapshot
	if err != nil {
		t.Fatalf("Failed to create snapshot: %v", err)
	}

	analyzer := &analyze.SecurityAnalyzer{}
	findings, err := analyzer.Analyze(nil, snap)
	if err != nil {
		t.Fatalf("Analyzer failed: %v", err)
	}

	// --- Acceptance Criteria Checks ---

	// 1. Fixtures generating 0 findings
	for _, path := range fixturesZero {
		if containsPath(findings, path) {
			t.Errorf("Expected 0 findings for %s, but found one.", path)
		}
	}

	// 2. Fixtures generating exactly 1 finding with correct attributes
	for _, path := range fixturesOne {
		found := false
		for _, f := range findings {
			if f.Path == path && f.RuleID == "REP-SEC-001" && f.Severity == model.SevHigh {
				found = true
				// Check fingerprint stability for .env
				if path == ".env" {
					expectedFP := model.FingerprintStable("REP-SEC-001", path, 0, ".env")
					if f.Fingerprint != expectedFP {
						t.Errorf("Fingerprint for .env mismatch. Expected %s, Got %s", expectedFP, f.Fingerprint)
					}
				}
				break
			}
		}
		if !found {
			t.Errorf("Expected exactly one finding for %s with correct RuleID/Severity, but found none.", path)
		}
	}

	// 3. Directory with secret-name generates no finding (checked in criterion 1)
	// 4. One file -> exactly one finding (checked by logic and assertion loop)

	// 5. Check total findings (should be exactly 3)
	if len(findings) != 3 {
		t.Errorf("Expected exactly 3 findings, got %d", len(findings))
	}

	// 6. npm run check is green (Requires setup in package.json, deferred until later)
}

func containsPath(findings []model.Finding, path string) bool {
	for _, f := range findings {
		if f.Path == path {
			return true
		}
	}
	return false
}
