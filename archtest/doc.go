// Package archtest provides reusable Go layering checks for any Go service module.
// Callers pass Options (module root, entry globs, forbidden import prefixes)
// and Run reports violations suitable for use from *_test.go.
//
// DefaultServiceRules is a ready-made rule set for the common controller /
// service / repository / domain layout (service must not import gin,
// repository must not import service, and so on). Other layouts pass their own
// Rules.
package archtest
