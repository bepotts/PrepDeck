// This file verifies random drawing without replacement or changes to the source bank.
package draw_test

import (
	"testing"

	"prepdeck/internal/draw"
	"prepdeck/internal/util"
)

// TestSelect checks distinct results, source preservation, and invalid counts.
func TestSelect(t *testing.T) {
	bank := []util.Question{{ID: "a"}, {ID: "b"}, {ID: "c"}}
	selected, err := draw.Select(bank, 3)
	if err != nil {
		t.Fatal(err)
	}
	seen := make(map[string]bool)
	for _, q := range selected {
		if seen[q.ID] {
			t.Fatalf("duplicate question %q", q.ID)
		}
		seen[q.ID] = true
	}
	if len(selected) != 3 || bank[0].ID != "a" || bank[1].ID != "b" || bank[2].ID != "c" {
		t.Fatal("unexpected draw size or modified bank")
	}
	for _, count := range []int{-1, 0, 4} {
		if _, err := draw.Select(bank, count); err == nil {
			t.Fatalf("expected error for count %d", count)
		}
	}
}
