package date

import (
	"testing"
	"time"
)

func TestParseMonthYear(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		wantYear  int
		wantMonth time.Month
		wantErr   bool
	}{
		{name: "valid", input: "07-2025", wantYear: 2025, wantMonth: time.July},
		{name: "valid with spaces", input: "  01-2020  ", wantYear: 2020, wantMonth: time.January},
		{name: "wrong order", input: "2025-07", wantErr: true},
		{name: "invalid month", input: "13-2025", wantErr: true},
		{name: "empty", input: "", wantErr: true},
		{name: "garbage", input: "abc", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseMonthYear(tt.input)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error for %q, got none", tt.input)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got.Year() != tt.wantYear || got.Month() != tt.wantMonth {
				t.Fatalf("got %d-%d, want %d-%d", got.Year(), got.Month(), tt.wantYear, tt.wantMonth)
			}
			if got.Day() != 1 {
				t.Fatalf("expected day normalized to 1, got %d", got.Day())
			}
		})
	}
}

func TestFormatMonthYear(t *testing.T) {
	in := time.Date(2025, time.July, 15, 10, 0, 0, 0, time.UTC)
	if got := FormatMonthYear(in); got != "07-2025" {
		t.Fatalf("got %q, want %q", got, "07-2025")
	}
}

func TestRoundTrip(t *testing.T) {
	parsed, err := ParseMonthYear("12-2030")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := FormatMonthYear(parsed); got != "12-2030" {
		t.Fatalf("round trip got %q, want %q", got, "12-2030")
	}
}
