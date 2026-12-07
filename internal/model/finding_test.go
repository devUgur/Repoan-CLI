package model

import (
    "testing"
)

func TestParseSeverity(t *testing.T) {
    tests := []struct {
        input    string
        want     Severity
        wantErr bool
    }{
        {"info", "info", false},
        {"low", "low", false},
        {"medium", "medium", false},
        {"high", "high", false},
        {"critical", "critical", false},
        {"warning", "", true},
        {"none", "", true},
        {"", "", true},
    }
    for _, tt := range tests {
        got, err := ParseSeverity(tt.input)
        if (err != nil) != tt.wantErr {
            t.Errorf("ParseSeverity() error = %v, wantErr %v", err, tt.wantErr)
            return
        }
        if got != tt.want {
            t.Errorf("ParseSeverity() got = %v, want %v", got, tt.want)
        }
    }
}

func TestAtLeast(t *testing.T) {
    tests := []struct {
        s      Severity
        other Severity
        want  bool
    }{
        {"info", "info", true},
        {"low", "low", true},
        {"medium", "medium", true},
        {"high", "high", true},
        {"critical", "critical", true},
        {"info", "low", false},
        {"low", "medium", false},
        {"medium", "high", false},
        {"high", "critical", false},
    }
    for _, tt := range tests {
        if got := tt.s.AtLeast(tt.other); got != tt.want {
            t.Errorf("AtLeast() = %v, want %v", got, tt.want)
        }
    }
}