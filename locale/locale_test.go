package locale

import (
	"context"
	"testing"
)

func TestWithFromContext(t *testing.T) {
	ctx := WithLocale(context.Background(), "zh")
	if got := FromContext(ctx); got != "zh" {
		t.Fatalf("FromContext: got %q", got)
	}
	if got := FromContext(context.Background()); got != DefaultLocale {
		t.Fatalf("empty context: got %q", got)
	}
	var nilCtx context.Context
	if got := FromContext(nilCtx); got != DefaultLocale {
		t.Fatalf("nil context: got %q", got)
	}
	if got := FromContext(WithLocale(context.Background(), "")); got != DefaultLocale {
		t.Fatalf("empty locale: got %q", got)
	}
}

func TestParseAcceptLanguage(t *testing.T) {
	cases := []struct {
		header string
		want   string
	}{
		{"", DefaultLocale},
		{"en", "en"},
		{"zh-CN,zh;q=0.9,en;q=0.8", "zh"},
		{"ja-JP,en;q=0.5", "ja"},
		{"ko-KR", "ko"},
		{"fr-FR,de;q=0.8", DefaultLocale},
		{"EN-US", "en"},
	}
	for _, tc := range cases {
		if got := ParseAcceptLanguage(tc.header); got != tc.want {
			t.Fatalf("ParseAcceptLanguage(%q)=%q want %q", tc.header, got, tc.want)
		}
	}
	if got := ParseAcceptLanguage("fr,de", "fr", "de"); got != "fr" {
		t.Fatalf("custom supported: got %q", got)
	}
}
