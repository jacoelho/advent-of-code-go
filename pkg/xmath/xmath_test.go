package xmath

import (
	"math"
	"math/big"
	"testing"
)

func TestSqrtIsLargestRootNotAboveValue(t *testing.T) {
	for v := 0; v <= math.MaxInt8; v++ {
		r := int(Sqrt(int8(v)))
		if r*r > v || (r+1)*(r+1) <= v {
			t.Fatalf("Sqrt(int8(%d)) = %d", v, r)
		}
	}
	for v := 0; v <= math.MaxUint8; v++ {
		r := int(Sqrt(uint8(v)))
		if r*r > v || (r+1)*(r+1) <= v {
			t.Fatalf("Sqrt(uint8(%d)) = %d", v, r)
		}
	}
}

func TestSqrtMatchesBigIntNearLimitsAndSquares(t *testing.T) {
	values := []uint64{math.MaxUint64, math.MaxUint64 - 1, math.MaxInt64, math.MaxInt64 - 1}
	for _, r := range []uint64{1 << 16, 1<<32 - 1, 3037000499, 999999999} {
		values = append(values, r*r-1, r*r, r*r+1)
	}
	for _, v := range values {
		want := new(big.Int).Sqrt(new(big.Int).SetUint64(v)).Uint64()
		if got := Sqrt(v); got != want {
			t.Fatalf("Sqrt(uint64(%d)) = %d; want %d", v, got, want)
		}
		if v <= math.MaxInt64 {
			if got := Sqrt(int64(v)); uint64(got) != want {
				t.Fatalf("Sqrt(int64(%d)) = %d; want %d", v, got, want)
			}
		}
	}
}

func TestSqrtPanicsOnNegative(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("Sqrt(-1) did not panic")
		}
	}()
	Sqrt(-1)
}
