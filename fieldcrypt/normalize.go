package fieldcrypt

import "github.com/andywang2011/go-crypto/field"

// NormalizeEmail trims space and lowercases an email address.
//
// Deprecated: use github.com/andywang2011/go-crypto/field.NormalizeEmail.
func NormalizeEmail(email string) string {
	return field.NormalizeEmail(email)
}

// NormalizePhoneE164 keeps digits and an optional leading '+' for E.164-style phones.
//
// Deprecated: use github.com/andywang2011/go-crypto/field.NormalizePhoneE164.
func NormalizePhoneE164(phone string) string {
	return field.NormalizePhoneE164(phone)
}
