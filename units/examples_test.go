package units

import (
	"fmt"
)

func ExampleConvert() {
	var kilometre = Metre.ScaledBy(Kilo)
	var value, err = Convert(Metre, kilometre, 1852.0)
	if err != nil {
		panic(err)
	}

	fmt.Printf("1852.0 m = %g km\n", value)
	// Output: 1852.0 m = 1.852 km
}

func ExampleDatabase() {
	var db Database
	db.PutUnit("metre", Metre)
	db.PutPrefix("kilo", Kilo)
	var value, err = db.Convert("metre", "kilometre", 1852.0)
	if err != nil {
		panic(err)
	}

	fmt.Printf("1852.0 m = %g km\n", value)
	// Output: 1852.0 m = 1.852 km
}
