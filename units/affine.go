package units

// A unit whose values are a fixed number above the corresponding
// linear unit, such as Celsius or Fahrenheit.
type SIAffine struct {
	base SILinear
	// The value of zero of this unit in [base].
	zero float64
}

// Returns a new [SIAffine] the same size as base,
// but where 0 of this unit is equal to zero in the unit base.
// The two commonly used units that need this are:
//
//     Celsius := NewSIAffine(Kelvin, 273.15)     // 0 °C = 273.15 K
//     Fahrenheit := NewSIAffine(Rankine, 459.67) // 0 °F = 459.67 R
func NewSIAffine(base SILinear, zero float64) SIAffine {
	return SIAffine{base: base, zero: zero}
}

func (u SIAffine) FromBase(value float64) float64 {
	return value / u.base.factor - u.zero
}
func (u SIAffine) ToBase(value float64) float64 {
	return (value + u.zero) * u.base.factor
}
func (u SIAffine) Base() EquatableUnit {
	return SILinear{u.base.dimension, 1.0}
}

func (u SIAffine) ScaledBy(scalar float64) SIAffine {
	return SIAffine{base: u.base.ScaledBy(scalar), zero: u.zero}
}
