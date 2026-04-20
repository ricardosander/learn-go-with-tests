package iteration

import (
	"testing"
)

func TestRepeat(t *testing.T) {
	t.Run("Repeat with default repeatitaion", func(t *testing.T) {
		wanted := Repeat("a", 0)
		expected := "aaaaa"

		if wanted != expected {
			t.Errorf("expected %q but got %q", expected, wanted)
		}
	})
	t.Run("Repeat with seven repeatitaion", func(t *testing.T) {
		wanted := Repeat("a", 7)
		expected := "aaaaaaa"

		if wanted != expected {
			t.Errorf("expected %q but got %q", expected, wanted)
		}
	})
}

func BenchmarkRepeat(b *testing.B) {
	for b.Loop() {
		Repeat("a", 0)
	}
}
