package units

func baseUnit(dimensionNum int) SILinear {
	var dimension [numDimensions]int16
	dimension[dimensionNum] = 1
	return SILinear{dimension: dimension, factor: 1.0}
}

var (
	Second   = baseUnit(0)
	Metre    = baseUnit(1)
	Kilogram = baseUnit(2)
	Kelvin   = baseUnit(3)
	Ampere   = baseUnit(4)
	Mole     = baseUnit(5)
	Candela  = baseUnit(6)
	Radian   = baseUnit(7)
	Bit      = baseUnit(8)
)

// Some shorthands for easy unit construction
var (
	One     = SILinear{dimension: [numDimensions]int16{}, factor: 1.0}
	Newton  = Product(Kilogram, Metre, Second.ToExponent(-2))
	Joule   = Product(Newton, Metre)
	Coulomb = Product(Ampere, Second)
	Ohm     = Joule.Per(Coulomb).Per(Ampere)
	Byte    = Bit.ScaledBy(8)

	Celsius = NewSIAffine(Kelvin, 273.15)
)

// All of the SI prefixes
const (
	Deka = 1e+1
	Hecto = 1e+2
	Kilo = 1e+3
	Mega = 1e+6
	Giga = 1e+9
	Tera = 1e+12
	Peta = 1e+15
	Exa = 1e+18
	Zetta = 1e+21
	Yotta = 1e+24
	Ronna = 1e+27
	Quetta = 1e+30

	Deci = 1e-1
	Centi = 1e-2
	Milli = 1e-3
	Micro = 1e-6
	Nano = 1e-9
	Pico = 1e-12
	Femto = 1e-15
	Atto = 1e-18
	Zepto = 1e-21
	Yocto = 1e-24
	Ronto = 1e-27
	Quecto = 1e-30
)

// Binary prefixes, commonly used with bytes
const (
	_ = iota
	Kibi = 1 << (10 * iota)
	Mebi
	Gibi
	Tebi
	Pebi
	Exbi
	Zebi
	Yobi
)
