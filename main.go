package main

import (
	"aphopkins/units/units"
	"fmt"
	"os"
)

func assert0(err error) {
	if err != nil {
		panic(err)
	}
}

func assert1[T any](t T, err error) T {
	if err != nil {
		panic(err)
	} else {
		return t
	}
}

func dbLoad(db *units.Database, filepath string) {
	unitfile := assert1(os.Open(filepath))
	defer unitfile.Close()
	assert0(db.Load(unitfile))
}

func main() {
	var db units.Database
	dbLoad(&db, "unitfile")
	db.PutUnit("kilometre", units.NewLinear([9]int16{0, 1}, 1000.0))

	valMetres := 1852.0
	valKm := assert1(db.Convert("metre", "kilometre", valMetres))
	fmt.Printf("%g m = %g km\n", valMetres, valKm)
}
