package idn

import (
	"unicode"

	"golang.org/x/net/idna"
)

func ConvertIDNtoASCII(domain string) (string, error) {
	return idna.ToASCII(domain)
}

// IsIDN reports whether the domain contains any non-ASCII character. ASCII
// domains (including dots, digits and hyphens) do not need conversion.
func IsIDN(domain string) bool {
	for _, r := range domain {
		if r > unicode.MaxASCII {
			return true
		}
	}
	return false
}
