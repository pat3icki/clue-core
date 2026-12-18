package chain

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"math/big"
	"testing"

	"github.com/clue-protocol/contract/out/go/organisation"
	"github.com/clue-protocol/contract/out/go/treasury"
	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
)

var (
	testTreasury = common.HexToAddress("0x1000000000000000000000000000000000000001")
	testOrg      = common.HexToAddress("0x2000000000000000000000000000000000000002")
	testPubKey   = bytes.Repeat([]byte{0xAB}, 32)
)

type fakeCaller struct {
	id           uint64
	name         string
	orgStatus    uint8
	signerStatus uint8

	idErr     error
	orgErr    error
	signerErr error

	ctx     context.Context
	orgAddr common.Address
}

func (f *fakeCaller) CodeAt(ctx context.Context, contract common.Address, blockNumber *big.Int) ([]byte, error) {
	return []byte{0x01}, nil
}

func (f *fakeCaller) CallContract(ctx context.Context, call ethereum.CallMsg, blockNumber *big.Int) ([]byte, error) {
	f.ctx = ctx

	var (
		contractABI *abi.ABI
		err         error
	)
	if call.To == nil {
		return nil, errors.New("call has no recipient")
	}
	if *call.To == testTreasury {
		contractABI, err = treasury.ClueTreasuryMetaData.GetAbi()
	} else {
		f.orgAddr = *call.To
		contractABI, err = organisation.ClueOrganisationMetaData.GetAbi()
	}
	if err != nil {
		return nil, err
	}
	if len(call.Data) < 4 {
		return nil, errors.New("calldata too short")
	}
	method, err := contractABI.MethodById(call.Data[:4])
	if err != nil {
		return nil, err
	}

	switch method.Name {
	case "organisationId":
		if f.idErr != nil {
			return nil, f.idErr
		}
		return method.Outputs.Pack(f.id)
	case "organisation":
		if f.orgErr != nil {
			return nil, f.orgErr
		}
		return method.Outputs.Pack(organisation.IClueOrganisationOrganisation{
			Name:   f.name,
			Status: f.orgStatus,
		})
	case "signerExists":
		if f.signerErr != nil {
			return nil, f.signerErr
		}
		return method.Outputs.Pack(f.signerStatus)
	default:
		return nil, fmt.Errorf("unexpected method %q", method.Name)
	}
}

func activeCaller() *fakeCaller {
	return &fakeCaller{
		id:           7,
		name:         "acme",
		orgStatus:    uint8(OrgStatusActive),
		signerStatus: uint8(SignerStatusActive),
	}
}

func config(f *fakeCaller) *Config {
	return &Config{Treasury: testTreasury, Client: f}
}

func TestVerify(t *testing.T) {
	f := activeCaller()

	got, err := Verify(context.Background(), config(f), testOrg, testPubKey)
	if err != nil {
		t.Fatalf("Verify: %v", err)
	}

	want := Organisation{ID: 7, Address: testOrg, Name: "acme"}
	if *got != want {
		t.Errorf("organisation = %+v, want %+v", *got, want)
	}
	if f.orgAddr != testOrg {
		t.Errorf("organisation calls went to %s, want %s", f.orgAddr, testOrg)
	}
}

func TestVerifyRejected(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*fakeCaller)
		want   error
	}{
		{"not registered", func(f *fakeCaller) { f.id = 0 }, ErrOrganisationNotRegistered},
		{"status none", func(f *fakeCaller) { f.orgStatus = uint8(OrgStatusNone) }, ErrOrganisationNotLive},
		{"status archived", func(f *fakeCaller) { f.orgStatus = uint8(OrgStatusArchived) }, ErrOrganisationNotLive},
		{"signer none", func(f *fakeCaller) { f.signerStatus = uint8(SignerStatusNone) }, ErrSignerNotRegistered},
		{"signer breached", func(f *fakeCaller) { f.signerStatus = uint8(SignerStatusBreached) }, ErrSignerBreached},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := activeCaller()
			tt.mutate(f)

			if _, err := Verify(context.Background(), config(f), testOrg, testPubKey); !errors.Is(err, tt.want) {
				t.Fatalf("Verify error = %v, want %v", err, tt.want)
			}
		})
	}
}

func TestVerifyCallErrors(t *testing.T) {
	boom := errors.New("boom")
	tests := []struct {
		name   string
		mutate func(*fakeCaller)
	}{
		{"organisation id", func(f *fakeCaller) { f.idErr = boom }},
		{"organisation record", func(f *fakeCaller) { f.orgErr = boom }},
		{"signer status", func(f *fakeCaller) { f.signerErr = boom }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := activeCaller()
			tt.mutate(f)

			if _, err := Verify(context.Background(), config(f), testOrg, testPubKey); !errors.Is(err, boom) {
				t.Fatalf("Verify error = %v, want %v", err, boom)
			}
		})
	}
}

func TestVerifyInvalidConfig(t *testing.T) {
	tests := []struct {
		name string
		cfg  *Config
		org  common.Address
		key  []byte
		want error
	}{
		{"nil config", nil, testOrg, testPubKey, ErrNilConfig},
		{"nil client", &Config{Treasury: testTreasury}, testOrg, testPubKey, ErrNilClient},
		{"zero treasury", &Config{Client: activeCaller()}, testOrg, testPubKey, ErrInvalidTreasury},
		{"zero organisation", config(activeCaller()), common.Address{}, testPubKey, ErrInvalidOrganisation},
		{"short key", config(activeCaller()), testOrg, testPubKey[:31], ErrInvalidPublicKey},
		{"long key", config(activeCaller()), testOrg, append(testPubKey, 0x00), ErrInvalidPublicKey},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := Verify(context.Background(), tt.cfg, tt.org, tt.key); !errors.Is(err, tt.want) {
				t.Fatalf("Verify error = %v, want %v", err, tt.want)
			}
		})
	}
}

func TestVerifyContext(t *testing.T) {
	f := activeCaller()
	type key struct{}
	ctx := context.WithValue(context.Background(), key{}, "value")

	if _, err := Verify(ctx, config(f), testOrg, testPubKey); err != nil {
		t.Fatalf("Verify: %v", err)
	}
	if got := f.ctx.Value(key{}); got != "value" {
		t.Errorf("contract call ctx = %v, want value", got)
	}
}
