package nonce

import "errors"

var (
	// ErrNilTemplate is returned when Create is called without a template.
	ErrNilTemplate = errors.New("nonce: nil template")
	// ErrEmptyData is returned when Template.Data produces no bytes.
	ErrEmptyData = errors.New("nonce: empty template data")
	// ErrInvalidExpiry is returned when expires is zero or not in the future.
	ErrInvalidExpiry = errors.New("nonce: invalid expiry")
	// ErrInvalidKey is returned when the configured Branca key is missing or malformed.
	ErrInvalidKey = errors.New("nonce: invalid key")
	// ErrInvalidNonce is returned when a nonce is malformed, tampered with or
	// cannot be authenticated with the active key.
	ErrInvalidNonce = errors.New("nonce: invalid nonce")
	// ErrExpired is returned when a nonce is authentic but its expiry has passed.
	ErrExpired = errors.New("nonce: expired")
)
