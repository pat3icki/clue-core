package nonce

import "errors"

var (
	// ErrNilConfig is returned when Create is called without a configuration.
	ErrNilConfig = errors.New("nonce: nil config")
	// ErrNilTemplate is returned when no Template is configured or supplied.
	ErrNilTemplate = errors.New("nonce: nil template")
	// ErrNilClient is returned when no chain client is configured.
	ErrNilClient = errors.New("nonce: nil client")
	// ErrInvalidTreasury is returned when the treasury address is the zero address.
	ErrInvalidTreasury = errors.New("nonce: invalid treasury address")
	// ErrInvalidOrganisation is returned when the organisation address is the zero address.
	ErrInvalidOrganisation = errors.New("nonce: invalid organisation address")
	// ErrOrganisationNotRegistered is returned when the treasury has no id for the organisation.
	ErrOrganisationNotRegistered = errors.New("nonce: organisation not registered")
	// ErrOrganisationRecordMismatch is returned when the treasury record does not belong to the organisation.
	ErrOrganisationRecordMismatch = errors.New("nonce: organisation record mismatch")
	// ErrEmptyNonce is returned when Validate is called with an empty nonce.
	ErrEmptyNonce = errors.New("nonce: empty nonce")
	// ErrInvalidNonce is returned when a nonce does not pass the template check.
	ErrInvalidNonce = errors.New("nonce: invalid nonce")
)
