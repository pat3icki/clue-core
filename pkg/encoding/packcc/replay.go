package packcc

import "fmt"

// Current derives current state from the log. It returns the latest entry per
// serial, excluding serials whose latest action is Delete. The returned map is
// keyed by serial.
func Current(p *PackCC) (map[uint32]Account, error) {
	if p == nil {
		return nil, ErrNilPack
	}
	out := make(map[uint32]Account)
	for i := range p.Accounts {
		e := p.Accounts[i]
		if e.MetaData != nil && e.Action == ActionDelete {
			delete(out, e.Serial)
			continue
		}
		out[e.Serial] = cloneAccount(e)
	}
	return out, nil
}

// History returns every entry for one serial, in file order (which is Sequence
// order for a valid pack).
func History(p *PackCC, serial uint32) []Account {
	if p == nil {
		return nil
	}
	var out []Account
	for i := range p.Accounts {
		e := p.Accounts[i]
		if e.Serial == serial {
			out = append(out, cloneAccount(e))
		}
	}
	return out
}

// Append returns a new PackCC with accounts appended. It never mutates p and
// never edits earlier entries. The result must pass Check.
func Append(p *PackCC, accounts []Account, opts ...Option) (*PackCC, error) {
	if p == nil {
		return nil, ErrNilPack
	}
	n := clonePackCC(p)
	for i := range accounts {
		a := accounts[i]
		if a.MetaData == nil {
			return nil, fmt.Errorf("%w: append index %d serial %d", ErrNilMetadata, i, a.Serial)
		}
		// Quick ordering guard to give a clear error before full scan.
		if len(n.Accounts) > 0 {
			last := n.Accounts[len(n.Accounts)-1]
			if last.MetaData != nil && a.Sequence <= last.Sequence {
				return nil, fmt.Errorf("%w: append sequence %d <= last sequence %d", ErrBadSequence, a.Sequence, last.Sequence)
			}
		}
		n.Accounts = append(n.Accounts, cloneAccount(a))
	}
	n.Header.AccountsCount = uint64(len(n.Accounts))
	if len(accounts) > 0 {
		last := accounts[len(accounts)-1]
		if last.MetaData != nil {
			end := uint32(last.Sequence)
			if end > n.Header.RangeSequenceEnd {
				n.Header.RangeSequenceEnd = end
			}
			if n.Header.AccountsCount == uint64(len(accounts)) {
				// first entries in an empty pack: set start too if unset
				start := uint32(accounts[0].Sequence)
				if n.Header.RangeSequenceStart == 0 || start < n.Header.RangeSequenceStart {
					n.Header.RangeSequenceStart = start
				}
			}
		}
	}
	if err := Check(n, opts...); err != nil {
		return nil, err
	}
	return n, nil
}

func clonePackCC(p *PackCC) *PackCC {
	n := &PackCC{
		Header: Header{
			ProviderCode:        p.Header.ProviderCode,
			ProviderName:        p.Header.ProviderName,
			OrganisationAddress: p.Header.OrganisationAddress,
			Serials:             append([]uint32(nil), p.Header.Serials...),
			AccountsCount:       p.Header.AccountsCount,
			RangeSequenceStart:  p.Header.RangeSequenceStart,
			RangeSequenceEnd:    p.Header.RangeSequenceEnd,
		},
		Accounts: make([]Account, len(p.Accounts)),
	}
	for i := range p.Accounts {
		n.Accounts[i] = cloneAccount(p.Accounts[i])
	}
	return n
}

func cloneAccount(a Account) Account {
	n := a
	if a.MetaData != nil {
		md := *a.MetaData
		md.AdditionalData = append([]byte(nil), a.MetaData.AdditionalData...)
		n.MetaData = &md
	}
	n.CryptoAddress = append([]byte(nil), a.CryptoAddress...)
	n.SignedData = append([]byte(nil), a.SignedData...)
	return n
}
