package packcc

import "errors"

var (
	ErrNilPack         = errors.New("packcc: nil pack")
	ErrNilMetadata     = errors.New("packcc: nil account metadata")
	ErrBadEnum         = errors.New("packcc: invalid enum value")
	ErrBadSequence     = errors.New("packcc: invalid or non-increasing sequence")
	ErrAfterDelete     = errors.New("packcc: entry appears after delete for serial")
	ErrBadFirstAction  = errors.New("packcc: first entry for serial must be create")
	ErrMissingLeaf     = errors.New("packcc: entry missing required leaf data")
	ErrBadTransition   = errors.New("packcc: invalid state transition")
	ErrCountMismatch   = errors.New("packcc: account count mismatch")
	ErrUncoveredSerial = errors.New("packcc: entry serial not covered by header")
	ErrMissingCoverage = errors.New("packcc: covered serial has no entries")
	ErrBadRange        = errors.New("packcc: invalid sequence range")
	ErrRangeMismatch   = errors.New("packcc: account sequence outside header range")
)
