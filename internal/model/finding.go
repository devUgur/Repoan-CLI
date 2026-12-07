package model

import (
    "errors"
)

type Severity string

const (
    Info     Severity = "info"
    Low      Severity = "low"
    Medium   Severity = "medium"
    High     Severity = "high"
    Critical Severity = "critical"
)

func ParseSeverity(s string) (Severity, error) {
    switch s {
    case "info", "low", "medium", "high", "critical":
        return Severity(s), nil
    default:
        return "", errors.New("invalid severity")
    }
}

func (s Severity) AtLeast(other Severity) bool {
    // info < low < medium < high < critical
    order := map[Severity]int{
        Info:     0,
        Low:      1,
        Medium:   2,
        High:     3,
        Critical: 4,
    }
    return order[s] >= order[other]
}