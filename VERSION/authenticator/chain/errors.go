package chain

import "errors"

var (
	// ErrNilConfig is returned when Verify is called without a configuration.
	ErrNilConfig = errors.New("chain: nil config")
	// ErrNilClient is returned when no chain client is configured.
	ErrNilClient = errors.New("chain: nil client")
	// ErrInvalidTreasury is returned when the treasury address is the zero address.
	ErrInvalidTreasury = errors.New("chain: invalid treasury address")
	// ErrInvalidOrganisation is returned when the organisation address is the zero address.
	ErrInvalidOrganisation = errors.New("chain: invalid organisation address")
	// ErrInvalidPublicKey is returned when the public key is not 32 bytes.
	ErrInvalidPublicKey = errors.New("chain: invalid public key")
	// ErrOrganisationNotRegistered is returned when the treasury has no id for the organisation.
	ErrOrganisationNotRegistered = errors.New("chain: organisation not registered")
	// ErrOrganisationNotLive is returned when the organisation status is not Active.
	ErrOrganisationNotLive = errors.New("chain: organisation not active")
	// ErrSignerNotRegistered is returned when the public key is not a registered signer.
	ErrSignerNotRegistered = errors.New("chain: signer not registered")
	// ErrSignerBreached is returned when the public key has been marked breached.
	ErrSignerBreached = errors.New("chain: signer breached")
)
