package units

// A unit whose values are a fixed number above the corresponding
// linear unit, such as Celsius or Fahrenheit.
type Affine struct {
	base Linear
	// The value of zero of this unit in [base].
	zero float64
}

// Returns a new [Affine] the same size as base,
// but where 0 of this unit is equal to zero in the unit base.
// The two commonly used units that need this are:
//
//	Celsius := NewAffine(Kelvin, 273.15)     // 0 °C = 273.15 K
//	Fahrenheit := NewAffine(Rankine, 459.67) // 0 °F = 459.67 R
func NewAffine(base Linear, zero float64) Affine {
	return Affine{base: base, zero: zero}
}

func (u Affine) FromBase(value float64) float64 {
	return value/u.base.size - u.zero
}
func (u Affine) ToBase(value float64) float64 {
	return (value + u.zero) * u.base.size
}
func (u Affine) Base() Base {
	return u.base.Base()
}

func (u Affine) Equals(v Affine) bool {
	return u.base.Equals(v.base) && u.zero == v.zero
}
func (u Affine) ScaledBy(scalar float64) Affine {
	return Affine{base: u.base.ScaledBy(scalar), zero: u.zero}
}
