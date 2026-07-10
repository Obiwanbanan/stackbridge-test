package store

import (
	"strings"
	"testing"
	"time"
)

func TestFilterConditionsEmpty(t *testing.T) {
	conds, args, next := filterConditions("", "", nil, nil)
	if len(conds) != 0 || len(args) != 0 {
		t.Fatalf("expected no conditions, got conds=%v args=%v", conds, args)
	}
	if next != 1 {
		t.Fatalf("expected next placeholder 1, got %d", next)
	}
}

func TestFilterConditionsUserOnly(t *testing.T) {
	conds, args, next := filterConditions("some-uuid", "", nil, nil)
	if len(conds) != 1 || !strings.Contains(conds[0], "user_id = $1::uuid") {
		t.Fatalf("unexpected conds: %v", conds)
	}
	if len(args) != 1 || args[0] != "some-uuid" {
		t.Fatalf("unexpected args: %v", args)
	}
	if next != 2 {
		t.Fatalf("expected next placeholder 2, got %d", next)
	}
}

func TestFilterConditionsAll(t *testing.T) {
	to := time.Date(2025, time.December, 1, 0, 0, 0, 0, time.UTC)
	from := time.Date(2025, time.January, 1, 0, 0, 0, 0, time.UTC)

	conds, args, next := filterConditions("uuid", "Netflix", &to, &from)
	if len(conds) != 4 || len(args) != 4 {
		t.Fatalf("expected 4 conds/args, got conds=%v args=%v", conds, args)
	}
	if next != 5 {
		t.Fatalf("expected next placeholder 5, got %d", next)
	}

	joined := strings.Join(conds, " ")
	for _, want := range []string{"$1::uuid", "service_name = $2", "start_date <= $3", "$4"} {
		if !strings.Contains(joined, want) {
			t.Errorf("missing %q in %q", want, joined)
		}
	}
}
