package units

import (
	"errors"
	"fmt"
	"iter"
	"math"
	"maps"
	"strconv"
	"strings"
)

type ErrUnitNotFound string

func (e ErrUnitNotFound) Error() string {
	return fmt.Sprintf("Unit %q not found in this database.", string(e))
}

type ErrPrefixNotFound string

func (e ErrPrefixNotFound) Error() string {
	return fmt.Sprintf("Prefix %q not found in this database.", string(e))
}

type ErrNotLinear string

func (e ErrNotLinear) Error() string {
	return fmt.Sprintf("Unit %q was found, but it's not linear.", string(e))
}

var ErrNilDatabase = errors.New("Cannot get units from nil database.")

const (
	fractionSeparator = "/"
	exponentSeparator = "^"
)

// A database that stores units and retrieves them by name.
// The zero value is a usable empty database.
type Database struct {
	units    map[string]Unit
	prefixes map[string]float64
}

func (db *Database) GetUnit(name string) (Unit, bool) {
	if db == nil {
		return nil, false
	}

	return db.getUnitOrNumber(name)
}

// Finds the linear unit with this name.
// There are also other ways this function gets units:
// - A valid float string will return the [SILinear] One.ScaledBy(name).
// - "a/b" returns a.Per(b) as long as both are linear.
// - "a^b" returns a.ToExponent(b) as long as a is linear and b is an integer.
// - "a b c ..." returns Product(a, b, c, ...).
//   All of the arguments must be linear, but they are allowed to be other
//   expressions in the form "a/b" or "a^b".
// The '/' and '^' MUST NOT be surrounded by spaces.
func (db *Database) ParseLinear(expression string) (SILinear, error) {
	if parts := strings.Fields(expression); len(parts) > 1 {
		return db.getProduct(parts)
	}

	if aName, bName, ok := strings.Cut(expression, fractionSeparator); ok {
		return db.getFraction(aName, bName)
	}

	if baseName, expStr, ok := strings.Cut(expression, exponentSeparator); ok {
		return db.getExponent(baseName, expStr)
	}

	return db.getLinear(expression)
}

func (db *Database) getUnitOrNumber(name string) (Unit, bool) {
	if unit, ok := db.units[name]; ok {
		return unit, true
	}

	if number, err := strconv.ParseFloat(name, 64); err == nil {
		return SILinear{factor: number}, true
	}

	for i := len(name) - 1; i > 0; i-- {
		if unit, found := db.tryPrefix(name[:i], name[i:]); found {
			return unit, true
		}
	}

	return nil, false
}

func (db *Database) tryPrefix(prefixName, unitName string) (Unit, bool) {
	prefix, found := db.GetPrefix(prefixName)
	if !found {
		return nil, false
	}

	unit, found := db.getUnitOrNumber(unitName)
	if !found {
		return nil, false
	}

	switch scalable := unit.(type) {
	case SILinear:
		return scalable.ScaledBy(prefix), true
	case SIAffine:
		return scalable.ScaledBy(prefix), true
	default:
		return nil, false
	}
}

func (db *Database) getLinear(name string) (SILinear, error) {
	unit, found := db.getUnitOrNumber(name)
	if !found {
		return SILinear{}, ErrUnitNotFound(name)
	}

	unitLinear, isLinear := unit.(SILinear)
	if !isLinear {
		return SILinear{}, ErrNotLinear(name)
	}

	return unitLinear, nil
}

func (db *Database) getExponent(baseName, exponentString string) (SILinear, error) {
	base, err := db.getLinear(baseName)
	if err != nil {
		return SILinear{}, err
	}

	exponent, err := strconv.ParseInt(exponentString, 0, 16)
	if err != nil {
		return SILinear{}, err
	}

	return base.ToExponent(int16(exponent)), nil
}

func (db *Database) getFraction(aName, bName string) (SILinear, error) {
	a, err := db.getLinear(aName)
	if err != nil {
		return SILinear{}, err
	}

	b, err := db.getLinear(bName)
	if err != nil {
		return SILinear{}, err
	}

	return a.Per(b), nil
}

func (db *Database) getProduct(partStrings []string) (SILinear, error) {
	var productParts []SILinear = make([]SILinear, len(partStrings))
	for i, partString := range partStrings {
		unit, err := db.ParseLinear(partString)
		if err != nil {
			return SILinear{}, err
		}

		productParts[i] = unit
	}

	return Product(productParts...), nil
}

// Adds this unit to the database,
// returning the previous one with that name if there was one
func (db *Database) PutUnit(name string, unit Unit) (Unit, bool) {
	if db == nil {
		panic("Cannot add to a nil database!")
	} else if db.units == nil {
		db.units = make(map[string]Unit)
	}

	oldUnit, ok := db.units[name]
	db.units[name] = unit
	return oldUnit, ok
}

func (db *Database) GetPrefix(name string) (float64, bool) {
	if number, err := strconv.ParseFloat(name, 64); err == nil {
		return number, true
	}

	prefix, found := db.prefixes[name]
	return prefix, found
}

func (db *Database) PutPrefix(name string, prefix float64) (float64, bool) {
	if db == nil {
		panic("Cannot add to a nil database!")
	} else if db.prefixes == nil {
		db.prefixes = make(map[string]float64)
	}

	oldPrefix, ok := db.prefixes[name]
	db.prefixes[name] = prefix
	return oldPrefix, ok
}

func (db *Database) ParsePrefix(expression string) (float64, error) {
	if parts := strings.Fields(expression); len(parts) > 1 {
		return db.parsePrefixProduct(parts)
	}

	if num, denom, found := strings.Cut(expression, fractionSeparator); found {
		return db.parsePrefixFraction(num, denom)
	}

	if base, exp, found := strings.Cut(expression, exponentSeparator); found {
		return db.parseExponent(base, exp)
	}

	if prefix, ok := db.GetPrefix(expression); ok {
		return prefix, nil
	}

	return 0.0, ErrPrefixNotFound(expression)
}

func (db *Database) parsePrefixProduct(parts []string) (float64, error) {
	prefix := 1.0
	for _, part := range parts {
		partValue, err := db.ParsePrefix(part)
		if err != nil {
			return 0.0, err
		}
		prefix *= partValue
	}
	return prefix, nil
}

func (db *Database) parsePrefixFraction(num, denom string) (float64, error) {
	numValue, found := db.GetPrefix(num)
	if !found {
		return 0.0, ErrPrefixNotFound(num)
	}

	denomValue, found := db.GetPrefix(denom)
	if !found {
		return 0.0, ErrPrefixNotFound(denom)
	}

	return numValue / denomValue, nil
}

func (db *Database) parseExponent(base, exp string) (float64, error) {
	baseValue, found := db.GetPrefix(base)
	if !found {
		return 0.0, ErrPrefixNotFound(base)
	}

	expValue, err := strconv.ParseFloat(exp, 64)
	if err != nil {
		return 0.0, err
	}

	return math.Pow(baseValue, expValue), nil
}

// PrefixlessUnits returns an iterator that iterates over the non-prefixed
// forms of this database's units, and their names.
// Because of prefix repetition, an iterator that included prefixed forms
// would be infinite, and it could be derived from this iterator and
// [Database.Prefixes], therefore it is not implemented here.
func (db *Database) PrefixlessUnits() iter.Seq2[string, Unit] {
	return maps.All(db.units)
}

// Prefixes returns an iterator over the prefixes in this database.
func (db *Database) Prefixes() iter.Seq2[string, float64] {
	return maps.All(db.prefixes)
}

// Like [Convert], but gets the units to convert from [Database.GetUnit]
// or [Database.ParseLinear].  Returns [ErrUnitNotFound] if either name
// does not represent a unit in the database.
func (db *Database) Convert(fromName, toName string, valInFrom float64) (float64, error) {
	var from, to Unit

	if fromRegular, found := db.GetUnit(fromName); found {
		from = fromRegular
	} else if fromLinear, err := db.ParseLinear(fromName); err == nil {
		from = fromLinear
	} else {
		return 0.0, ErrUnitNotFound(fromName)
	}

	if toRegular, found := db.GetUnit(toName); found {
		to = toRegular
	} else if toLinear, err := db.ParseLinear(toName); err == nil {
		to = toLinear
	} else {
		return 0.0, ErrUnitNotFound(toName)
	}

	return Convert(from, to, valInFrom)
}
