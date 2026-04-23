package utils

import "testing"

func TestShortUUID(t *testing.T) {
	t.Run("returns 8 characters", func(t *testing.T) {
		got := ShortUUID()
		if len(got) != 8 {
			t.Errorf("length = %d, want 8", len(got))
		}
	})

	t.Run("returns valid hex characters", func(t *testing.T) {
		got := ShortUUID()
		for i := range len(got) {
			c := got[i]

			isHex := (c >= 'a' && c <= 'f') || (c >= '0' && c <= '9')
			if !isHex {
				t.Errorf("char[%d] = %q is not a valid hex character", i, c)
			}
		}
	})

	t.Run("returns unique values", func(t *testing.T) {
		seen := make(map[string]bool)

		for range 100 {
			got := ShortUUID()
			if seen[got] {
				t.Errorf("duplicate UUID generated: %q", got)
			}

			seen[got] = true
		}
	})

	t.Run("is valid docker container name", func(t *testing.T) {
		got := ShortUUID()
		if len(got) == 0 {
			t.Fatal("empty string")
		}

		first := got[0]

		isAlphanumeric := (first >= 'a' && first <= 'f') || (first >= '0' && first <= '9')
		if !isAlphanumeric {
			t.Errorf("first char %q is not alphanumeric", first)
		}
	})
}
