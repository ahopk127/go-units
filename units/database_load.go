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
	return fmt.Sprintf("The line %q was not understood.", string(e))
}

type ErrInvalidUnitType string

func (e ErrInvalidUnitType) Error() string {
	return fmt.Sprintf("The unit type %q was not understood.", string(e))
}

type ErrInvalidDimension int

func (e ErrInvalidDimension) Error() string {
	return fmt.Sprintf("Invalid base unit number %d (must be 0 to %d)",
		int(e), numDimensions-1)
}

type DatabaseLoadError struct {
	LineNum int
	Line string
	Err error
}

func (e DatabaseLoadError) Error() string {
	return fmt.Sprintf("Error parsing line %d (%q): %s",
		e.LineNum, e.Line, e.Err)
}

func (e DatabaseLoadError) Unwrap() error {
	return e.Err
}

// Loads units from a [io.Reader] into this database.
func (db *Database) Load(r io.Reader) error {
	for br, lineNum := bufio.NewReader(r), 0; true; lineNum++ {
		line, err := br.ReadString('\n')
		line = strings.TrimSpace(line)
		if errors.Is(err, io.EOF) {
			db.loadLine(line)
			break
		} else if err != nil {
			return err
		}

		if err := db.loadLine(line); err != nil {
			return DatabaseLoadError{lineNum, line, err}
		}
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

	if err := db.addFromArgs(words[0], words[1], words[2:]); err != nil {
		return err
	}

	return nil
}

func (db *Database) addFromArgs(name, lineType string, args []string) error {
	switch lineType {
	case "base":
		index, err := strconv.Atoi(args[0])
		if err != nil {
			return err
		}
		if index >= numDimensions || index < 0 {
			return ErrInvalidDimension(index)
		}

		db.PutUnit(name, baseUnit(index))
	case "alias":
		unit, ok := db.GetUnit(args[0])
		if !ok {
			return ErrUnitNotFound(args[0])
		}

		db.PutUnit(name, unit)
	case "linear":
		unit, err := db.getProduct(args)
		if err != nil {
			return err
		}

		db.PutUnit(name, unit)
	case "affine":
		base, err := db.getLinear(args[0])
		if err != nil {
			return err
		}

		zero, err := strconv.ParseFloat(args[1], 64)
		if err != nil {
			return err
		}

		db.PutUnit(name, NewSIAffine(base, zero))
	case "prefix":
		prefix, err := db.parsePrefixProduct(args)
		if err != nil {
			return err
		}

		db.PutPrefix(name, prefix)
	default:
		return ErrInvalidUnitType(lineType)
	}

	return nil
}
