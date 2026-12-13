// Package nonce issues and validates nonces bound to organisations registered
// in the ClueTreasury contract.
package nonce

import (
	"context"
	"fmt"

	"github.com/clue-protocol/contract/out/go/treasury"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
)

// Template turns an organisation record into a nonce and checks nonces.
type Template interface {
	Parse(treasury.IClueTreasuryOrganisation) (string, error)
	Check(string) error
}

// Config wires the nonce package to a treasury deployment and a template.
type Config struct {
	Treasury common.Address
	Template Template
	Client   bind.ContractCaller
}

// Create issues a nonce for org. It reads the organisation id and record from
// the ClueTreasury at cfg.Treasury and hands the record to cfg.Template.Parse.
// The returned string is the template's nonce.
func Create(ctx context.Context, cfg *Config, org common.Address) (string, error) {
	if cfg == nil {
		return "", ErrNilConfig
	}
	if cfg.Template == nil {
		return "", ErrNilTemplate
	}
	if cfg.Client == nil {
		return "", ErrNilClient
	}
	if cfg.Treasury == (common.Address{}) {
		return "", ErrInvalidTreasury
	}
	if org == (common.Address{}) {
		return "", ErrInvalidOrganisation
	}

	caller, err := treasury.NewClueTreasuryCaller(cfg.Treasury, cfg.Client)
	if err != nil {
		return "", fmt.Errorf("nonce: bind treasury: %w", err)
	}

	opts := &bind.CallOpts{Context: ctx}

	id, err := caller.OrganisationId(opts, org)
	if err != nil {
		return "", fmt.Errorf("nonce: organisation id: %w", err)
	}
	if id == 0 {
		return "", fmt.Errorf("%w: %s", ErrOrganisationNotRegistered, org.Hex())
	}

	record, err := caller.OrganisationOf(opts, id)
	if err != nil {
		return "", fmt.Errorf("nonce: organisation record: %w", err)
	}
	if record.Id != id || record.ContractAddress != org {
		return "", fmt.Errorf("%w: id %d, org %s", ErrOrganisationRecordMismatch, id, org.Hex())
	}

	nonce, err := cfg.Template.Parse(record)
	if err != nil {
		return "", fmt.Errorf("nonce: parse record: %w", err)
	}

	return nonce, nil
}

// Validate reports whether nonce is a well-formed, authentic nonce according to
// template. It only asks the template to check the nonce; the on-chain
// organisation record cannot be checked without a chain client.
func Validate(template Template, nonce string) error {
	if template == nil {
		return ErrNilTemplate
	}
	if nonce == "" {
		return ErrEmptyNonce
	}

	if err := template.Check(nonce); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidNonce, err)
	}

	return nil
}
