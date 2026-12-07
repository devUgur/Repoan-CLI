package model

// ... (unverändert)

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
        "info": 0,
        "low": 1,
        "medium": 2,
        "high": 3,
        "critical": 4,
    }
    return order[s] >= order[other]
}