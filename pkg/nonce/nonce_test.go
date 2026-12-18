package nonce

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/pat3icki/encrypt"
)

var (
	testKey = bytes.Repeat([]byte{0x42}, keySize)
	testOrg = common.HexToAddress("0x2000000000000000000000000000000000000002")
)

type rawTemplate struct {
	data []byte
	err  error
}

func (r rawTemplate) Data() ([]byte, error) { return r.data, r.err }

func setKey(t *testing.T, key []byte, padded bool) {
	t.Helper()
	encoded := base64.RawURLEncoding.EncodeToString(key)
	if padded {
		encoded = base64.URLEncoding.EncodeToString(key)
	}
	t.Setenv(KeyEnv, encoded)
}

func useClock(t *testing.T, now *time.Time) {
	t.Helper()
	prev := nowFunc
	nowFunc = func() time.Time { return *now }
	t.Cleanup(func() { nowFunc = prev })
}

func TestCreateAndCheck(t *testing.T) {
	setKey(t, testKey, false)
	now := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	useClock(t, &now)

	large := bytes.Repeat([]byte("payload-"), 256)
	payloads := []struct {
		name     string
		template Template
	}{
		{"organisation", Organisation{ID: 7, Address: testOrg}},
		{"short", rawTemplate{data: []byte("x")}},
		{"binary", rawTemplate{data: []byte{0, 1, 2, 0xff, '\n'}}},
		{"large", rawTemplate{data: large}},
	}

	for _, tc := range payloads {
		t.Run(tc.name, func(t *testing.T) {
			token, err := Create(tc.template, now.Add(time.Minute))
			if err != nil {
				t.Fatalf("Create: %v", err)
			}
			if len(token) == 0 {
				t.Fatal("token is empty")
			}
			for _, b := range token {
				if !isURLSafeBase64(b) {
					t.Fatalf("token contains non URL-safe base64 byte %q in %q", b, token)
				}
			}
			if bytes.Contains(token, []byte("=")) {
				t.Fatalf("token is padded: %q", token)
			}
			if _, err := base64.RawURLEncoding.DecodeString(string(token)); err != nil {
				t.Fatalf("token is not decoded by RawURLEncoding: %v", err)
			}
			if err := Check(token); err != nil {
				t.Fatalf("Check: %v", err)
			}
		})
	}
}

func TestOrganisationData(t *testing.T) {
	org := Organisation{ID: 7, Address: testOrg}
	data, err := org.Data()
	if err != nil {
		t.Fatalf("Data: %v", err)
	}

	var decoded Organisation
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("decode %q: %v", data, err)
	}
	if decoded != org {
		t.Fatalf("decoded = %+v, want %+v", decoded, org)
	}
}

func isURLSafeBase64(b byte) bool {
	switch {
	case b >= 'A' && b <= 'Z',
		b >= 'a' && b <= 'z',
		b >= '0' && b <= '9',
		b == '-', b == '_':
		return true
	default:
		return false
	}
}

func TestCreateAndCheckPaddedKey(t *testing.T) {
	setKey(t, testKey, true)
	now := time.Now()
	useClock(t, &now)

	token, err := Create(rawTemplate{data: []byte("padded-key")}, now.Add(time.Minute))
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if err := Check(token); err != nil {
		t.Fatalf("Check: %v", err)
	}
}

func TestExpiryBoundary(t *testing.T) {
	setKey(t, testKey, false)
	now := time.Date(2026, 12, 18, 12, 0, 0, 123456789, time.UTC)
	current := now
	useClock(t, &current)

	expires := now.Add(time.Minute)
	token, err := Create(rawTemplate{data: []byte("expiring")}, expires)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	current = expires.Add(-time.Nanosecond)
	if err := Check(token); err != nil {
		t.Fatalf("Check just before expiry: %v", err)
	}

	current = expires
	if err := Check(token); !errors.Is(err, ErrExpired) {
		t.Fatalf("Check at expiry = %v, want %v", err, ErrExpired)
	}

	current = expires.Add(time.Second)
	if err := Check(token); !errors.Is(err, ErrExpired) {
		t.Fatalf("Check after expiry = %v, want %v", err, ErrExpired)
	}
}

func TestCreateValidation(t *testing.T) {
	setKey(t, testKey, false)
	now := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	useClock(t, &now)

	if _, err := Create(nil, now.Add(time.Minute)); !errors.Is(err, ErrNilTemplate) {
		t.Fatalf("nil template error = %v, want %v", err, ErrNilTemplate)
	}

	boom := errors.New("boom")
	if _, err := Create(rawTemplate{err: boom}, now.Add(time.Minute)); !errors.Is(err, boom) {
		t.Fatalf("Data error = %v, want %v", err, boom)
	}

	for _, tc := range []struct {
		name string
		data []byte
	}{
		{"nil", nil},
		{"empty", []byte{}},
	} {
		t.Run("empty data "+tc.name, func(t *testing.T) {
			if _, err := Create(rawTemplate{data: tc.data}, now.Add(time.Minute)); !errors.Is(err, ErrEmptyData) {
				t.Fatalf("Create error = %v, want %v", err, ErrEmptyData)
			}
		})
	}

	for _, expires := range []time.Time{
		{},
		now,
		now.Add(-time.Second),
	} {
		t.Run("expiry "+expires.String(), func(t *testing.T) {
			if _, err := Create(rawTemplate{data: []byte("x")}, expires); !errors.Is(err, ErrInvalidExpiry) {
				t.Fatalf("Create error = %v, want %v", err, ErrInvalidExpiry)
			}
		})
	}
}

func TestKeyErrors(t *testing.T) {
	now := time.Now()
	useClock(t, &now)

	t.Run("unset create", func(t *testing.T) {
		t.Setenv(KeyEnv, "")
		if _, err := Create(rawTemplate{data: []byte("x")}, now.Add(time.Minute)); !errors.Is(err, ErrInvalidKey) {
			t.Fatalf("Create error = %v, want %v", err, ErrInvalidKey)
		}
	})

	t.Run("unset check", func(t *testing.T) {
		setKey(t, testKey, false)
		token, err := Create(rawTemplate{data: []byte("x")}, now.Add(time.Minute))
		if err != nil {
			t.Fatalf("Create: %v", err)
		}
		t.Setenv(KeyEnv, "")
		if err := Check(token); !errors.Is(err, ErrInvalidKey) {
			t.Fatalf("Check error = %v, want %v", err, ErrInvalidKey)
		}
	})

	t.Run("invalid base64", func(t *testing.T) {
		t.Setenv(KeyEnv, "not-valid-base64!")
		if _, err := Create(rawTemplate{data: []byte("x")}, now.Add(time.Minute)); !errors.Is(err, ErrInvalidKey) {
			t.Fatalf("Create error = %v, want %v", err, ErrInvalidKey)
		}
	})

	for _, size := range []int{0, 16, 31, 33} {
		t.Run(fmt.Sprintf("wrong length %d", size), func(t *testing.T) {
			setKey(t, bytes.Repeat([]byte{1}, size), false)
			if _, err := Create(rawTemplate{data: []byte("x")}, now.Add(time.Minute)); !errors.Is(err, ErrInvalidKey) {
				t.Fatalf("Create error = %v, want %v", err, ErrInvalidKey)
			}
		})
	}
}

func TestCheckRejectsInvalid(t *testing.T) {
	setKey(t, testKey, false)
	now := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	useClock(t, &now)

	valid, err := Create(rawTemplate{data: []byte("valid")}, now.Add(time.Minute))
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	sealed, err := base64.RawURLEncoding.DecodeString(string(valid))
	if err != nil {
		t.Fatalf("decode valid: %v", err)
	}

	tampered := append([]byte(nil), sealed...)
	tampered[len(tampered)-1] ^= 0x01

	wrongPrefix := append([]byte(nil), sealed...)
	wrongPrefix[0] ^= 0x01

	encode := func(raw []byte) []byte {
		out := make([]byte, base64.RawURLEncoding.EncodedLen(len(raw)))
		base64.RawURLEncoding.Encode(out, raw)
		return out
	}

	cases := []struct {
		name string
		data []byte
	}{
		{"empty", nil},
		{"not base64", []byte("!!!!")},
		{"too short", encode([]byte{1, 2})},
		{"random bytes", encode([]byte("not a branca token"))},
		{"truncated", valid[:len(valid)-4]},
		{"tampered ciphertext", encode(tampered)},
		{"tampered prefix", encode(wrongPrefix)},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := Check(tc.data); !errors.Is(err, ErrInvalidNonce) {
				t.Fatalf("Check error = %v, want %v", err, ErrInvalidNonce)
			}
		})
	}

	t.Run("wrong key", func(t *testing.T) {
		other := bytes.Repeat([]byte{0x24}, keySize)
		setKey(t, other, false)
		if err := Check(valid); !errors.Is(err, ErrInvalidNonce) {
			t.Fatalf("Check error = %v, want %v", err, ErrInvalidNonce)
		}
	})

	t.Run("wrong mode", func(t *testing.T) {
		setKey(t, testKey, false)
		sealed, err := encrypt.Encrypt(&encrypt.AES_GCM{Key: testKey}, []byte("aes token"))
		if err != nil {
			t.Fatalf("encrypt AES-GCM: %v", err)
		}
		if err := Check(encode(sealed)); !errors.Is(err, ErrInvalidNonce) {
			t.Fatalf("Check error = %v, want %v", err, ErrInvalidNonce)
		}
	})
}

func TestCheckEnvelopeValidation(t *testing.T) {
	setKey(t, testKey, false)
	now := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	useClock(t, &now)

	seal := func(plaintext []byte) []byte {
		t.Helper()
		sealed, err := encrypt.Encrypt(&encrypt.Branca{Password: string(testKey)}, plaintext)
		if err != nil {
			t.Fatalf("encrypt: %v", err)
		}
		out := make([]byte, base64.RawURLEncoding.EncodedLen(len(sealed)))
		base64.RawURLEncoding.Encode(out, sealed)
		return out
	}

	validEnvelope := encodeEnvelope(now.Add(time.Minute), []byte("payload"))

	short := make([]byte, headerSize-1)
	short[0] = envelopeVersion

	wrongVersion := append([]byte(nil), validEnvelope...)
	wrongVersion[0] = envelopeVersion + 1

	emptyPayload := append([]byte(nil), validEnvelope[:headerSize]...)

	badNanos := append([]byte(nil), validEnvelope...)
	badNanos[9] = 0x3b
	badNanos[10] = 0x9a
	badNanos[11] = 0xca
	badNanos[12] = 0x00 // 1_000_000_000 nanoseconds

	cases := []struct {
		name      string
		plaintext []byte
	}{
		{"too short", short},
		{"wrong version", wrongVersion},
		{"empty payload", emptyPayload},
		{"invalid nanoseconds", badNanos},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := Check(seal(tc.plaintext)); !errors.Is(err, ErrInvalidNonce) {
				t.Fatalf("Check error = %v, want %v", err, ErrInvalidNonce)
			}
		})
	}

	if err := Check(seal(validEnvelope)); err != nil {
		t.Fatalf("Check crafted valid envelope: %v", err)
	}
}

func TestConcurrentCreateAndCheck(t *testing.T) {
	setKey(t, testKey, false)
	now := time.Now()
	useClock(t, &now)

	const (
		workers = 16
		rounds  = 25
	)

	var wg sync.WaitGroup
	errs := make(chan error, workers*rounds)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < rounds; j++ {
				token, err := Create(Organisation{ID: uint64(id*rounds + j), Address: testOrg}, now.Add(time.Minute))
				if err != nil {
					errs <- fmt.Errorf("Create: %w", err)
					return
				}
				if err := Check(token); err != nil {
					errs <- fmt.Errorf("Check: %w", err)
					return
				}
			}
		}(i)
	}
	wg.Wait()
	close(errs)

	for err := range errs {
		t.Error(err)
	}
}
