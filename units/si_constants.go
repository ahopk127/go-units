package units

var (
	Second   = NewBase("s")
	Metre    = NewBase("m")
	Kilogram = NewBase("kg")
	Kelvin   = NewBase("K")
	Ampere   = NewBase("A")
	Mole     = NewBase("mol")
	Candela  = NewBase("cd")
	Radian   = NewBase("rad")
	Bit      = NewBase("b")
)

// Some shorthands for easy unit construction
var (
	One     = Linear{}
	Newton  = LinearProduct(Kilogram, Metre, Second.ToExponent(-2))
	Joule   = LinearProduct(Newton, Metre)
	Coulomb = LinearProduct(Ampere, Second)
	Ohm     = Joule.Per(Coulomb).Per(Ampere)
	Byte    = Bit.ScaledBy(8)

	Celsius = NewAffine(Kelvin, 273.15)
)

// All of the SI prefixes
const (
	Deka   = 1e+1
	Hecto  = 1e+2
	Kilo   = 1e+3
	Mega   = 1e+6
	Giga   = 1e+9
	Tera   = 1e+12
	Peta   = 1e+15
	Exa    = 1e+18
	Zetta  = 1e+21
	Yotta  = 1e+24
	Ronna  = 1e+27
	Quetta = 1e+30

	Deci   = 1e-1
	Centi  = 1e-2
	Milli  = 1e-3
	Micro  = 1e-6
	Nano   = 1e-9
	Pico   = 1e-12
	Femto  = 1e-15
	Atto   = 1e-18
	Zepto  = 1e-21
	Yocto  = 1e-24
	Ronto  = 1e-27
	Quecto = 1e-30
)

// Binary prefixes, commonly used with bytes
const (
	_    = iota
	Kibi = 1 << (10 * iota)
	Mebi
	Gibi
	Tebi
	Pebi
	Exbi
	Zebi
	Yobi
)
