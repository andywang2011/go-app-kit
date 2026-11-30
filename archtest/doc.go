// Package archtest provides reusable Go layering checks for demo-* services.
// Callers pass Options (module root, entry globs, forbidden import prefixes)
// and Run reports violations suitable for use from *_test.go.
//
// Inspired by demo-admin-api/internal/arch: entry packages must not import
// repository; service must not import gin; etc.
package archtest
