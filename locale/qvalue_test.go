package locale

import "testing"

// I18-001: the highest q wins; q=0 means "not acceptable".
func TestParseAcceptLanguageHonoursQ(t *testing.T) {
	for header, want := range map[string]string{
		"en;q=0.1, zh;q=0.9":    "zh",
		"zh;q=0.5, en":          "en",
		"zh;q=0, en;q=0.2":      "en",
		"zh;q=0.8, en;q=0.8":    "zh",
		"zh;q=bogus, en;q=0.1 ": "en",
	} {
		if got := ParseAcceptLanguage(header, "en", "zh"); got != want {
			t.Errorf("%q = %q, want %q", header, got, want)
		}
	}
}
