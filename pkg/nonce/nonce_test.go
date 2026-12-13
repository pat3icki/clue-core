package nonce

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"testing"

	"github.com/clue-protocol/contract/out/go/treasury"
	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
)

var (
	testTreasury = common.HexToAddress("0x1000000000000000000000000000000000000001")
	testOrg      = common.HexToAddress("0x2000000000000000000000000000000000000002")
)

type fakeCaller struct {
	id     uint64
	record treasury.IClueTreasuryOrganisation
	idErr  error
	recErr error
	ctx    context.Context
}

func (f *fakeCaller) CodeAt(ctx context.Context, contract common.Address, blockNumber *big.Int) ([]byte, error) {
	return []byte{0x01}, nil
}

func (f *fakeCaller) CallContract(ctx context.Context, call ethereum.CallMsg, blockNumber *big.Int) ([]byte, error) {
	f.ctx = ctx

	parsed, err := treasury.ClueTreasuryMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	if len(call.Data) < 4 {
		return nil, errors.New("calldata too short")
	}
	method, err := parsed.MethodById(call.Data[:4])
	if err != nil {
		return nil, err
	}

	switch method.Name {
	case "organisationId":
		if f.idErr != nil {
			return nil, f.idErr
		}
		return method.Outputs.Pack(f.id)
	case "organisationOf":
		if f.recErr != nil {
			return nil, f.recErr
		}
		return method.Outputs.Pack(f.record)
	default:
		return nil, fmt.Errorf("unexpected method %q", method.Name)
	}
}

type fakeTemplate struct {
	parsed   treasury.IClueTreasuryOrganisation
	parseErr error
	checkFn  func(string) error
}

func (t *fakeTemplate) Parse(org treasury.IClueTreasuryOrganisation) (string, error) {
	t.parsed = org
	if t.parseErr != nil {
		return "", t.parseErr
	}
	return "nonce:" + org.Name, nil
}

func (t *fakeTemplate) Check(nonce string) error {
	if t.checkFn != nil {
		return t.checkFn(nonce)
	}
	if !strings.HasPrefix(nonce, "nonce:") {
		return errors.New("missing prefix")
	}
	return nil
}

func newConfig(f *fakeCaller) (*Config, *fakeTemplate) {
	tmpl := &fakeTemplate{}
	return &Config{
		Treasury: testTreasury,
		Template: tmpl,
		Client:   f,
	}, tmpl
}

func registeredCaller() *fakeCaller {
	return &fakeCaller{
		id: 7,
		record: treasury.IClueTreasuryOrganisation{
			Id:                7,
			Name:              "acme",
			ContractAddress:   testOrg,
			VerificationLevel: 2,
		},
	}
}

func TestCreate(t *testing.T) {
	f := registeredCaller()
	cfg, tmpl := newConfig(f)

	got, err := Create(context.Background(), cfg, testOrg)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if want := "nonce:acme"; got != want {
		t.Fatalf("nonce = %q, want %q", got, want)
	}
	if tmpl.parsed != f.record {
		t.Errorf("parsed record = %+v, want %+v", tmpl.parsed, f.record)
	}
}

func TestCreateParseError(t *testing.T) {
	parseErr := errors.New("bad template")
	cfg, tmpl := newConfig(registeredCaller())
	tmpl.parseErr = parseErr

	if _, err := Create(context.Background(), cfg, testOrg); !errors.Is(err, parseErr) {
		t.Fatalf("Create error = %v, want %v", err, parseErr)
	}
}

func TestCreateAllowsEmptyName(t *testing.T) {
	f := registeredCaller()
	f.record.Name = ""
	cfg, _ := newConfig(f)

	if _, err := Create(context.Background(), cfg, testOrg); err != nil {
		t.Fatalf("Create: %v", err)
	}
}

func TestCreateContext(t *testing.T) {
	cfg, _ := newConfig(registeredCaller())
	type key struct{}
	ctx := context.WithValue(context.Background(), key{}, "value")

	if _, err := Create(ctx, cfg, testOrg); err != nil {
		t.Fatalf("Create: %v", err)
	}
	if got := cfg.Client.(*fakeCaller).ctx.Value(key{}); got != "value" {
		t.Errorf("contract call ctx = %v, want value", got)
	}
}

func TestCreateInvalidConfig(t *testing.T) {
	tmpl := &fakeTemplate{}

	tests := []struct {
		name string
		cfg  *Config
		org  common.Address
		want error
	}{
		{"nil config", nil, testOrg, ErrNilConfig},
		{"nil template", &Config{Treasury: testTreasury, Client: &fakeCaller{}}, testOrg, ErrNilTemplate},
		{"nil client", &Config{Treasury: testTreasury, Template: tmpl}, testOrg, ErrNilClient},
		{"zero treasury", &Config{Template: tmpl, Client: &fakeCaller{}}, testOrg, ErrInvalidTreasury},
		{"zero org", &Config{Treasury: testTreasury, Template: tmpl, Client: &fakeCaller{}}, common.Address{}, ErrInvalidOrganisation},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := Create(context.Background(), tt.cfg, tt.org); !errors.Is(err, tt.want) {
				t.Fatalf("Create error = %v, want %v", err, tt.want)
			}
		})
	}
}

func TestCreateOrganisationNotRegistered(t *testing.T) {
	f := registeredCaller()
	f.id = 0
	cfg, _ := newConfig(f)

	_, err := Create(context.Background(), cfg, testOrg)
	if !errors.Is(err, ErrOrganisationNotRegistered) {
		t.Fatalf("Create error = %v, want %v", err, ErrOrganisationNotRegistered)
	}
}

func TestCreateRecordMismatch(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*treasury.IClueTreasuryOrganisation)
	}{
		{"id mismatch", func(r *treasury.IClueTreasuryOrganisation) { r.Id = 8 }},
		{"address mismatch", func(r *treasury.IClueTreasuryOrganisation) {
			r.ContractAddress = common.HexToAddress("0x3000000000000000000000000000000000000003")
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := registeredCaller()
			tt.mutate(&f.record)
			cfg, _ := newConfig(f)

			_, err := Create(context.Background(), cfg, testOrg)
			if !errors.Is(err, ErrOrganisationRecordMismatch) {
				t.Fatalf("Create error = %v, want %v", err, ErrOrganisationRecordMismatch)
			}
		})
	}
}

func TestCreateCallErrors(t *testing.T) {
	rpcErr := errors.New("rpc down")

	f := registeredCaller()
	f.idErr = rpcErr
	cfg, _ := newConfig(f)
	if _, err := Create(context.Background(), cfg, testOrg); !errors.Is(err, rpcErr) {
		t.Fatalf("organisationId error = %v, want %v", err, rpcErr)
	}

	f = registeredCaller()
	f.recErr = rpcErr
	cfg, _ = newConfig(f)
	if _, err := Create(context.Background(), cfg, testOrg); !errors.Is(err, rpcErr) {
		t.Fatalf("organisationOf error = %v, want %v", err, rpcErr)
	}
}

func TestValidate(t *testing.T) {
	tmpl := &fakeTemplate{}

	t.Run("valid", func(t *testing.T) {
		if err := Validate(tmpl, "nonce:payload"); err != nil {
			t.Fatalf("Validate: %v", err)
		}
	})

	t.Run("nil template", func(t *testing.T) {
		if err := Validate(nil, "nonce:payload"); !errors.Is(err, ErrNilTemplate) {
			t.Fatalf("Validate error = %v, want %v", err, ErrNilTemplate)
		}
	})

	t.Run("empty nonce", func(t *testing.T) {
		if err := Validate(tmpl, ""); !errors.Is(err, ErrEmptyNonce) {
			t.Fatalf("Validate error = %v, want %v", err, ErrEmptyNonce)
		}
	})

	t.Run("check failure", func(t *testing.T) {
		bad := &fakeTemplate{checkFn: func(string) error { return errors.New("bad nonce") }}
		if err := Validate(bad, "garbage"); !errors.Is(err, ErrInvalidNonce) {
			t.Fatalf("Validate error = %v, want %v", err, ErrInvalidNonce)
		}
	})
}
