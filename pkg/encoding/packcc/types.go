package packcc

import (
	"encoding/json"

	"github.com/ethereum/go-ethereum/common"
)

// Action identifies what an account entry did to its serial.
type Action uint8

const (
	ActionCreate     Action = 1
	ActionDelete     Action = 3
	ActionFlagUpdate Action = 4
)

func (a Action) String() string {
	switch a {
	case ActionCreate:
		return "create"
	case ActionDelete:
		return "delete"
	case ActionFlagUpdate:
		return "flag_update"
	default:
		return "unknown"
	}
}

func (a Action) defined() bool {
	switch a {
	case ActionCreate, ActionDelete, ActionFlagUpdate:
		return true
	default:
		return false
	}
}

type Account struct {
	*MetaData
	Hash              [32]byte
	TreePosition      uint64
	TreeLeaf          string
	Serial            uint32
	CheckDigit        uint8
	CryptoAddress     []byte
	Network           string
	Name              string
	Flag              uint32
	VerificationLevel uint8
	SignedData        []byte
}

type MetaData struct {
	HashID         uint64
	Version        uint32 // version of the commit that holds this entry
	Action         Action // what this entry did to the serial
	Sequence       uint64 // spec "Count": N+1 from the Counter, never reused
	Timestamp      int64
	AdditionalData json.RawMessage
}

// Header describes the file's serial coverage and window.
type Header struct {
	ProviderCode        uint16
	ProviderName        string
	OrganisationAddress common.Address
	// Serials is the set of serials this file covers.
	Serials []uint32

	AccountsCount      uint64
	RangeSequenceStart uint32
	RangeSequenceEnd   uint32
}

type PackCC struct {
	Header   Header
	Accounts []Account
}

// options configure Check.
type options struct {
	requireCoverage bool
}

// Option configures Check.
type Option func(*options)

func evalOptions(opts []Option) options {
	var o options
	for _, fn := range opts {
		if fn != nil {
			fn(&o)
		}
	}
	return o
}

// WithRequireCoverage makes Check require that every serial in Header.Serials
// has at least one entry in the file. Off by default because a window may
// legitimately miss an untouched serial.
func WithRequireCoverage() Option {
	return func(o *options) { o.requireCoverage = true }
}
