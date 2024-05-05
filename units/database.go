package units

import (
	"fmt"
)

type ErrNotFound string

func (e ErrNotFound) Error() string {
	return fmt.Sprintf("Unit %q not found in this database.", string(e))
}

// A database that stores units and retrieves them by name.
// The zero value is a usable empty database.
type Database struct {
	units map[string]Unit
}

// Finds the unit with this name.  Returns (nil, false) if none was found.
func (db *Database) GetUnit(name string) (Unit, bool) {
	if db == nil {
		return nil, false
	}

	unit, ok := db.units[name]
	return unit, ok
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
