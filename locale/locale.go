package locale

import (
	"cmp"
	"context"
	"slices"
	"strconv"
	"strings"
)

type ctxKey struct{}

// DefaultLocale is returned when the context has no locale and when
// ParseAcceptLanguage finds no supported tag.
const DefaultLocale = "en"

// DefaultSupported is the built-in list of language tags recognised by
// ParseAcceptLanguage when no custom list is supplied.
var DefaultSupported = []string{"en", "zh", "ja", "ko"}

// WithLocale returns a child context carrying locale (empty → DefaultLocale).
func WithLocale(ctx context.Context, locale string) context.Context {
	if locale == "" {
		locale = DefaultLocale
	}
	return context.WithValue(ctx, ctxKey{}, locale)
}

// FromContext returns the locale stored by WithLocale, or DefaultLocale.
func FromContext(ctx context.Context) string {
	if ctx == nil {
		return DefaultLocale
	}
	if v, ok := ctx.Value(ctxKey{}).(string); ok && v != "" {
		return v
	}
	return DefaultLocale
}

// ParseAcceptLanguage returns the supported language tag with the highest q in an
// Accept-Language header (or bare language code). Matching is case-insensitive
// on the primary subtag (e.g. "zh-CN" → "zh"). When supported is empty,
// DefaultSupported is used. Fallback is DefaultLocale.
func ParseAcceptLanguage(header string, supported ...string) string {
	tags := supported
	if len(tags) == 0 {
		tags = DefaultSupported
	}
	set := make(map[string]string, len(tags))
	for _, t := range tags {
		t = strings.TrimSpace(t)
		if t == "" {
			continue
		}
		set[strings.ToLower(t)] = t
	}
	if len(set) == 0 {
		return DefaultLocale
	}

	for _, part := range byQuality(header) {
		primary := part
		if i := strings.IndexByte(part, '-'); i >= 0 {
			primary = part[:i]
		}
		if tag, ok := set[strings.ToLower(part)]; ok {
			return tag
		}
		if tag, ok := set[strings.ToLower(primary)]; ok {
			return tag
		}
	}
	return DefaultLocale
}

// byQuality lists the header's tags by descending q, keeping header order for
// ties. Tags with q=0 or an unreadable q are dropped.
func byQuality(header string) []string {
	type weighted struct {
		tag string
		q   float64
	}
	var tags []weighted
	for _, part := range strings.Split(header, ",") {
		tag, params, _ := strings.Cut(part, ";")
		q := 1.0
		if v, ok := strings.CutPrefix(strings.TrimSpace(params), "q="); ok {
			parsed, err := strconv.ParseFloat(strings.TrimSpace(v), 64)
			if err != nil {
				continue
			}
			q = parsed
		}
		if tag = strings.TrimSpace(tag); tag != "" && q > 0 {
			tags = append(tags, weighted{tag, q})
		}
	}
	slices.SortStableFunc(tags, func(a, b weighted) int { return cmp.Compare(b.q, a.q) })
	out := make([]string, len(tags))
	for i, t := range tags {
		out[i] = t.tag
	}
	return out
}
