package packcc

import (
	"bytes"
	"fmt"
	"sort"
)

// Check validates a PackCC against the revision 3 (append-only accounts) rules.
// It does not verify cryptographic roots or signatures.
func Check(p *PackCC, opts ...Option) error {
	if p == nil {
		return ErrNilPack
	}
	o := evalOptions(opts)

	// Header/range checks.
	if p.Header.RangeSequenceEnd < p.Header.RangeSequenceStart {
		return fmt.Errorf("%w: end %d < start %d", ErrBadRange, p.Header.RangeSequenceEnd, p.Header.RangeSequenceStart)
	}
	if p.Header.AccountsCount != uint64(len(p.Accounts)) {
		return fmt.Errorf("%w: header %d != %d entries", ErrCountMismatch, p.Header.AccountsCount, len(p.Accounts))
	}

	serialCovered := make(map[uint32]struct{}, len(p.Header.Serials))
	for _, s := range p.Header.Serials {
		serialCovered[s] = struct{}{}
	}

	var (
		lastSeq     uint64
		haveLastSeq bool
		seenSeq     = make(map[uint64]struct{})
		lastEntry   = make(map[uint32]Account)
		hasLast     = make(map[uint32]bool)
		deleted     = make(map[uint32]bool)
		seenSerial  = make(map[uint32]struct{})
	)

	fullHistory := p.Header.RangeSequenceStart == 0 || p.Header.RangeSequenceStart == 1

	for i := range p.Accounts {
		e := p.Accounts[i]
		if e.MetaData == nil {
			return fmt.Errorf("%w: index %d serial %d", ErrNilMetadata, i, e.Serial)
		}

		if !e.Action.defined() {
			return fmt.Errorf("%w: action %d (serial %d, seq %d)", ErrBadEnum, e.Action, e.Serial, e.Sequence)
		}
		if e.Sequence == 0 {
			return fmt.Errorf("%w: sequence is zero (serial %d)", ErrBadSequence, e.Serial)
		}
		if e.Sequence > uint64(^uint32(0)) {
			return fmt.Errorf("%w: sequence %d overflows uint32 range (serial %d)", ErrRangeMismatch, e.Sequence, e.Serial)
		}
		seq32 := uint32(e.Sequence)
		if seq32 < p.Header.RangeSequenceStart || seq32 > p.Header.RangeSequenceEnd {
			return fmt.Errorf("%w: sequence %d not in [%d,%d] (serial %d)", ErrRangeMismatch, e.Sequence, p.Header.RangeSequenceStart, p.Header.RangeSequenceEnd, e.Serial)
		}
		if _, dup := seenSeq[e.Sequence]; dup {
			return fmt.Errorf("%w: duplicate sequence %d (serial %d)", ErrBadSequence, e.Sequence, e.Serial)
		}
		if haveLastSeq && e.Sequence <= lastSeq {
			return fmt.Errorf("%w: sequence %d <= %d (serial %d)", ErrBadSequence, e.Sequence, lastSeq, e.Serial)
		}
		if len(serialCovered) > 0 {
			if _, ok := serialCovered[e.Serial]; !ok {
				return fmt.Errorf("%w: serial %d (seq %d)", ErrUncoveredSerial, e.Serial, e.Sequence)
			}
		}
		if deleted[e.Serial] {
			return fmt.Errorf("%w: serial %d sequence %d", ErrAfterDelete, e.Serial, e.Sequence)
		}

		// First-action rule (best-effort for windowed files).
		if !hasLast[e.Serial] && fullHistory && e.Action != ActionCreate {
			return fmt.Errorf("%w: serial %d starts with %s (seq %d)", ErrBadFirstAction, e.Serial, e.Action, e.Sequence)
		}

		// Leaf requirements.
		switch e.Action {
		case ActionCreate, ActionFlagUpdate:
			if e.HashID == 0 || e.TreeLeaf == "" {
				return fmt.Errorf("%w: serial %d action %s seq %d", ErrMissingLeaf, e.Serial, e.Action, e.Sequence)
			}
		case ActionDelete:
			// leaf fields may be zero
		}

		// Transition checks (best-effort: only when previous is known).
		if hasLast[e.Serial] {
			prev := lastEntry[e.Serial]
			switch e.Action {
			case ActionCreate:
				// Create after an existing non-deleted entry is invalid.
				return fmt.Errorf("%w: create after existing entry for serial %d (seq %d)", ErrBadTransition, e.Serial, e.Sequence)
			case ActionFlagUpdate:
				// FlagUpdate must change flag and keep other identity/leaf fields the same.
				if e.Flag == prev.Flag {
					return fmt.Errorf("%w: flag_update must change flag for serial %d (seq %d)", ErrBadTransition, e.Serial, e.Sequence)
				}
				if e.Name != prev.Name || e.HashID != prev.HashID || e.TreeLeaf != prev.TreeLeaf ||
					e.TreePosition != prev.TreePosition || e.CheckDigit != prev.CheckDigit ||
					!bytes.Equal(e.CryptoAddress, prev.CryptoAddress) || e.Network != prev.Network ||
					!bytes.Equal(e.Hash[:], prev.Hash[:]) || e.VerificationLevel != prev.VerificationLevel ||
					!bytes.Equal(e.SignedData, prev.SignedData) || !jsonRawEqual(e.AdditionalData, prev.AdditionalData) {
					return fmt.Errorf("%w: flag_update must change only flag for serial %d (seq %d)", ErrBadTransition, e.Serial, e.Sequence)
				}
			case ActionDelete:
				// allowed
			}
		}

		if e.Action == ActionDelete {
			deleted[e.Serial] = true
		}

		seenSeq[e.Sequence] = struct{}{}
		lastSeq = e.Sequence
		haveLastSeq = true
		lastEntry[e.Serial] = cloneAccount(e)
		hasLast[e.Serial] = true
		seenSerial[e.Serial] = struct{}{}
	}

	if o.requireCoverage && len(serialCovered) > 0 {
		missing := make([]uint32, 0)
		for s := range serialCovered {
			if _, ok := seenSerial[s]; !ok {
				missing = append(missing, s)
			}
		}
		if len(missing) > 0 {
			sort.Slice(missing, func(i, j int) bool { return missing[i] < missing[j] })
			return fmt.Errorf("%w: %v", ErrMissingCoverage, missing)
		}
	}

	_ = o
	return nil
}

func jsonRawEqual(a, b []byte) bool {
	na := normalizeJSON(a)
	nb := normalizeJSON(b)
	return bytes.Equal(na, nb)
}

func normalizeJSON(b []byte) []byte {
	b = bytes.TrimSpace(b)
	if len(b) == 0 || bytes.Equal(b, []byte("null")) {
		return nil
	}
	return b
}
