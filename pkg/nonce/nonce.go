// Package nonce issues and checks encrypted, expiring nonces.
//
// A Template supplies the plaintext bound into a nonce. Create places the
// plaintext in an envelope with a version and an absolute expiry, encrypts the
// envelope with Branca from github.com/pat3icki/encrypt, and returns the result
// as unpadded URL-safe base64 bytes. Check reverses those steps and verifies
// that the nonce is authentic and has not expired.
//
// The active Branca key is read from the CLUE_NONCE_KEY environment variable as
// URL-safe base64 encoding of exactly 32 bytes. Only the active key is used, so
// rotating the key invalidates all outstanding nonces.
//
// # Example
//
//	token, err := nonce.Create(nonce.Organisation{
//		ID:      7,
//		Address: org,
//	}, time.Now().Add(10*time.Minute))
//	if err != nil {
//		return err
//	}
//	if err := nonce.Check(token); err != nil {
//		return err
//	}
package nonce

import (
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"os"
	"time"

	"github.com/pat3icki/encrypt"
)

// KeyEnv is the environment variable holding the active Branca key. Its value
// must be URL-safe base64 (padded or unpadded) of exactly 32 bytes.
const KeyEnv = "CLUE_NONCE_KEY"

const (
	keySize         = 32
	envelopeVersion = byte(1)
	headerSize      = 1 + 8 + 4 // version, Unix seconds, nanoseconds
)

var nowFunc = time.Now

// Create serializes template data into an authenticated, expiring nonce and
// returns it as unpadded URL-safe base64 bytes.
//
// The expiry must be in the future. The active key is read from KeyEnv. The
// returned bytes are bound to that key: changing the key invalidates them.
func Create(template Template, expires time.Time) ([]byte, error) {
	if template == nil {
		return nil, ErrNilTemplate
	}
	now := nowFunc()
	if expires.IsZero() || !expires.After(now) {
		return nil, ErrInvalidExpiry
	}

	key, err := loadKey()
	if err != nil {
		return nil, err
	}

	payload, err := template.Data()
	if err != nil {
		return nil, fmt.Errorf("nonce: template data: %w", err)
	}
	if len(payload) == 0 {
		return nil, ErrEmptyData
	}

	envelope := encodeEnvelope(expires, payload)
	sealed, err := encrypt.Encrypt(&encrypt.Branca{Password: string(key)}, envelope)
	if err != nil {
		return nil, fmt.Errorf("nonce: encrypt: %w", err)
	}

	out := make([]byte, base64.RawURLEncoding.EncodedLen(len(sealed)))
	base64.RawURLEncoding.Encode(out, sealed)
	return out, nil
}

// Check decodes and authenticates data produced by Create and verifies that
// it has not expired. It returns ErrInvalidNonce when the input is not valid
// URL-safe base64, was produced with another key, or is otherwise malformed.
// An authentic but expired nonce returns ErrExpired.
func Check(data []byte) error {
	sealed, err := decodeToken(data)
	if err != nil {
		return err
	}

	key, err := loadKey()
	if err != nil {
		return err
	}

	plaintext, mode, err := encrypt.Decrypt(&encrypt.Branca{Password: string(key)}, sealed)
	if err != nil {
		return fmt.Errorf("%w: decrypt: %w", ErrInvalidNonce, err)
	}
	if mode != encrypt.EncryptModeBranca {
		return fmt.Errorf("%w: unexpected mode %d", ErrInvalidNonce, mode)
	}

	expires, err := decodeEnvelope(plaintext)
	if err != nil {
		return err
	}
	if !nowFunc().Before(expires) {
		return ErrExpired
	}
	return nil
}

func encodeEnvelope(expires time.Time, payload []byte) []byte {
	envelope := make([]byte, headerSize+len(payload))
	envelope[0] = envelopeVersion
	binary.BigEndian.PutUint64(envelope[1:9], uint64(expires.Unix()))
	binary.BigEndian.PutUint32(envelope[9:headerSize], uint32(expires.Nanosecond()))
	copy(envelope[headerSize:], payload)
	return envelope
}

func decodeEnvelope(plaintext []byte) (time.Time, error) {
	if len(plaintext) < headerSize {
		return time.Time{}, fmt.Errorf("%w: envelope is too short", ErrInvalidNonce)
	}
	if plaintext[0] != envelopeVersion {
		return time.Time{}, fmt.Errorf("%w: unsupported version %d", ErrInvalidNonce, plaintext[0])
	}
	if len(plaintext) == headerSize {
		return time.Time{}, fmt.Errorf("%w: empty payload", ErrInvalidNonce)
	}
	sec := int64(binary.BigEndian.Uint64(plaintext[1:9]))
	nsec := int64(binary.BigEndian.Uint32(plaintext[9:headerSize]))
	if nsec >= int64(time.Second) {
		return time.Time{}, fmt.Errorf("%w: invalid nanoseconds %d", ErrInvalidNonce, nsec)
	}
	return time.Unix(sec, nsec), nil
}

func decodeToken(data []byte) ([]byte, error) {
	if len(data) == 0 {
		return nil, fmt.Errorf("%w: empty input", ErrInvalidNonce)
	}
	sealed, err := base64.RawURLEncoding.DecodeString(string(data))
	if err != nil {
		sealed, err = base64.URLEncoding.DecodeString(string(data))
	}
	if err != nil {
		return nil, fmt.Errorf("%w: decode base64: %w", ErrInvalidNonce, err)
	}
	return sealed, nil
}

func loadKey() ([]byte, error) {
	encoded := os.Getenv(KeyEnv)
	if encoded == "" {
		return nil, fmt.Errorf("%w: %s is not set", ErrInvalidKey, KeyEnv)
	}
	key, err := base64.RawURLEncoding.DecodeString(encoded)
	if err != nil {
		key, err = base64.URLEncoding.DecodeString(encoded)
	}
	if err != nil {
		return nil, fmt.Errorf("%w: %s is not valid URL-safe base64", ErrInvalidKey, KeyEnv)
	}
	if len(key) != keySize {
		return nil, fmt.Errorf("%w: %s must decode to %d bytes, got %d", ErrInvalidKey, KeyEnv, keySize, len(key))
	}
	return key, nil
}
