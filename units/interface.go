package units

import "fmt"

type Unit interface {
	FromBase(value float64) float64
	ToBase(value float64) float64
	Base() EquatableUnit
}

type EquatableUnit interface {
	Unit
	Equals(other EquatableUnit) bool
}

type ErrIncompatibleBases struct {
	FromBase, ToBase EquatableUnit
}

func (e ErrIncompatibleBases) Error() string {
	return fmt.Sprintf("from and to have different bases: %v, %v",
		e.FromBase, e.ToBase)
}

// Convert [valInFrom] from [from] to [to].
// Both units and their bases must not be nil, otherwise Convert will panic.
// Both units must have the same base, as determined by its Equals() method,
// otherwise an ErrIncomptibleBases will be returned.
func Convert(from, to Unit, valInFrom float64) (float64, error) {
	if !from.Base().Equals(to.Base()) {
		return 0.0, ErrIncompatibleBases{from.Base(), to.Base()}
	}

	return to.FromBase(from.ToBase(valInFrom)), nil
}
