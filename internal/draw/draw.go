// This file selects random practice questions without replacement.
package draw

import (
	"fmt"
	"math/rand/v2"

	"prepdeck/internal/util"
)

// Select draws count distinct entries from the bank without changing its order.
func Select(questions []util.Question, count int) ([]util.Question, error) {
	if count < 1 || count > len(questions) {
		return nil, fmt.Errorf("cannot draw %d questions from a bank of %d", count, len(questions))
	}
	indices := rand.Perm(len(questions))
	selected := make([]util.Question, count)
	for i := range selected {
		selected[i] = questions[indices[i]]
	}
	return selected, nil
}
