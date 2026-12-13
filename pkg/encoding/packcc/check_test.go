package packcc

import (
	"errors"
	"testing"
)

func mkMeta(serial uint32, seq uint64, version uint32, action Action) *MetaData {
	return &MetaData{
		HashID:   uint64(serial)*100 + seq,
		Version:  version,
		Action:   action,
		Sequence: seq,
	}
}

func mkAccount(serial uint32, seq uint64, version uint32, action Action) Account {
	a := Account{
		MetaData: mkMeta(serial, seq, version, action),
		Serial:   serial,
	}
	if action != ActionDelete {
		a.TreeLeaf = "leaf"
		a.Name = "name-v1"
		a.Flag = 1
		a.Hash = [32]byte{byte(serial), byte(seq)}
	}
	return a
}

func basePack() *PackCC {
	return &PackCC{
		Header: Header{
			Serials:            []uint32{1, 2},
			AccountsCount:      2,
			RangeSequenceStart: 1,
			RangeSequenceEnd:   2,
		},
		Accounts: []Account{
			mkAccount(1, 1, 1, ActionCreate),
			mkAccount(2, 2, 1, ActionCreate),
		},
	}
}

func TestCheck_Valid(t *testing.T) {
	if err := Check(basePack()); err != nil {
		t.Fatalf("Check: %v", err)
	}
}

func TestCheck_NilMetadata(t *testing.T) {
	p := basePack()
	p.Accounts[0].MetaData = nil
	if err := Check(p); !errors.Is(err, ErrNilMetadata) {
		t.Fatalf("got %v want ErrNilMetadata", err)
	}
}

func TestCheck_BadAction(t *testing.T) {
	p := basePack()
	p.Accounts[0].Action = 0
	if err := Check(p); !errors.Is(err, ErrBadEnum) {
		t.Fatalf("got %v want ErrBadEnum", err)
	}
}

func TestCheck_BadAction_UpdateRejectedAsUnknown(t *testing.T) {
	// ActionUpdate (2) is currently commented out / not defined.
	p := basePack()
	p.Accounts[0].Action = Action(2)
	if err := Check(p); !errors.Is(err, ErrBadEnum) {
		t.Fatalf("got %v want ErrBadEnum", err)
	}
}

func TestCheck_SequenceZero(t *testing.T) {
	p := basePack()
	p.Accounts[0].Sequence = 0
	if err := Check(p); !errors.Is(err, ErrBadSequence) {
		t.Fatalf("got %v want ErrBadSequence", err)
	}
}

func TestCheck_SequenceDuplicate(t *testing.T) {
	p := basePack()
	p.Accounts[1].Sequence = 1
	if err := Check(p); !errors.Is(err, ErrBadSequence) {
		t.Fatalf("got %v want ErrBadSequence", err)
	}
}

func TestCheck_SequenceDecreasing(t *testing.T) {
	p := basePack()
	p.Accounts = append(p.Accounts, mkAccount(1, 1, 2, ActionFlagUpdate))
	p.Accounts[2].Flag = 2
	p.Header.AccountsCount = 3
	p.Header.RangeSequenceEnd = 2
	if err := Check(p); !errors.Is(err, ErrBadSequence) {
		t.Fatalf("got %v want ErrBadSequence", err)
	}
}

func TestCheck_AfterDelete(t *testing.T) {
	p := basePack()
	p.Accounts = append(p.Accounts,
		Account{MetaData: &MetaData{Version: 2, Action: ActionDelete, Sequence: 3}, Serial: 1},
		func() Account { a := mkAccount(1, 4, 3, ActionFlagUpdate); a.Flag = 2; return a }(),
	)
	p.Header.AccountsCount = 4
	p.Header.RangeSequenceEnd = 4
	if err := Check(p); !errors.Is(err, ErrAfterDelete) {
		t.Fatalf("got %v want ErrAfterDelete", err)
	}
}

func TestCheck_FirstActionMustBeCreate_FullHistory(t *testing.T) {
	p := basePack()
	p.Accounts[0].Action = ActionFlagUpdate
	p.Accounts[0].Flag = 2
	if err := Check(p); !errors.Is(err, ErrBadFirstAction) {
		t.Fatalf("got %v want ErrBadFirstAction", err)
	}
}

func TestCheck_WindowedFile_AllowsNonCreateFirst(t *testing.T) {
	p := &PackCC{
		Header: Header{Serials: []uint32{1}, AccountsCount: 1, RangeSequenceStart: 100, RangeSequenceEnd: 100},
		Accounts: []Account{func() Account {
			a := mkAccount(1, 100, 5, ActionFlagUpdate)
			a.Flag = 7
			return a
		}()},
	}
	if err := Check(p); err != nil {
		t.Fatalf("Check: %v", err)
	}
}

func TestCheck_MissingLeaf(t *testing.T) {
	p := basePack()
	p.Accounts[0].HashID = 0
	if err := Check(p); !errors.Is(err, ErrMissingLeaf) {
		t.Fatalf("got %v want ErrMissingLeaf", err)
	}
}

func TestCheck_DeleteAllowsEmptyLeaf(t *testing.T) {
	p := basePack()
	p.Accounts = append(p.Accounts, Account{MetaData: &MetaData{Version: 2, Action: ActionDelete, Sequence: 3}, Serial: 1})
	p.Header.AccountsCount = 3
	p.Header.RangeSequenceEnd = 3
	if err := Check(p); err != nil {
		t.Fatalf("Check: %v", err)
	}
}

func TestCheck_FlagUpdateMustChangeOnlyFlag(t *testing.T) {
	p := basePack()
	fu := mkAccount(1, 3, 2, ActionFlagUpdate)
	create := p.Accounts[0]
	fu.Name = create.Name
	fu.HashID = create.HashID
	fu.TreeLeaf = create.TreeLeaf
	fu.TreePosition = create.TreePosition
	fu.CheckDigit = create.CheckDigit
	fu.CryptoAddress = append([]byte(nil), create.CryptoAddress...)
	fu.Network = create.Network
	fu.Hash = create.Hash
	fu.VerificationLevel = create.VerificationLevel
	fu.SignedData = append([]byte(nil), create.SignedData...)
	fu.AdditionalData = append([]byte(nil), create.AdditionalData...)
	fu.Flag = 2
	p.Accounts = append(p.Accounts, fu)
	p.Header.AccountsCount = 3
	p.Header.RangeSequenceEnd = 3
	if err := Check(p); err != nil {
		t.Fatalf("Check: %v", err)
	}
}

func TestCheck_FlagUpdateSameFlagRejected(t *testing.T) {
	p := basePack()
	fu := mkAccount(1, 3, 2, ActionFlagUpdate)
	create := p.Accounts[0]
	fu.Name = create.Name
	fu.Flag = create.Flag
	fu.HashID = create.HashID
	fu.TreeLeaf = create.TreeLeaf
	fu.Hash = create.Hash
	p.Accounts = append(p.Accounts, fu)
	p.Header.AccountsCount = 3
	p.Header.RangeSequenceEnd = 3
	if err := Check(p); !errors.Is(err, ErrBadTransition) {
		t.Fatalf("got %v want ErrBadTransition", err)
	}
}

func TestCheck_FlagUpdateChangesOtherFieldRejected(t *testing.T) {
	p := basePack()
	fu := mkAccount(1, 3, 2, ActionFlagUpdate)
	create := p.Accounts[0]
	fu.Name = "different"
	fu.Flag = 2
	fu.HashID = create.HashID
	fu.TreeLeaf = create.TreeLeaf
	fu.Hash = create.Hash
	p.Accounts = append(p.Accounts, fu)
	p.Header.AccountsCount = 3
	p.Header.RangeSequenceEnd = 3
	if err := Check(p); !errors.Is(err, ErrBadTransition) {
		t.Fatalf("got %v want ErrBadTransition", err)
	}
}

func TestCheck_UncoveredSerial(t *testing.T) {
	p := basePack()
	p.Accounts[0].Serial = 99
	if err := Check(p); !errors.Is(err, ErrUncoveredSerial) {
		t.Fatalf("got %v want ErrUncoveredSerial", err)
	}
}

func TestCheck_RequireCoverage(t *testing.T) {
	p := basePack()
	p.Accounts = p.Accounts[:1]
	p.Header.AccountsCount = 1
	p.Header.RangeSequenceEnd = 1
	if err := Check(p); err != nil {
		t.Fatalf("without coverage: %v", err)
	}
	if err := Check(p, WithRequireCoverage()); !errors.Is(err, ErrMissingCoverage) {
		t.Fatalf("got %v want ErrMissingCoverage", err)
	}
}

func TestCheck_CountMismatch(t *testing.T) {
	p := basePack()
	p.Header.AccountsCount = 99
	if err := Check(p); !errors.Is(err, ErrCountMismatch) {
		t.Fatalf("got %v want ErrCountMismatch", err)
	}
}

func TestCheck_RangeMismatch(t *testing.T) {
	p := basePack()
	p.Header.RangeSequenceStart = 5
	p.Header.RangeSequenceEnd = 10
	if err := Check(p); !errors.Is(err, ErrRangeMismatch) {
		t.Fatalf("got %v want ErrRangeMismatch", err)
	}
}

func TestCheck_GapsAllowed(t *testing.T) {
	p := basePack()
	p.Accounts = append(p.Accounts, func() Account {
		a := cloneAccount(p.Accounts[0])
		a.MetaData = &MetaData{HashID: p.Accounts[0].HashID, Version: 2, Action: ActionFlagUpdate, Sequence: 10}
		a.Flag = 2
		return a
	}())
	p.Header.AccountsCount = 3
	p.Header.RangeSequenceEnd = 10
	if err := Check(p); err != nil {
		t.Fatalf("Check: %v", err)
	}
}

func TestCheck_CreateAfterExistingRejected(t *testing.T) {
	p := basePack()
	p.Accounts = append(p.Accounts, mkAccount(1, 3, 2, ActionCreate))
	p.Header.AccountsCount = 3
	p.Header.RangeSequenceEnd = 3
	if err := Check(p); !errors.Is(err, ErrBadTransition) {
		t.Fatalf("got %v want ErrBadTransition", err)
	}
}

func TestCheck_DeleteAfterDeleteRejected(t *testing.T) {
	p := basePack()
	p.Accounts = append(p.Accounts,
		Account{MetaData: &MetaData{Version: 2, Action: ActionDelete, Sequence: 3}, Serial: 1},
		Account{MetaData: &MetaData{Version: 3, Action: ActionDelete, Sequence: 4}, Serial: 1},
	)
	p.Header.AccountsCount = 4
	p.Header.RangeSequenceEnd = 4
	if err := Check(p); !errors.Is(err, ErrAfterDelete) {
		t.Fatalf("got %v want ErrAfterDelete", err)
	}
}
