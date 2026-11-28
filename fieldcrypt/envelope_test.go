package fieldcrypt

import (
	"bytes"
	"encoding/hex"
	"strings"
	"testing"
)

func testBlind() []byte {
	b, _ := hex.DecodeString("fedcba9876543210fedcba9876543210fedcba9876543210fedcba9876543210")
	return b
}

func TestEnvelopeV2RoundTrip(t *testing.T) {
	kek, err := NewLocalKEKProvider(testKey(1))
	if err != nil {
		t.Fatal(err)
	}
	c, err := New(Config{
		BlindIndexKey: testBlind(),
		KeyProvider:   kek,
		Keys:          map[string][]byte{"v1": testKey(1)},
		ActiveKey:     "v1",
	})
	if err != nil {
		t.Fatal(err)
	}
	enc, err := c.Encrypt([]byte("super-secret"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(enc, "env1:") {
		t.Fatalf("want env1 prefix, got %q", enc)
	}
	plain, err := c.Decrypt(enc)
	if err != nil {
		t.Fatal(err)
	}
	if string(plain) != "super-secret" {
		t.Fatalf("plain = %q", plain)
	}
}

func TestDecryptLegacyV1WithEnvelopeCipher(t *testing.T) {
	kek, err := NewLocalKEKProvider(testKey(1))
	if err != nil {
		t.Fatal(err)
	}
	legacy, err := New(Config{
		Keys:          map[string][]byte{"v1": testKey(1)},
		ActiveKey:     "v1",
		BlindIndexKey: testBlind(),
	})
	if err != nil {
		t.Fatal(err)
	}
	enc, err := legacy.Encrypt([]byte("old-secret"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(enc, "v1:") {
		t.Fatalf("legacy encrypt should be v1, got %q", enc)
	}
	modern, err := New(Config{
		Keys:          map[string][]byte{"v1": testKey(1)},
		ActiveKey:     "v1",
		BlindIndexKey: testBlind(),
		KeyProvider:   kek,
	})
	if err != nil {
		t.Fatal(err)
	}
	plain, err := modern.Decrypt(enc)
	if err != nil {
		t.Fatal(err)
	}
	if string(plain) != "old-secret" {
		t.Fatalf("plain = %q", plain)
	}
}

func TestLocalKEKProviderRejectsBadSize(t *testing.T) {
	if _, err := NewLocalKEKProvider([]byte("short")); err == nil {
		t.Fatal("expected error")
	}
}

func TestEnvelopePayloadCodec(t *testing.T) {
	edek := bytes.Repeat([]byte{1}, 44)
	nonce := bytes.Repeat([]byte{2}, nonceSize)
	ct := []byte("cipher")
	body := encodeEnvelopePayload(edek, nonce, ct)
	gotEdek, gotNonce, gotCT, err := decodeEnvelopePayload(body)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(gotEdek, edek) || !bytes.Equal(gotNonce, nonce) || !bytes.Equal(gotCT, ct) {
		t.Fatal("roundtrip mismatch")
	}
}
