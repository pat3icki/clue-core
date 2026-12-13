package packcc

import (
	"errors"
	"testing"
)

func TestReplay_CurrentAndHistory(t *testing.T) {
	// serial 1: create -> flag_update -> delete
	// serial 2: create -> flag_update (still active)
	p := &PackCC{
		Header: Header{Serials: []uint32{1, 2}, AccountsCount: 5, RangeSequenceStart: 1, RangeSequenceEnd: 5},
		Accounts: []Account{
			mkAccount(1, 1, 1, ActionCreate),
			mkAccount(2, 2, 1, ActionCreate),
			func() Account {
				a := mkAccount(1, 3, 2, ActionFlagUpdate)
				// keep identity same as create(1), change flag
				create := mkAccount(1, 1, 1, ActionCreate)
				a.Name = create.Name
				a.HashID = create.HashID
				a.TreeLeaf = create.TreeLeaf
				a.Hash = create.Hash
				a.Flag = 99
				return a
			}(),
			func() Account {
				a := mkAccount(2, 4, 2, ActionFlagUpdate)
				create := mkAccount(2, 2, 1, ActionCreate)
				a.Name = create.Name
				a.HashID = create.HashID
				a.TreeLeaf = create.TreeLeaf
				a.Hash = create.Hash
				a.Flag = 7
				return a
			}(),
			{MetaData: &MetaData{Version: 3, Action: ActionDelete, Sequence: 5}, Serial: 1},
		},
	}
	if err := Check(p); err != nil {
		t.Fatalf("Check: %v", err)
	}

	cur, err := Current(p)
	if err != nil {
		t.Fatalf("Current: %v", err)
	}
	if _, ok := cur[1]; ok {
		t.Fatalf("serial 1 should be deleted/absent from Current")
	}
	got2, ok := cur[2]
	if !ok {
		t.Fatalf("serial 2 should be present")
	}
	if got2.Action != ActionFlagUpdate || got2.Flag != 7 || got2.Sequence != 4 {
		t.Fatalf("serial 2 current = %+v", got2)
	}

	h1 := History(p, 1)
	if len(h1) != 3 {
		t.Fatalf("history len = %d want 3", len(h1))
	}
	if h1[0].Action != ActionCreate || h1[1].Action != ActionFlagUpdate || h1[2].Action != ActionDelete {
		t.Fatalf("history actions = %v %v %v", h1[0].Action, h1[1].Action, h1[2].Action)
	}

	h2 := History(p, 2)
	if len(h2) != 2 {
		t.Fatalf("history 2 len = %d", len(h2))
	}
}

func TestAppend_ImmutableAndValidates(t *testing.T) {
	p := basePack()
	origLen := len(p.Accounts)
	origEnd := p.Header.RangeSequenceEnd

	upd := mkAccount(1, 3, 2, ActionFlagUpdate)
	create := p.Accounts[0]
	upd.Name = create.Name
	upd.HashID = create.HashID
	upd.TreeLeaf = create.TreeLeaf
	upd.Hash = create.Hash
	upd.Flag = 2

	p2, err := Append(p, []Account{upd})
	if err != nil {
		t.Fatalf("Append: %v", err)
	}
	if len(p.Accounts) != origLen {
		t.Fatalf("input mutated: len %d", len(p.Accounts))
	}
	if p.Header.RangeSequenceEnd != origEnd {
		t.Fatalf("input range mutated: %d", p.Header.RangeSequenceEnd)
	}
	if len(p2.Accounts) != 3 {
		t.Fatalf("new pack len = %d", len(p2.Accounts))
	}
	if p2.Header.RangeSequenceEnd != 3 {
		t.Fatalf("range end = %d want 3", p2.Header.RangeSequenceEnd)
	}
	if p2.Header.AccountsCount != 3 {
		t.Fatalf("accounts count = %d want 3", p2.Header.AccountsCount)
	}

	// Reject non-increasing sequence.
	_, err = Append(p2, []Account{mkAccount(2, 3, 3, ActionDelete)})
	if !errors.Is(err, ErrBadSequence) {
		t.Fatalf("got %v want ErrBadSequence", err)
	}

	// Ensure p2 unchanged after failed append.
	if len(p2.Accounts) != 3 {
		t.Fatalf("p2 mutated after failed append")
	}
}

func TestAppend_NilPack(t *testing.T) {
	_, err := Append(nil, nil)
	if !errors.Is(err, ErrNilPack) {
		t.Fatalf("got %v want ErrNilPack", err)
	}
}

func TestCurrent_NilPack(t *testing.T) {
	_, err := Current(nil)
	if !errors.Is(err, ErrNilPack) {
		t.Fatalf("got %v want ErrNilPack", err)
	}
}

func TestHistory_NilPack(t *testing.T) {
	if h := History(nil, 1); h != nil {
		t.Fatalf("expected nil, got %v", h)
	}
}

func TestAppend_NilMetadata(t *testing.T) {
	p := basePack()
	_, err := Append(p, []Account{{Serial: 1}})
	if !errors.Is(err, ErrNilMetadata) {
		t.Fatalf("got %v want ErrNilMetadata", err)
	}
}
