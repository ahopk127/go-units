package units

import (
	"math"
	"fmt"
	"strings"
)

const numDimensions = 9

// The names of the base units that a [SILinearUnit] is made of.
var SILinearDimensionNames = []string{
	"s", "m", "kg", "K", "A", "mol", "cd", "rad", "b",
}

type SILinearUnit struct {
	dimension [numDimensions]int16
	factor    float64
}

// [Product] multiplies all of the provided units and returns the result.
// If no units are provided, it returns the identity, [One].
func Product(units ...SILinearUnit) SILinearUnit {
	product := One
	for _, unit := range units {
		for d := range numDimensions {
			product.dimension[d] += unit.dimension[d]
		}
		product.factor *= unit.factor
	}
	return product
}

func (u SILinearUnit) FromBase(value float64) float64 {
	return value / u.factor
}
func (u SILinearUnit) ToBase(value float64) float64 {
	return value * u.factor
}
func (u SILinearUnit) Base() EquatableUnit {
	return SILinearUnit{u.dimension, 1.0}
}
func (u SILinearUnit) Equals(other EquatableUnit) bool {
	if linearOther, ok := other.(SILinearUnit); ok {
		return u == linearOther
	} else {
		return false
	}
}

// Multiplies u by the provided scalar, and returns the result.
func (u SILinearUnit) ScaledBy(scalar float64) SILinearUnit {
	return SILinearUnit{dimension: u.dimension, factor: u.factor * scalar}
}

// Raises u to the provided exponent, and returns the result.
func (u SILinearUnit) ToExponent(exponent int16) SILinearUnit {
	var newDimension [numDimensions]int16
	for d := range numDimensions {
		newDimension[d] = u.dimension[d] * exponent
	}

	return SILinearUnit{
		dimension: newDimension, factor: math.Pow(u.factor, float64(exponent)),
	}
}

// Divides u by dividend, and returns the result.
func (u SILinearUnit) Per(dividend SILinearUnit) SILinearUnit {
	var newDimension [numDimensions]int16
	for d := range numDimensions {
		newDimension[d] = u.dimension[d] - dividend.dimension[d]
	}

	return SILinearUnit{
		dimension: newDimension, factor: u.factor / dividend.factor,
	}
}

func (u SILinearUnit) String() string {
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
