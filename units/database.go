package units

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

type ErrNotFound string

func (e ErrNotFound) Error() string {
	return fmt.Sprintf("Unit %q not found in this database.", string(e))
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
	units map[string]Unit
}

func (db *Database) GetUnit(name string) (Unit, bool) {
	if db == nil {
		return nil, false
	}

	if unit, found := db.getUnitOrNumber(name); found {
		return unit, true
	}

	return nil, false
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
	if db == nil {
		return SILinear{}, ErrNilDatabase
	}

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

	return nil, false
}

func (db *Database) getLinear(name string) (SILinear, error) {
	unit, found := db.getUnitOrNumber(name)
	if !found {
		return SILinear{}, ErrNotFound(name)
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

// Like [Convert], but gets the units to convert from [Database.GetUnit].
// Returns [ErrNotFound] if either name does
// not represent a unit in the database.
func (db *Database) Convert(fromName, toName string, valInFrom float64) (float64, error) {
	from, ok := db.GetUnit(fromName)
	if !ok {
		return 0.0, ErrNotFound(fromName)
	}

	to, ok := db.GetUnit(toName)
	if !ok {
		return 0.0, ErrNotFound(toName)
	}

	return Convert(from, to, valInFrom)
}
