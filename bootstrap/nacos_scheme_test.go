package bootstrap

import "testing"

// S-063: plain http to Nacos in production is allowed (internal networks) but warned about.
func TestS063_PlaintextNacosWarning(t *testing.T) {
	cases := []struct {
		scheme, content string
		want            bool
	}{
		{"http", "app:\n  env: production\n", true},
		{"HTTP", "app:\n  env: production\n", true},
		{"https", "app:\n  env: production\n", false},
		{"", "app:\n  env: production\n", false},
		{"http", "app:\n  env: testing\n", false},
	}
	for _, c := range cases {
		if got := plaintextNacosInProduction(c.scheme, c.content); got != c.want {
			t.Errorf("scheme=%q content=%q: %v, want %v", c.scheme, c.content, got, c.want)
		}
	}
}
