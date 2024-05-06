package units

import (
	"math"
	"fmt"
	"strings"
)

const numDimensions = 9

// The names of the base units that a [SILinear] is made of.
var SILinearDimensionNames = []string{
	"s", "m", "kg", "K", "A", "mol", "cd", "rad", "b",
}

type SILinear struct {
	dimension [numDimensions]int16
	factor    float64
}

// [Product] multiplies all of the provided units and returns the result.
// If no units are provided, it returns the identity, [One].
func Product(units ...SILinear) SILinear {
	product := One
	for _, unit := range units {
		for d := range numDimensions {
			product.dimension[d] += unit.dimension[d]
		}
		product.factor *= unit.factor
	}
	return product
}

func (u SILinear) FromBase(value float64) float64 {
	return value / u.factor
}
func (u SILinear) ToBase(value float64) float64 {
	return value * u.factor
}
func (u SILinear) Base() EquatableUnit {
	return SILinear{u.dimension, 1.0}
}
func (u SILinear) Equals(other EquatableUnit) bool {
	if linearOther, ok := other.(SILinear); ok {
		return u == linearOther
	} else {
		return false
	}
}

// Multiplies u by the provided scalar, and returns the result.
func (u SILinear) ScaledBy(scalar float64) SILinear {
	return SILinear{dimension: u.dimension, factor: u.factor * scalar}
}

// Raises u to the provided exponent, and returns the result.
func (u SILinear) ToExponent(exponent int16) SILinear {
	var newDimension [numDimensions]int16
	for d := range numDimensions {
		newDimension[d] = u.dimension[d] * exponent
	}

	return SILinear{
		dimension: newDimension, factor: math.Pow(u.factor, float64(exponent)),
	}
}

// Divides u by dividend, and returns the result.
func (u SILinear) Per(dividend SILinear) SILinear {
	var newDimension [numDimensions]int16
	for d := range numDimensions {
		newDimension[d] = u.dimension[d] - dividend.dimension[d]
	}

	return SILinear{
		dimension: newDimension, factor: u.factor / dividend.factor,
	}
}

func (u SILinear) String() string {
	var exponentStrings []string
	for dimension, exponent := range u.dimension {
		if exponent != 0 {
			exponentString := fmt.Sprintf("%s^%d",
				SILinearDimensionNames[dimension], exponent)
			exponentStrings = append(exponentStrings, exponentString)
		}
	}

	combinedString := strings.Join(exponentStrings, " ")
	if u.factor != 1 {
		combinedString = fmt.Sprintf("%g %s", u.factor, combinedString)
	}
	return combinedString
}
