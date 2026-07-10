package http

import "testing"

func TestParseLimit(t *testing.T) {
	tests := []struct {
		in   string
		want int
	}{
		{"", defaultLimit},
		{"abc", defaultLimit},
		{"0", defaultLimit},
		{"-5", defaultLimit},
		{"10", 10},
		{"100", 100},
		{"500", maxLimit},
	}
	for _, tt := range tests {
		if got := parseLimit(tt.in); got != tt.want {
			t.Errorf("parseLimit(%q) = %d, want %d", tt.in, got, tt.want)
		}
	}
}

func TestParseOffset(t *testing.T) {
	tests := []struct {
		in   string
		want int
	}{
		{"", 0},
		{"abc", 0},
		{"-1", 0},
		{"5", 5},
	}
	for _, tt := range tests {
		if got := parseOffset(tt.in); got != tt.want {
			t.Errorf("parseOffset(%q) = %d, want %d", tt.in, got, tt.want)
		}
	}
}

func TestParseUserID(t *testing.T) {
	if v, err := parseUserID(""); err != nil || v != "" {
		t.Errorf("empty: got (%q, %v)", v, err)
	}
	if v, err := parseUserID(validUUID); err != nil || v != validUUID {
		t.Errorf("valid: got (%q, %v)", v, err)
	}
	if _, err := parseUserID("nope"); err == nil {
		t.Errorf("invalid uuid: expected error")
	}
}

func TestParsePeriod(t *testing.T) {
	if p, err := parsePeriod(""); err != nil || p != nil {
		t.Errorf("empty: got (%v, %v)", p, err)
	}
	if p, err := parsePeriod("07-2025"); err != nil || p == nil {
		t.Errorf("valid: got (%v, %v)", p, err)
	}
	if _, err := parsePeriod("bad"); err == nil {
		t.Errorf("invalid: expected error")
	}
}
