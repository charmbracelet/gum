package choose

import (
	"strings"
	"testing"
)

func TestSelectedIndexesValidation(t *testing.T) {
	// Out-of-range indexes fail before the UI starts.
	for _, idx := range []int{0, -1, 4, 99} {
		o := Options{
			Options:         []string{"Apple", "Banana", "Cherry"},
			SelectedIndexes: []int{idx},
		}
		err := o.Run()
		if err == nil || !strings.Contains(err.Error(), "out of range") {
			t.Errorf("index %d: expected out-of-range error, got %v", idx, err)
		}
	}
}
