package fieldcrypt

import "github.com/andywang2011/go-crypto/field"

// Config holds field-encryption settings.
//
// Deprecated: use github.com/andywang2011/go-crypto/field.Config.
type Config = field.Config

// KeyProvider wraps and unwraps data-encryption keys (DEK) for envelope encryption.
//
// Deprecated: use github.com/andywang2011/go-crypto/field.KeyProvider.
type KeyProvider = field.KeyProvider

// LocalKEKProvider wraps DEKs with AES-256-GCM using a locally held KEK.
//
// Deprecated: use github.com/andywang2011/go-crypto/field.LocalKEKProvider.
type LocalKEKProvider = field.LocalKEKProvider

// New validates cfg and returns a Cipher implementation.
//
// Deprecated: use github.com/andywang2011/go-crypto/field.New.
func New(cfg Config) (Cipher, error) {
	return field.New(cfg)
}

// NewLocalKEKProvider validates a 32-byte KEK and returns a KeyProvider.
//
// Deprecated: use github.com/andywang2011/go-crypto/field.NewLocalKEKProvider.
func NewLocalKEKProvider(kek []byte) (*LocalKEKProvider, error) {
	return field.NewLocalKEKProvider(kek)
}
