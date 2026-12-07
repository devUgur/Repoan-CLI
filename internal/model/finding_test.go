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
		{"info", Info, false},
		{"low", Low, false},
		{"medium", Medium, false},
		{"high", High, false},
		{"critical", Critical, false},
		{"warning", "", true},
		{"none", "", true},
		{"", "", true},
	}
	for _, tt := range tests {
		got, err := ParseSeverity(tt.input)
		if (err != nil) != tt.wantErr {
			t.Errorf("ParseSeverity(%q) error = %v, wantErr %v", tt.input, err, tt.wantErr)
		}
		if got != tt.want {
			t.Errorf("ParseSeverity(%q) got = %v, want %v", tt.input, got, tt.want)
		}
	}
}

func TestAtLeast(t *testing.T) {
	tests := []struct {
		s      Severity
		other  Severity
		want   bool
	}{
		// Reflexiv
		{"info", "info", true},
		{"low", "low", true},
		{"medium", "medium", true},
		{"high", "high", true},
		{"critical", "critical", true},
		// info < low < medium < high < critical (kleinerer Wert ist nicht >=)
		{"info", "low", false},
		{"low", "medium", false},
		{"medium", "high", false},
		{"high", "critical", false},
		// Umgekehrte Richtung (größerer Wert ist >=)
		{"low", "info", true},
		{"medium", "low", true},
		{"high", "medium", true},
		{"critical", "high", true},
		{"critical", "info", true},
	}
	for _, tt := range tests {
		if got := tt.s.AtLeast(tt.other); got != tt.want {
			t.Errorf("AtLeast(%q, %q) = %v, want %v", tt.s, tt.other, got, tt.want)
		}
	}
}
