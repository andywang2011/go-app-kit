package fieldcrypt

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"strings"
)

const (
	aesKeySize  = 32
	nonceSize   = 12
	versionSep  = ":"
	// envelopeVer is the ciphertext prefix for envelope encryption.
	// It must not collide with legacy key version labels such as "v1"/"v2".
	envelopeVer = "env1"
)

// Config holds field-encryption settings.
type Config struct {
	// Keys maps version label to 32-byte AES-256 key material (v1 / legacy decrypt).
	Keys map[string][]byte
	// ActiveKey is the version label used for v1 encryption when KeyProvider is nil.
	ActiveKey string
	// BlindIndexKey is the 32-byte HMAC key for blind indexes.
	BlindIndexKey []byte
	// KeyProvider enables envelope (v2) encryption. When set, Encrypt always writes v2.
	KeyProvider KeyProvider
}

type aesCipher struct {
	keys          map[string][]byte
	activeKey     string
	blindIndexKey []byte
	kp            KeyProvider
}

// New validates cfg and returns a Cipher implementation.
func New(cfg Config) (Cipher, error) {
	if len(cfg.BlindIndexKey) != aesKeySize {
		return nil, fmt.Errorf("fieldcrypt: BlindIndexKey must be %d bytes", aesKeySize)
	}
	bik := make([]byte, aesKeySize)
	copy(bik, cfg.BlindIndexKey)

	keys := make(map[string][]byte, len(cfg.Keys))
	for ver, key := range cfg.Keys {
		if len(key) != aesKeySize {
			return nil, fmt.Errorf("fieldcrypt: key %q must be %d bytes", ver, aesKeySize)
		}
		k := make([]byte, aesKeySize)
		copy(k, key)
		keys[ver] = k
	}

	if cfg.KeyProvider == nil {
		if cfg.ActiveKey == "" {
			return nil, errors.New("fieldcrypt: ActiveKey is required when KeyProvider is nil")
		}
		if len(keys) == 0 {
			return nil, errors.New("fieldcrypt: Keys must not be empty when KeyProvider is nil")
		}
		if _, ok := keys[cfg.ActiveKey]; !ok {
			return nil, fmt.Errorf("fieldcrypt: ActiveKey %q not found in Keys", cfg.ActiveKey)
		}
	}

	return &aesCipher{
		keys:          keys,
		activeKey:     cfg.ActiveKey,
		blindIndexKey: bik,
		kp:            cfg.KeyProvider,
	}, nil
}

// Encrypt implements Cipher. With KeyProvider set, writes envelope v2; otherwise v1.
func (c *aesCipher) Encrypt(plain []byte) (string, error) {
	if c.kp != nil {
		return c.encryptV2(plain)
	}
	return c.encryptV1(plain)
}

func (c *aesCipher) encryptV1(plain []byte) (string, error) {
	key, ok := c.keys[c.activeKey]
	if !ok {
		return "", fmt.Errorf("fieldcrypt: active key %q not found", c.activeKey)
	}
	nonce, ct, err := gcmSeal(key, plain)
	if err != nil {
		return "", err
	}
	payload := append(nonce, ct...)
	return c.activeKey + versionSep + base64.RawStdEncoding.EncodeToString(payload), nil
}

func (c *aesCipher) encryptV2(plain []byte) (string, error) {
	dek := make([]byte, aesKeySize)
	if _, err := io.ReadFull(rand.Reader, dek); err != nil {
		return "", err
	}
	edek, err := c.kp.Wrap(dek)
	if err != nil {
		return "", err
	}
	if len(edek) > 0xffff {
		return "", errors.New("fieldcrypt: edek too large")
	}
	nonce, ct, err := gcmSeal(dek, plain)
	if err != nil {
		return "", err
	}
	body := encodeEnvelopePayload(edek, nonce, ct)
	return envelopeVer + versionSep + base64.RawStdEncoding.EncodeToString(body), nil
}

func gcmSeal(key, plain []byte) (nonce, ct []byte, err error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, nil, err
	}
	nonce = make([]byte, nonceSize)
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, nil, err
	}
	ct = gcm.Seal(nil, nonce, plain, nil)
	return nonce, ct, nil
}

func parseVersionAndPayload(enc string) (version string, payload []byte, err error) {
	idx := strings.Index(enc, versionSep)
	if idx <= 0 {
		return "", nil, errors.New("fieldcrypt: invalid ciphertext format")
	}
	version = enc[:idx]
	b64 := enc[idx+1:]
	payload, err = base64.RawStdEncoding.DecodeString(b64)
	if err != nil {
		return "", nil, fmt.Errorf("fieldcrypt: decode ciphertext: %w", err)
	}
	if len(payload) < nonceSize+1 {
		return "", nil, errors.New("fieldcrypt: ciphertext too short")
	}
	return version, payload, nil
}

// Decrypt implements Cipher. Supports legacy v1 labels and envelope v2.
func (c *aesCipher) Decrypt(enc string) ([]byte, error) {
	version, payload, err := parseVersionAndPayload(enc)
	if err != nil {
		return nil, err
	}
	if version == envelopeVer {
		return c.decryptEnvelope(payload)
	}
	return c.decryptLegacy(version, payload)
}

func (c *aesCipher) decryptLegacy(version string, payload []byte) ([]byte, error) {
	key, ok := c.keys[version]
	if !ok {
		return nil, fmt.Errorf("fieldcrypt: unknown key version %q", version)
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	nonce := payload[:nonceSize]
	ciphertext := payload[nonceSize:]
	plain, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return nil, fmt.Errorf("fieldcrypt: decrypt: %w", err)
	}
	return plain, nil
}

func (c *aesCipher) decryptEnvelope(payload []byte) ([]byte, error) {
	if c.kp == nil {
		return nil, errors.New("fieldcrypt: env1 ciphertext requires KeyProvider")
	}
	edek, nonce, ciphertext, err := decodeEnvelopePayload(payload)
	if err != nil {
		return nil, err
	}
	dek, err := c.kp.Unwrap(edek)
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(dek)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	plain, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return nil, fmt.Errorf("fieldcrypt: decrypt env1: %w", err)
	}
	return plain, nil
}

// BlindIndex implements Cipher.
func (c *aesCipher) BlindIndex(normalized string) string {
	mac := hmac.New(sha256.New, c.blindIndexKey)
	_, _ = mac.Write([]byte(normalized))
	return hex.EncodeToString(mac.Sum(nil))
}
