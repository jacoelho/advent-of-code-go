package linear

import (
	"cmp"
	"math"
	"math/big"

	"github.com/jacoelho/advent-of-code-go/pkg/xmath"
)

// Rat is an immutable arbitrary-precision rational. Its zero value is zero.
// Compare values with Cmp.
type Rat struct {
	_           [0]func()
	numerator   int64
	denominator int64    // Zero denotes 1; otherwise >1 and coprime with numerator.
	value       *big.Rat // Used only when a reduced numerator or denominator does not fit int64.
}

func integerRat(value int64) Rat { return Rat{numerator: value} }

// NewRat returns num/den. It panics if den is zero.
func NewRat(num, den int64) Rat {
	if den == 1 {
		return integerRat(num)
	}
	return newFraction(num, den)
}

func newFraction(num, den int64) Rat {
	if den == 0 {
		panic("division by zero")
	}
	if num == 0 {
		return Rat{}
	}
	if num == math.MinInt64 && den == -1 {
		return ratFromOwned(big.NewRat(num, den))
	}
	remainder := num % den
	if remainder == 0 {
		return integerRat(num / den)
	}
	numerator, denominator := magnitude(num), magnitude(den)
	divisor := gcdMagnitudes(denominator, magnitude(remainder))
	numerator /= divisor
	denominator /= divisor
	negative := (num < 0) != (den < 0)
	if denominator > math.MaxInt64 {
		return ratFromOwned(big.NewRat(num, den))
	}
	if numerator > math.MaxInt64 {
		if !negative {
			return ratFromOwned(big.NewRat(num, den))
		}
		return Rat{numerator: math.MinInt64, denominator: int64(denominator)}
	}
	integer := int64(numerator)
	if negative {
		integer = -integer
	}
	return Rat{numerator: integer, denominator: int64(denominator)}
}

func magnitude(value int64) uint64 {
	if value >= 0 {
		return uint64(value)
	}
	if value == math.MinInt64 {
		return 1 << 63
	}
	return uint64(-value)
}

func gcdMagnitudes(a, b uint64) uint64 {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

// NewInteger returns value as a Rat. It snapshots value; later mutations cannot change the rational.
func NewInteger(value *big.Int) Rat {
	if value.IsInt64() {
		return integerRat(value.Int64())
	}
	return Rat{value: new(big.Rat).SetInt(value)}
}

// ratFromOwned takes a fresh result; no mutable aliases may survive this call.
func ratFromOwned(value *big.Rat) Rat {
	if value.Num().IsInt64() && value.Denom().IsInt64() {
		result := integerRat(value.Num().Int64())
		if denominator := value.Denom().Int64(); denominator != 1 {
			result.denominator = denominator
		}
		return result
	}
	return Rat{value: value}
}

func (r Rat) rational(scratch *big.Rat) *big.Rat {
	if r.value != nil {
		return r.value
	}
	if r.denominator == 0 {
		return scratch.SetInt64(r.numerator)
	}
	return scratch.SetFrac64(r.numerator, r.denominator)
}

func (r Rat) compactDenominator() int64 {
	if r.denominator == 0 {
		return 1
	}
	return r.denominator
}

// commonNumerators requires two compact values and checks intermediate products.
func (r Rat) commonNumerators(other Rat) (left, right, denominator int64, ok bool) {
	a, b := r.compactDenominator(), other.compactDenominator()
	if a == b {
		return r.numerator, other.numerator, a, true
	}
	divisor := xmath.GCD(a, b)
	left, ok = xmath.CheckedMul(r.numerator, b/divisor)
	if !ok {
		return 0, 0, 0, false
	}
	right, ok = xmath.CheckedMul(other.numerator, a/divisor)
	if !ok {
		return 0, 0, 0, false
	}
	denominator, ok = xmath.CheckedMul(a, b/divisor)
	return left, right, denominator, ok
}

// Add returns r + other.
func (r Rat) Add(other Rat) Rat {
	if r.value == nil && other.value == nil && r.denominator == 0 && other.denominator == 0 {
		if result, ok := xmath.CheckedAdd(r.numerator, other.numerator); ok {
			return integerRat(result)
		}
	}
	if r.IsZero() {
		return other
	}
	if other.IsZero() {
		return r
	}
	if r.value == nil && other.value == nil && (r.denominator != 0 || other.denominator != 0) {
		if left, right, denominator, ok := r.commonNumerators(other); ok {
			if result, ok := xmath.CheckedAdd(left, right); ok {
				return NewRat(result, denominator)
			}
		}
	}
	var left, right big.Rat
	return ratFromOwned(new(big.Rat).Add(r.rational(&left), other.rational(&right)))
}

// Sub returns r - other.
func (r Rat) Sub(other Rat) Rat {
	if r.value == nil && other.value == nil && r.denominator == 0 && other.denominator == 0 {
		if result, ok := xmath.CheckedSub(r.numerator, other.numerator); ok {
			return integerRat(result)
		}
	}
	if other.IsZero() {
		return r
	}
	if r.IsZero() {
		return other.Neg()
	}
	if r.value == nil && other.value == nil && (r.denominator != 0 || other.denominator != 0) {
		if left, right, denominator, ok := r.commonNumerators(other); ok {
			if result, ok := xmath.CheckedSub(left, right); ok {
				return NewRat(result, denominator)
			}
		}
	}
	var left, right big.Rat
	return ratFromOwned(new(big.Rat).Sub(r.rational(&left), other.rational(&right)))
}

// Mul returns r × other.
func (r Rat) Mul(other Rat) Rat {
	if r.value == nil && other.value == nil && r.denominator == 0 && other.denominator == 0 {
		if numerator, ok := xmath.CheckedMul(r.numerator, other.numerator); ok {
			return integerRat(numerator)
		}
	}
	if r.IsZero() || other.IsZero() {
		return Rat{}
	}
	if r.value == nil && r.denominator == 0 && r.numerator == 1 {
		return other
	}
	if other.value == nil && other.denominator == 0 && other.numerator == 1 {
		return r
	}
	if r.value == nil && other.value == nil && (r.denominator != 0 || other.denominator != 0) {
		if numerator, ok := xmath.CheckedMul(r.numerator, other.numerator); ok {
			if denominator, ok := xmath.CheckedMul(r.compactDenominator(), other.compactDenominator()); ok {
				return NewRat(numerator, denominator)
			}
		}
	}
	var left, right big.Rat
	return ratFromOwned(new(big.Rat).Mul(r.rational(&left), other.rational(&right)))
}

// Div returns r / other. It panics if other is zero.
func (r Rat) Div(other Rat) Rat {
	if other.IsZero() {
		panic("division by zero")
	}
	if r.value == nil && other.value == nil && r.denominator == 0 && other.denominator == 0 {
		return NewRat(r.numerator, other.numerator)
	}
	if r.IsZero() {
		return Rat{}
	}
	if other.value == nil && other.denominator == 0 && other.numerator == 1 {
		return r
	}
	if r.value == nil && other.value == nil {
		if numerator, ok := xmath.CheckedMul(r.numerator, other.compactDenominator()); ok {
			if denominator, ok := xmath.CheckedMul(r.compactDenominator(), other.numerator); ok {
				return NewRat(numerator, denominator)
			}
		}
	}
	var left, right big.Rat
	return ratFromOwned(new(big.Rat).Quo(r.rational(&left), other.rational(&right)))
}

// Neg returns -r.
func (r Rat) Neg() Rat {
	if r.value == nil && r.numerator != math.MinInt64 {
		return Rat{numerator: -r.numerator, denominator: r.denominator}
	}
	var scratch big.Rat
	return ratFromOwned(new(big.Rat).Neg(r.rational(&scratch)))
}

// IsZero reports whether r is zero.
func (r Rat) IsZero() bool {
	return r.value == nil && r.numerator == 0
}

// IsInt reports whether r is an integer.
func (r Rat) IsInt() bool {
	if r.value == nil {
		return r.denominator == 0
	}
	return r.value.IsInt()
}

// Sign returns -1, 0 or +1 as r is negative, zero or positive.
func (r Rat) Sign() int {
	if r.value == nil {
		return cmp.Compare(r.numerator, 0)
	}
	return r.value.Sign()
}

// Cmp returns -1, 0 or +1 as r is less than, equal to or greater than other.
func (r Rat) Cmp(other Rat) int {
	if r.value == nil && other.value == nil {
		if r.denominator == other.denominator {
			return cmp.Compare(r.numerator, other.numerator)
		}
		if left, ok := xmath.CheckedMul(r.numerator, other.compactDenominator()); ok {
			if right, ok := xmath.CheckedMul(other.numerator, r.compactDenominator()); ok {
				return cmp.Compare(left, right)
			}
		}
	}
	var left, right big.Rat
	return r.rational(&left).Cmp(other.rational(&right))
}

// Numerator returns an independent copy of the reduced numerator.
func (r Rat) Numerator() *big.Int {
	if r.value == nil {
		return big.NewInt(r.numerator)
	}
	return new(big.Int).Set(r.value.Num())
}

// Denominator returns an independent copy of the positive reduced denominator.
func (r Rat) Denominator() *big.Int {
	if r.value == nil {
		return big.NewInt(r.compactDenominator())
	}
	return new(big.Int).Set(r.value.Denom())
}
