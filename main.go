package main

import (
	"aphopkins/units/units"
	"fmt"
	"os"
	"strconv"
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

func getConvertArgs() (fromName, toName string, value float64, err error) {
	if len(os.Args) > 3 {
		fromName = os.Args[1]
		toName = os.Args[2]

		if parsed, err := strconv.ParseFloat(os.Args[3], 64); err != nil {
			return "", "", 0.0, fmt.Errorf(
				"Invalid float %s: %w", os.Args[3], err)
		} else {
			value = parsed
		}
	} else {
		fmt.Print("Enter unit to convert from: ")
		if _, err := fmt.Scanln(&fromName); err != nil {
			return "", "", 0.0, fmt.Errorf("Error reading from name: %w", err)
		}
		fmt.Print("Enter unit to convert to: ")
		if _, err := fmt.Scanln(&toName); err != nil {
			return "", "", 0.0, fmt.Errorf("Error reading to name: %w", err)
		}
		fmt.Print("Enter value to convert: ")
		if _, err := fmt.Scanln(&value); err != nil {
			return "", "", 0.0, fmt.Errorf("Error reading value: %w", err)
		}
	}

	return
}

func main() {
	var db units.Database
	dbLoad(&db, "unitfile")

	fromName, toName, value, err := getConvertArgs()
	if err != nil {
		fmt.Println("Error getting arguments for conversion:", err)
		return
	}

	printConvert(&db, fromName, toName, value)
}
