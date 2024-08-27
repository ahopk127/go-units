package units

import (
	"fmt"
	"iter"
	"maps"
	"strings"
)

// Base represents the dimension of a unit as a product of fundamental units.
// Iff two units have the same Base, they can be converted.
// Otherwise, it's like converting metres to seconds!
type Base struct {
	factorExponents map[string]int16
}

func NewBase(name string) Linear {
	exponents := make(map[string]int16)
	exponents[name] = 1
	return Linear{base: Base{exponents}, size: 1.0}
}

// Generates a [Base] from a map mapping factors to exponents,
// as in [Base.FactorExponents].
func ExponentsToBase(factorExponents map[string]int16) Base {
	return Base{maps.Clone(factorExponents)}
}

// BaseProduct returns the product of all of the provided bases,
// or the empty base if none are provided.
func BaseProduct(bases ...Base) Base {
	productExponents := make(map[string]int16)
	for _, base := range bases {
		for factor, exponent := range base.factorExponents {
			productExponents[factor] += exponent
		}
	}
	return Base{productExponents}
}

func (b Base) Equals(other Base) bool {
	return maps.Equal(b.factorExponents, other.factorExponents)
}

// AsLinear returns the [Linear] equivalent to b.
func (b Base) AsLinear() Linear {
	return Linear{base: b, size: 1.0}
}

// Raises b to the provided exponent, and returns the result.
func (b Base) ToExponent(exponent int16) Base {
	newExponents := make(map[string]int16, len(b.factorExponents))
	for factor, bExponent := range b.factorExponents {
		newExponents[factor] = exponent * bExponent
	}
	return Base{newExponents}
}

// Divides b by dividend, and returns the result.
func (b Base) Per(dividend Base) Base {
	newExponents := maps.Clone(b.factorExponents)
	for factor, exponent := range dividend.factorExponents {
		newExponents[factor] -= exponent
	}
	return Base{newExponents}
}

// Returns the product of b and multiplicand.
func (b Base) Times(multiplicand Base) Base {
	newExponents := maps.Clone(b.factorExponents)
	for factor, exponent := range multiplicand.factorExponents {
		newExponents[factor] += exponent
	}
	return Base{newExponents}
}

func (b Base) String() string {
	var exponentStrings []string
	for factor, exponent := range b.factorExponents {
		if exponent != 0 {
			exponentString := fmt.Sprintf("%s^%d", factor, exponent)
			exponentStrings = append(exponentStrings, exponentString)
		}
	}

	return strings.Join(exponentStrings, " ")
}

// FactorExponents returns a sequence of pairs,
// where each pair is a factor (e.g. metre) and an exponent.
// Only factors with nonzero exponents are included.
// Exponentiating each factor to its exponent then multiplying the results
// yields this unit.
func (b Base) FactorExponents() iter.Seq2[string, int16] {
	return func(yield func(string, int16) bool) {
		for factor, exponent := range b.factorExponents {
			if exponent != 0 && !yield(factor, exponent) {
				return
			}
		}
	}
}

// Exponent returns the exponent for the provided factor.
// If the argument is not present in the map, zero will be returned.
func (b Base) Exponent(factor string) int16 {
	return b.factorExponents[factor]
}
