package nonce

import (
	"bytes"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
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

func setup(t *testing.T, now *time.Time) {
	t.Helper()
	prevNow := nowFunc
	prevRand := randRead
	nowFunc = func() time.Time { return *now }
	randRead = rand.Read
	resetNonce(t)
	t.Cleanup(func() {
		resetNonce(t)
		nowFunc = prevNow
		randRead = prevRand
	})
}

func resetNonce(t *testing.T) {
	t.Helper()
	rotateMu.Lock()
	activeNonce.Store(nonce{})
	rotateMu.Unlock()
}

func putNonce(t *testing.T, key []byte, created time.Time) nonce {
	t.Helper()
	if len(key) != keySize {
		t.Fatalf("key length = %d, want %d", len(key), keySize)
	}
	var n nonce
	copy(n.key[:], key)
	n.created = uint64(created.Unix())
	rotateMu.Lock()
	activeNonce.Store(n)
	rotateMu.Unlock()
	return n
}

func loadedNonce(t *testing.T) nonce {
	t.Helper()
	v := activeNonce.Load()
	n, ok := v.(nonce)
	if !ok {
		t.Fatalf("active nonce = %T, want nonce", v)
	}
	return n
}

func TestCreateAndCheck(t *testing.T) {
	now := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	setup(t, &now)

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

func TestKeyLifecycle(t *testing.T) {
	now := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	current := now
	setup(t, &current)

	if n := loadedNonce(t); n.created != 0 {
		t.Fatalf("initial active nonce = %+v, want empty", n)
	}

	expires := now.Add(23 * time.Hour)
	firstToken, err := Create(rawTemplate{data: []byte("first")}, expires)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	first := loadedNonce(t)
	if first.created != uint64(now.Unix()) {
		t.Fatalf("active nonce created = %d, want %d", first.created, now.Unix())
	}
	if first.key == ([keySize]byte{}) {
		t.Fatal("active nonce key is zero")
	}

	secondToken, err := Create(rawTemplate{data: []byte("second")}, expires)
	if err != nil {
		t.Fatalf("second Create: %v", err)
	}
	if got := loadedNonce(t); got != first {
		t.Fatalf("active nonce changed before expiry: got %+v, want %+v", got, first)
	}
	if err := Check(firstToken); err != nil {
		t.Fatalf("Check first: %v", err)
	}
	if err := Check(secondToken); err != nil {
		t.Fatalf("Check second: %v", err)
	}

	current = now.Add(keyTTL - time.Second)
	boundaryToken, err := Create(rawTemplate{data: []byte("boundary")}, current.Add(500*time.Millisecond))
	if err != nil {
		t.Fatalf("Create before rotation: %v", err)
	}
	if got := loadedNonce(t); got != first {
		t.Fatalf("active nonce rotated early: got %+v, want %+v", got, first)
	}
	if err := Check(boundaryToken); err != nil {
		t.Fatalf("Check before rotation: %v", err)
	}

	current = now.Add(keyTTL)
	if err := Check(firstToken); !errors.Is(err, ErrInvalidNonce) {
		t.Fatalf("Check old token after rotation = %v, want %v", err, ErrInvalidNonce)
	}
	rotated := loadedNonce(t)
	if rotated.created != uint64(current.Unix()) {
		t.Fatalf("rotated nonce created = %d, want %d", rotated.created, current.Unix())
	}
	if rotated.key == first.key {
		t.Fatal("key was not rotated")
	}
	if err := Check(boundaryToken); !errors.Is(err, ErrInvalidNonce) {
		t.Fatalf("Check boundary token after rotation = %v, want %v", err, ErrInvalidNonce)
	}

	newToken, err := Create(rawTemplate{data: []byte("new")}, current.Add(time.Minute))
	if err != nil {
		t.Fatalf("Create after rotation: %v", err)
	}
	if got := loadedNonce(t); got != rotated {
		t.Fatalf("active nonce changed after rotation: got %+v, want %+v", got, rotated)
	}
	if err := Check(newToken); err != nil {
		t.Fatalf("Check after rotation: %v", err)
	}
}

func TestCheckGeneratesKey(t *testing.T) {
	now := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	setup(t, &now)

	if n := loadedNonce(t); n.created != 0 {
		t.Fatalf("initial active nonce = %+v, want empty", n)
	}
	if err := Check([]byte("AAAA")); !errors.Is(err, ErrInvalidNonce) {
		t.Fatalf("Check = %v, want %v", err, ErrInvalidNonce)
	}
	n := loadedNonce(t)
	if n.created != uint64(now.Unix()) {
		t.Fatalf("active nonce created = %d, want %d", n.created, now.Unix())
	}
	if n.key == ([keySize]byte{}) {
		t.Fatal("active nonce key is zero")
	}
}

func TestExpiryBoundary(t *testing.T) {
	now := time.Date(2026, 12, 18, 12, 0, 0, 123456789, time.UTC)
	current := now
	setup(t, &current)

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
	now := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	setup(t, &now)

	if _, err := Create(nil, now.Add(time.Minute)); !errors.Is(err, ErrNilTemplate) {
		t.Fatalf("nil template error = %v, want %v", err, ErrNilTemplate)
	}

	boom := errors.New("boom")
	if _, err := Create(rawTemplate{err: boom}, now.Add(time.Minute)); !errors.Is(err, ErrTemplateData) {
		t.Fatalf("Data error = %v, want %v", err, ErrTemplateData)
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

	for _, expires := range []time.Time{
		now.Add(keyTTL),
		now.Add(keyTTL + time.Second),
	} {
		t.Run("expiry beyond key "+expires.String(), func(t *testing.T) {
			if _, err := Create(rawTemplate{data: []byte("x")}, expires); !errors.Is(err, ErrInvalidExpiry) {
				t.Fatalf("Create error = %v, want %v", err, ErrInvalidExpiry)
			}
		})
	}

	if _, err := Create(rawTemplate{data: []byte("x")}, now.Add(keyTTL-time.Second)); err != nil {
		t.Fatalf("Create inside key lifetime: %v", err)
	}
}

func TestKeyGenerationFailure(t *testing.T) {
	boom := errors.New("no entropy")

	t.Run("create", func(t *testing.T) {
		now := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
		setup(t, &now)
		randRead = func([]byte) (int, error) { return 0, boom }

		_, err := Create(rawTemplate{data: []byte("x")}, now.Add(time.Minute))
		if !errors.Is(err, ErrInvalidKey) {
			t.Fatalf("Create error = %v, want %v", err, ErrInvalidKey)
		}
		if n := loadedNonce(t); n.created != 0 {
			t.Fatalf("active nonce = %+v after failure, want empty", n)
		}
	})

	t.Run("check", func(t *testing.T) {
		now := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
		current := now
		setup(t, &current)
		token, err := Create(rawTemplate{data: []byte("x")}, now.Add(time.Hour))
		if err != nil {
			t.Fatalf("Create: %v", err)
		}

		current = now.Add(keyTTL)
		randRead = func([]byte) (int, error) { return 0, boom }

		err = Check(token)
		if !errors.Is(err, ErrInvalidKey) {
			t.Fatalf("Check error = %v, want %v", err, ErrInvalidKey)
		}
	})

	t.Run("invalid clock", func(t *testing.T) {
		now := time.Unix(0, 0).UTC()
		setup(t, &now)

		if _, err := Create(rawTemplate{data: []byte("x")}, now.Add(time.Minute)); !errors.Is(err, ErrInvalidKey) {
			t.Fatalf("Create error = %v, want %v", err, ErrInvalidKey)
		}
	})
}

func TestNonceValidity(t *testing.T) {
	base := time.Unix(1_800_000_000, 0).UTC()
	var key [keySize]byte
	key[0] = 1
	valid := nonce{key: key, created: uint64(base.Unix())}

	cases := []struct {
		name  string
		nonce nonce
		now   time.Time
		want  bool
	}{
		{"valid", valid, base, true},
		{"valid just before rotation", valid, base.Add(keyTTL - time.Second), true},
		{"expired at rotation", valid, base.Add(keyTTL), false},
		{"expired after rotation", valid, base.Add(keyTTL + time.Second), false},
		{"clock before creation", valid, base.Add(-time.Second), false},
		{"empty", nonce{}, base, false},
		{"zero key", nonce{created: valid.created}, base, false},
		{"zero created", nonce{key: key}, base, false},
		{"invalid clock", valid, time.Unix(0, 0), false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.nonce.valid(tc.now); got != tc.want {
				t.Fatalf("valid(%s) = %v, want %v", tc.now, got, tc.want)
			}
		})
	}
}

func TestCheckRejectsInvalid(t *testing.T) {
	now := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	setup(t, &now)
	putNonce(t, testKey, now)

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

	t.Run("padded token", func(t *testing.T) {
		padded := base64.URLEncoding.EncodeToString(sealed)
		if err := Check([]byte(padded)); err != nil {
			t.Fatalf("Check padded token: %v", err)
		}
	})

	t.Run("wrong key", func(t *testing.T) {
		putNonce(t, bytes.Repeat([]byte{0x24}, keySize), now)
		if err := Check(valid); !errors.Is(err, ErrInvalidNonce) {
			t.Fatalf("Check error = %v, want %v", err, ErrInvalidNonce)
		}
	})

	t.Run("wrong mode", func(t *testing.T) {
		putNonce(t, testKey, now)
		aes, err := encrypt.Encrypt(&encrypt.AES_GCM{Key: testKey}, []byte("aes token"))
		if err != nil {
			t.Fatalf("encrypt AES-GCM: %v", err)
		}
		if err := Check(encode(aes)); !errors.Is(err, ErrInvalidNonce) {
			t.Fatalf("Check error = %v, want %v", err, ErrInvalidNonce)
		}
	})
}

func TestCheckEnvelopeValidation(t *testing.T) {
	now := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	setup(t, &now)
	putNonce(t, testKey, now)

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
	now := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	setup(t, &now)

	const (
		workers = 16
		rounds  = 25
	)

	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < rounds; j++ {
				token, err := Create(Organisation{ID: uint64(id*rounds + j), Address: testOrg}, now.Add(time.Minute))
				if err != nil {
					t.Errorf("worker %d Create: %v", id, err)
					return
				}
				if err := Check(token); err != nil {
					t.Errorf("worker %d Check: %v", id, err)
					return
				}
			}
		}(i)
	}
	wg.Wait()
}
