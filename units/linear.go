package units

import (
	"fmt"
	"math"
)

type Linear struct {
	base Base
	size float64
}

// LinearSeqProduct returns the product of all of the provided units,
// or [One] if none are provided.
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

// Returns the product of u and multiplicand.
func (u Linear) Times(multiplicand Linear) Linear {
	return Linear{
		base: u.base.Times(multiplicand.base),
		size: u.size * multiplicand.size,
	}
}

// Divides u by dividend, and returns the result.
func (u Linear) Per(dividend Linear) Linear {
	return Linear{
		base: u.base.Per(dividend.base), size: u.size / dividend.size,
	}
}

// Size returns the size of u in terms of its base unit.
// For example, Kilometre.Size() returns 1000, assuming the base is metre.
// Every linear unit is equal to its base scaled by its size.
func (u Linear) Size() float64 {
	return u.size
}

func (u Linear) String() string {
	if u.size == 1.0 {
		return u.base.String()
	} else {
		return fmt.Sprintf("%g %s", u.size, u.base)
	}
}
