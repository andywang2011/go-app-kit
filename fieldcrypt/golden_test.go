package fieldcrypt

import (
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

type goldenVector struct {
	Name       string `json:"name"`
	PlainHex   string `json:"plain_hex"`
	Ciphertext string `json:"ciphertext"`
	Mode       string `json:"mode"`
}

type goldenBlind struct {
	Normalized string `json:"normalized"`
	Index      string `json:"index"`
}

type goldenFile struct {
	Keys          map[string]string `json:"keys_hex"`
	ActiveKey     string            `json:"active_key"`
	BlindIndexKey string            `json:"blind_index_key_hex"`
	KEK           string            `json:"kek_hex"`
	Vectors       []goldenVector    `json:"vectors"`
	Blind         []goldenBlind     `json:"blind"`
}

func TestGoldenVectors(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("testdata", "golden.json"))
	if err != nil {
		t.Fatal(err)
	}
	var gf goldenFile
	if err := json.Unmarshal(raw, &gf); err != nil {
		t.Fatal(err)
	}
	keys := make(map[string][]byte, len(gf.Keys))
	for ver, hx := range gf.Keys {
		k, err := hex.DecodeString(hx)
		if err != nil {
			t.Fatal(err)
		}
		keys[ver] = k
	}
	bik, err := hex.DecodeString(gf.BlindIndexKey)
	if err != nil {
		t.Fatal(err)
	}
	kekBytes, err := hex.DecodeString(gf.KEK)
	if err != nil {
		t.Fatal(err)
	}
	kek, err := NewLocalKEKProvider(kekBytes)
	if err != nil {
		t.Fatal(err)
	}
	cV1 := mustNew(t, Config{
		Keys:          keys,
		ActiveKey:     gf.ActiveKey,
		BlindIndexKey: bik,
	})
	cEnv := mustNew(t, Config{
		Keys:          keys,
		ActiveKey:     gf.ActiveKey,
		BlindIndexKey: bik,
		KeyProvider:   kek,
	})
	for _, v := range gf.Vectors {
		var c Cipher
		if v.Mode == "env1" {
			c = cEnv
		} else {
			c = cV1
		}
		got, err := c.Decrypt(v.Ciphertext)
		if err != nil {
			t.Fatalf("%s decrypt: %v", v.Name, err)
		}
		if hex.EncodeToString(got) != v.PlainHex {
			t.Fatalf("%s: plain mismatch", v.Name)
		}
	}
	for _, b := range gf.Blind {
		if got := cV1.BlindIndex(b.Normalized); got != b.Index {
			t.Fatalf("blind %q = %q want %q", b.Normalized, got, b.Index)
		}
	}
}
