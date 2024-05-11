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

func printConvert(db *units.Database, from, to string, value float64) error {
	valOut, err := db.Convert(from, to, value)
	if err != nil {
		return err
	} else {
		fmt.Printf("%.12g %s = %.12g %s\n", value, from, valOut, to)
		return nil
	}
}

func main() {
	var db units.Database
	dbLoad(&db, "unitfile")

	assert0(printConvert(&db, "m", "km", 1852))
	assert0(printConvert(&db, "degC", "degF", 10))

	if kiloValue, found := db.GetPrefix("kilo"); found {
		fmt.Println("kilo is", kiloValue)
	} else {
		fmt.Println("kilo not found")
	}
}
