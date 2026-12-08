package analyze

import (
	"context"
	"path/filepath"
	"strings"

	"github.com/repoan/repoan/internal/model"
)

// SecurityAnalyzer implements the security analysis logic.
type SecurityAnalyzer struct{}

func (s *SecurityAnalyzer) Name() string {
	return "security"
}

func (s *SecurityAnalyzer) Analyze(ctx context.Context, snap *model.Snapshot) ([]model.Finding, error) {
	var findings []model.Finding

	// Patterns are only used for reference/context but exact matching is used for detection.
	sensitivePatterns := []string{
		".env",
		".pem",
		"id_rsa",
		"id_dsa",
		".pypirc",
		".npmrc",
	}

	for _, file := range snap.Files {
		findings = append(findings, s.analyzeRecursive(file, sensitivePatterns)...)
	}

	return findings, nil
}

func (s *SecurityAnalyzer) analyzeRecursive(file *model.FileItem, sensitivePatterns []string) []model.Finding {
	var findings []model.Finding

	if file.IsDir() {
		// Directories don't generate findings, only recurse.
		for _, child := range file.Children {
			findings = append(findings, s.analyzeRecursive(child, sensitivePatterns)...)
		}
		return findings
	}

	// File analysis: enforce one finding max and exact matching
	baseName := filepath.Base(file.Name)
	var matchedPattern string

	// 1. Exact base name match
	if baseName == ".env" || baseName == "id_rsa" || baseName == "id_dsa" || baseName == ".pypirc" || baseName == ".npmrc" {
		matchedPattern = baseName
	} else if filepath.Ext(file.Name) == ".pem" {
		// 2. .pem check
		matchedPattern = ".pem"
	}

	if matchedPattern != "" {
		finding := model.Finding{
			RuleID:      "REP-SEC-001",
			Title:       "Sensitive File Detected",
			Message:     "A file that may contain credentials or sensitive information was found.",
			Path:        file.Path,
			Severity:    model.SevHigh,
			Category:    model.CatSecurity,
			Remediation: "Remove sensitive files from the repository and use environment variables or a secret manager.",
		}

		// Ensure .env uses the specific stable fingerprint, others use their match
		if baseName == ".env" {
			finding.Fingerprint = model.FingerprintStable("REP-SEC-001", file.Path, 0, ".env")
		} else {
			finding.Fingerprint = model.FingerprintStable("REP-SEC-001", file.Path, 0, matchedPattern)
		}

		findings = append(findings, finding)
		return findings // Stop after the first (and only) finding for this file
	}

	// No sensitive pattern matched, recurse to children
	for _, child := range file.Children {
		findings = append(findings, s.analyzeRecursive(child, sensitivePatterns)...)
	}
	return findings
}