package storage

import "testing"

func TestRandString(t *testing.T) {
	s := randString(16)
	if len(s) != 16 {
		t.Errorf("expected length 16, got %d", len(s))
	}

	for _, r := range s {
		valid := (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9')
		if !valid {
			t.Errorf("unexpected character in randString: %c", r)
		}
	}
}

func TestRandStringUniqueness(t *testing.T) {
	seen := make(map[string]bool)
	for i := 0; i < 100; i++ {
		s := randString(8)
		if seen[s] {
			t.Errorf("duplicate randString generated: %s", s)
		}
		seen[s] = true
	}
}
