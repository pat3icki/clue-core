package nonce

import "errors"

var (
	// ErrNilTemplate is returned when Create is called without a template.
	ErrNilTemplate = errors.New("nonce: nil template")
	// ErrTemplateData is returned when Template.Data fails.
	ErrTemplateData = errors.New("nonce: template data")
	// ErrEmptyData is returned when Template.Data produces no bytes.
	ErrEmptyData = errors.New("nonce: empty template data")
	// ErrInvalidExpiry is returned when expires is zero, not in the future, or
	// beyond the active key's lifetime.
	ErrInvalidExpiry = errors.New("nonce: invalid expiry")
	// ErrInvalidKey is returned when the active Branca key cannot be generated.
	ErrInvalidKey = errors.New("nonce: invalid key")
	// ErrEncrypt is returned when a nonce cannot be encrypted.
	ErrEncrypt = errors.New("nonce: encrypt")
	// ErrInvalidNonce is returned when a nonce is malformed, tampered with or
	// cannot be authenticated with the active key.
	ErrInvalidNonce = errors.New("nonce: invalid nonce")
	// ErrExpired is returned when a nonce is authentic but its expiry has passed.
	ErrExpired = errors.New("nonce: expired")
)
