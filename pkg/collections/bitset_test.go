package collections

import "testing"

func TestBitSetContainsOnlyAddedValuesAcrossWords(t *testing.T) {
	b := NewBitSet[uint32](130)
	added := []uint32{0, 63, 64, 129}
	for _, e := range added {
		b.Add(e)
	}
	for e := range uint32(130) {
		want := e == 0 || e == 63 || e == 64 || e == 129
		if got := b.Contains(e); got != want {
			t.Errorf("after adding %v, Contains(%d) = %v, want %v", added, e, got, want)
		}
	}
}

func TestBitSetRemoveClearsOnlyThatValue(t *testing.T) {
	b := NewBitSet[int](128)
	b.Add(63)
	b.Add(64)
	b.Add(65)
	b.Remove(64)
	b.Remove(100)
	for e, want := range map[int]bool{63: true, 64: false, 65: true, 100: false} {
		if got := b.Contains(e); got != want {
			t.Errorf("after adding 63, 64, 65 and removing 64, 100: Contains(%d) = %v, want %v", e, got, want)
		}
	}
}

func TestBitSetNegativeValuePanics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("Add(-1) did not panic")
		}
	}()
	NewBitSet[int](64).Add(-1)
}
