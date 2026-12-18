// Package chain verifies the on-chain trust chain that binds an Ed25519 key to
// a live Clue organisation.
//
// The trust chain is the union of three public, role-free view calls described
// in the Profile Server authentication specification (section 7):
//
//  1. ClueTreasury.organisationId(orgAddress) returns a non-zero id.
//  2. ClueOrganisation.organisation().status is Active.
//  3. ClueOrganisation.signerExists(pubKey) is Active.
//
// Verification fails closed: any call error, a zero id, a non-Active
// organisation or a missing or breached signer rejects the identity.
package chain

import (
	"context"
	"crypto/ed25519"
	"fmt"

	"github.com/clue-protocol/contract/out/go/organisation"
	"github.com/clue-protocol/contract/out/go/treasury"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
)

// OrgStatus is the lifecycle status of a ClueOrganisation, mirroring
// IClueOrganisation.OrgStatus.
type OrgStatus uint8

// Organisation status values.
const (
	OrgStatusNone     OrgStatus = 0
	OrgStatusActive   OrgStatus = 1
	OrgStatusArchived OrgStatus = 2
)

// SignerStatus is the status of an Ed25519 signer, mirroring
// IClueSigners.SignerStatus.
type SignerStatus uint8

// Signer status values.
const (
	SignerStatusNone     SignerStatus = 0
	SignerStatusActive   SignerStatus = 1
	SignerStatusBreached SignerStatus = 2
)

// Config wires the trust chain to a ClueTreasury deployment.
type Config struct {
	// Treasury is the ClueTreasury contract address.
	Treasury common.Address
	// Client performs the read-only contract calls.
	Client bind.ContractCaller
}

// Organisation is a Profile Server's organisation after the trust chain has
// verified it.
type Organisation struct {
	// ID is the treasury-assigned organisation id.
	ID uint64
	// Address is the ClueOrganisation contract address.
	Address common.Address
	// Name is the on-chain organisation name.
	Name string
}

// Verify runs the on-chain trust chain for the organisation contract at
// orgAddress and the Ed25519 public key pubKey. It returns the verified
// organisation or an error wrapping one of the package sentinels.
func Verify(ctx context.Context, cfg *Config, orgAddress common.Address, pubKey []byte) (*Organisation, error) {
	if cfg == nil {
		return nil, ErrNilConfig
	}
	if cfg.Client == nil {
		return nil, ErrNilClient
	}
	if cfg.Treasury == (common.Address{}) {
		return nil, ErrInvalidTreasury
	}
	if orgAddress == (common.Address{}) {
		return nil, ErrInvalidOrganisation
	}
	if len(pubKey) != ed25519.PublicKeySize {
		return nil, fmt.Errorf("%w: got %d bytes", ErrInvalidPublicKey, len(pubKey))
	}

	treasuryCaller, err := treasury.NewClueTreasuryCaller(cfg.Treasury, cfg.Client)
	if err != nil {
		return nil, fmt.Errorf("chain: bind treasury: %w", err)
	}

	opts := &bind.CallOpts{Context: ctx}

	id, err := treasuryCaller.OrganisationId(opts, orgAddress)
	if err != nil {
		return nil, fmt.Errorf("chain: organisation id: %w", err)
	}
	if id == 0 {
		return nil, fmt.Errorf("%w: %s", ErrOrganisationNotRegistered, orgAddress.Hex())
	}

	orgCaller, err := organisation.NewClueOrganisationCaller(orgAddress, cfg.Client)
	if err != nil {
		return nil, fmt.Errorf("chain: bind organisation: %w", err)
	}

	record, err := orgCaller.Organisation(opts)
	if err != nil {
		return nil, fmt.Errorf("chain: organisation record: %w", err)
	}
	if status := OrgStatus(record.Status); status != OrgStatusActive {
		return nil, fmt.Errorf("%w: status %d", ErrOrganisationNotLive, status)
	}

	var key [ed25519.PublicKeySize]byte
	copy(key[:], pubKey)

	status, err := orgCaller.SignerExists(opts, key)
	if err != nil {
		return nil, fmt.Errorf("chain: signer status: %w", err)
	}
	switch SignerStatus(status) {
	case SignerStatusActive:
	case SignerStatusBreached:
		return nil, fmt.Errorf("%w: %x", ErrSignerBreached, pubKey)
	default:
		return nil, fmt.Errorf("%w: %x", ErrSignerNotRegistered, pubKey)
	}

	return &Organisation{
		ID:      id,
		Address: orgAddress,
		Name:    record.Name,
	}, nil
}
