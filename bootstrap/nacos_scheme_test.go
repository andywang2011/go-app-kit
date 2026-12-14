package bootstrap

import "testing"

// Plain http to Nacos is allowed (internal networks) but always warned about.
func TestPlaintextNacosWarning(t *testing.T) {
	for scheme, want := range map[string]bool{"http": true, "HTTP": true, "https": false, "": false} {
		if got := plaintextNacos(scheme); got != want {
			t.Errorf("scheme=%q: %v, want %v", scheme, got, want)
		}
	}
}
