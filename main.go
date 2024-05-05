package main

import (
	"aphopkins/units/units"
	"fmt"
)

func assert1[T any](t T, err error) T {
	if err != nil {
		panic(err)
	} else {
		return t
	}
}

func main() {
	var db units.Database
	db.PutUnit("metre", units.NewLinear([9]int16{0, 1}, 1.0))
	db.PutUnit("kilometre", units.NewLinear([9]int16{0, 1}, 1000.0))

	valMetres := 1852.0
	valKm := assert1(db.Convert("metre", "kilometre", valMetres))
	fmt.Printf("%g m = %g km\n", valMetres, valKm)
}
