package analyze

import (
	"context"
	"path/filepath"

	"github.com/repoan/repoan/internal/model"
)

// sensitiveBaseNames are file names that REP-SEC-001 reports on an exact
// match of the base name. Variants such as ".env.example" or "id_rsa.pub"
// are intentionally not matched.
var sensitiveBaseNames = map[string]struct{}{
	".env":    {},
	"id_rsa":  {},
	"id_dsa":  {},
	".pypirc": {},
	".npmrc":  {},
}

// sensitiveExtensions are file extensions that REP-SEC-001 reports,
// compared against filepath.Ext of the base name.
var sensitiveExtensions = map[string]struct{}{
	".pem": {},
}

// SecurityAnalyzer implements rule REP-SEC-001 (sensitive files).
//
// A file is reported when its base name is exactly one of .env, id_rsa,
// id_dsa, .pypirc or .npmrc, or when its extension is .pem. Directories are
// never reported (their children are still analyzed), and each file yields
// at most one finding.
type SecurityAnalyzer struct{}

func (s *SecurityAnalyzer) Name() string {
	return "security"
}

func (s *SecurityAnalyzer) Analyze(ctx context.Context, snap *model.Snapshot) ([]model.Finding, error) {
	var findings []model.Finding

	for _, file := range snap.Files {
		findings = append(findings, s.analyzeRecursive(file)...)
	}

	return findings, nil
}

func (s *SecurityAnalyzer) analyzeRecursive(file *model.FileItem) []model.Finding {
	if file == nil {
		return nil
	}

	if file.IsDir {
		var findings []model.Finding
		for _, child := range file.Children {
			findings = append(findings, s.analyzeRecursive(child)...)
		}
		return findings
	}

	pattern, ok := matchSensitive(file.Name)
	if !ok {
		return nil
	}

	finding := model.Finding{
		RuleID:      "REP-SEC-001",
		Title:       "Sensitive File Detected",
		Message:     "A file that may contain credentials or sensitive information was found.",
		Path:        file.Path,
		Severity:    model.SevHigh,
		Category:    model.CatSecurity,
		Remediation: "Remove sensitive files from the repository and use environment variables or a secret manager.",
	}
	// The stable key is the matched pattern, as before, so existing baselines stay valid.
	finding.Fingerprint = model.FingerprintStable(finding.RuleID, finding.Path, 0, pattern)

	return []model.Finding{finding}
}

// matchSensitive reports whether name is a sensitive file name and returns
// the matched pattern. Exact base names take precedence over extensions, so
// a file produces exactly one match.
func matchSensitive(name string) (string, bool) {
	base := filepath.Base(name)
	if _, ok := sensitiveBaseNames[base]; ok {
		return base, true
	}
	ext := filepath.Ext(base)
	if _, ok := sensitiveExtensions[ext]; ok {
		return ext, true
	}
	return "", false
}
