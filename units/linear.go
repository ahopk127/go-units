package units

const numDimensions = 9

type SILinearUnit struct {
	dimension [numDimensions]int16
	factor    float64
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

// temporary!
func NewLinear(dimension [9]int16, factor float64) SILinearUnit {
	return SILinearUnit{dimension, factor}
}
