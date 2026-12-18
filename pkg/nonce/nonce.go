// Package nonce issues and checks encrypted, expiring nonces.
//
// A Template supplies the plaintext bound into a nonce. Create places the
// plaintext in an envelope with a version and an absolute expiry, encrypts the
// envelope with Branca from github.com/pat3icki/encrypt, and returns the result
// as unpadded URL-safe base64 bytes. Check reverses those steps and verifies
// that the nonce is authentic and has not expired.
//
// The active Branca key is generated in memory and rotated every 24 hours.
// Only the active key is used, so rotating invalidates all outstanding nonces.
// Keys are process-local: a restart also invalidates outstanding nonces.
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
	"crypto/rand"
	"encoding/base64"
	"encoding/binary"
	"sync"
	"sync/atomic"
	"time"

	"github.com/pat3icki/encrypt"
)

const (
	keySize         = 32
	keyTTL          = 24 * time.Hour
	envelopeVersion = byte(1)
	headerSize      = 1 + 8 + 4 // version, Unix seconds, nanoseconds
)

var (
	nowFunc     = time.Now
	randRead    = rand.Read
	activeNonce atomic.Value // holds nonce
	rotateMu    sync.Mutex
)

type nonce struct {
	key     [keySize]byte
	created uint64
}

// Create serializes template data into an authenticated, expiring nonce and
// returns it as unpadded URL-safe base64 bytes.
//
// The expiry must be in the future and before the active key expires. The
// returned bytes are bound to the active key: rotating or losing that key
// invalidates them.
func Create(template Template, expires time.Time) ([]byte, error) {
	if template == nil {
		return nil, ErrNilTemplate
	}
	now := nowFunc()
	if expires.IsZero() || !expires.After(now) {
		return nil, ErrInvalidExpiry
	}

	payload, err := template.Data()
	if err != nil {
		return nil, ErrTemplateData
	}
	if len(payload) == 0 {
		return nil, ErrEmptyData
	}

	n, err := currentNonce()
	if err != nil {
		return nil, err
	}
	if !expires.Before(n.expires()) {
		return nil, ErrInvalidExpiry
	}

	envelope := encodeEnvelope(expires, payload)
	sealed, err := encrypt.Encrypt(&encrypt.Branca{Password: string(n.key[:])}, envelope)
	if err != nil {
		return nil, ErrEncrypt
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

	n, err := currentNonce()
	if err != nil {
		return err
	}

	plaintext, mode, err := encrypt.Decrypt(&encrypt.Branca{Password: string(n.key[:])}, sealed)
	if err != nil {
		return ErrInvalidNonce
	}
	if mode != encrypt.EncryptModeBranca {
		return ErrInvalidNonce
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

func currentNonce() (nonce, error) {
	now := nowFunc()
	if n, ok := loadNonce(now); ok {
		return n, nil
	}

	rotateMu.Lock()
	defer rotateMu.Unlock()

	now = nowFunc()
	if n, ok := loadNonce(now); ok {
		return n, nil
	}
	if now.Unix() <= 0 {
		return nonce{}, ErrInvalidKey
	}

	var key [keySize]byte
	if _, err := randRead(key[:]); err != nil {
		return nonce{}, ErrInvalidKey
	}

	n := nonce{
		key:     key,
		created: uint64(now.Unix()),
	}
	activeNonce.Store(n)
	return n, nil
}

func loadNonce(now time.Time) (nonce, bool) {
	v := activeNonce.Load()
	if v == nil {
		return nonce{}, false
	}
	n, ok := v.(nonce)
	if !ok || !n.valid(now) {
		return nonce{}, false
	}
	return n, true
}

func (n nonce) valid(now time.Time) bool {
	if n.created == 0 || n.key == ([keySize]byte{}) {
		return false
	}
	nowSec := now.Unix()
	if nowSec <= 0 {
		return false
	}
	current := uint64(nowSec)
	if current < n.created {
		return false
	}
	return current-n.created < uint64(keyTTL/time.Second)
}

func (n nonce) expires() time.Time {
	return time.Unix(int64(n.created)+int64(keyTTL/time.Second), 0)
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
		return time.Time{}, ErrInvalidNonce
	}
	if plaintext[0] != envelopeVersion {
		return time.Time{}, ErrInvalidNonce
	}
	if len(plaintext) == headerSize {
		return time.Time{}, ErrInvalidNonce
	}
	sec := int64(binary.BigEndian.Uint64(plaintext[1:9]))
	nsec := int64(binary.BigEndian.Uint32(plaintext[9:headerSize]))
	if nsec >= int64(time.Second) {
		return time.Time{}, ErrInvalidNonce
	}
	return time.Unix(sec, nsec), nil
}

func decodeToken(data []byte) ([]byte, error) {
	if len(data) == 0 {
		return nil, ErrInvalidNonce
	}
	sealed, err := base64.RawURLEncoding.DecodeString(string(data))
	if err != nil {
		sealed, err = base64.URLEncoding.DecodeString(string(data))
	}
	if err != nil {
		return nil, ErrInvalidNonce
	}
	return sealed, nil
}
