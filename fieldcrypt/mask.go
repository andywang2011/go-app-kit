package fieldcrypt

import "github.com/andywang2011/go-crypto/field"

// MaskEmail masks an email address for API responses.
//
// Deprecated: use github.com/andywang2011/go-crypto/field.MaskEmail.
func MaskEmail(email string) string {
	return field.MaskEmail(email)
}

// MaskPhone masks a phone number for API responses.
//
// Deprecated: use github.com/andywang2011/go-crypto/field.MaskPhone.
func MaskPhone(phone string) string {
	return field.MaskPhone(phone)
}
