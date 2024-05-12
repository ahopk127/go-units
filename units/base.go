package units

import (
	"fmt"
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
