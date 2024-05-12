package units

import (
	"fmt"
	"math"
)

type Linear struct {
	base Base
	size float64
}

// [Product] multiplies all of the provided units and returns the result.
// If no units are provided, it returns the identity, [One].
func LinearProduct(units ...Linear) Linear {
	productSize := 1.0
	bases := make([]Base, len(units))
	for i, unit := range units {
		productSize *= unit.size
		bases[i] = unit.base
	}
	return Linear{base: BaseProduct(bases...), size: productSize}
}

func (u Linear) FromBase(value float64) float64 {
	return value / u.size
}
func (u Linear) ToBase(value float64) float64 {
	return value * u.size
}
func (u Linear) Base() Base {
	return u.base
}
func (u Linear) Equals(other Linear) bool {
	return u.base.Equals(other.base) && u.size == other.size
}

// Multiplies u by the provided scalar, and returns the result.
func (u Linear) ScaledBy(scalar float64) Linear {
	return Linear{base: u.base, size: u.size * scalar}
}

// Raises u to the provided exponent, and returns the result.
func (u Linear) ToExponent(exponent int16) Linear {
	return Linear{
		base: u.base.ToExponent(exponent),
		size: math.Pow(u.size, float64(exponent)),
	}
}

// Divides u by dividend, and returns the result.
func (u Linear) Per(dividend Linear) Linear {
	return Linear{
		base: u.base.Per(dividend.base), size: u.size / dividend.size,
	}
}

func (u Linear) String() string {
	if u.size == 1.0 {
		return u.base.String()
	} else {
		return fmt.Sprintf("%g %s", u.size, u.base)
	}
}
