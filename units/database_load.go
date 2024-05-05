package units

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
)

type ErrInvalidLine string

func (e ErrInvalidLine) Error() string {
	return string(e)
}

type ErrInvalidUnitType string
func (e ErrInvalidUnitType) Error() string {
	return string(e)
}

type ErrInvalidDimension int

func (e ErrInvalidDimension) Error() string {
	return fmt.Sprintf("Invalid dimension %d (must be 0 to %d)",
		int(e), numDimensions-1)
}

// Loads units from a [io.Reader] into this database.
func (db *Database) Load(r io.Reader) error {
	for br := bufio.NewReader(r); true; {
		line, err := br.ReadString('\n')
		if errors.Is(err, io.EOF) {
			db.loadLine(line)
			break
		} else if err != nil {
			return err
		}

		db.loadLine(line)
	}
	return nil
}

func (db *Database) loadLine(line string) error {
	if hashIndex := strings.IndexRune(line, '#'); hashIndex != -1 {
		line = line[:hashIndex]
	}

	line = strings.TrimSpace(line)
	if len(line) == 0 {
		return nil
	}

	words := strings.Fields(line)
	if len(words) < 3 {
		return ErrInvalidLine(line)
	}

	unit, err := db.unitFromArgs(words[1], words[2:])
	if err != nil {
		return err
	}

	db.PutUnit(words[0], unit)
	return nil
}

func (db *Database) unitFromArgs(unitType string, args []string) (Unit, error) {
	switch unitType {
	case "base":
		var dimension [numDimensions]int16
		index, err := strconv.Atoi(args[0])
		if err != nil {
			return nil, err
		}
		if index >= numDimensions || index < 0 {
			return nil, ErrInvalidDimension(index)
		}
		dimension[index] = 1
		return SILinearUnit{dimension: dimension, factor: 1.0}, nil
	case "alias":
		u, ok := db.GetUnit(args[0])
		if !ok {
			return nil, ErrNotFound(args[0])
		}

		return u, nil
	default:
		return nil, ErrInvalidUnitType(unitType)
	}
}
