// Package locale stores a BCP-47 language tag on context.Context and parses
// Accept-Language headers against a configurable supported-tag list.
//
// Default supported tags: en, zh, ja, ko. Fallback is "en".
package locale
