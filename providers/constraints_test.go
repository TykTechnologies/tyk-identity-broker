package providers

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCheckEmailDomain(t *testing.T) {
	cases := []struct {
		email   string
		wantErr bool
	}{
		{"user@example.com", false},
		{"USER@Example.Com", false},
		{"user@notexample.com", true},
		{"user@eu.example.com", true},
		{"userexample.com", true},
		{"", true},
		{"a@evil.com b@example.com", true},
		{"a@evil.com@example.com", true},
		{"user@example.com\n", true},
		// The Kelvin sign folds onto "k" under strings.EqualFold.
		{"user@\u212aexample.com", true},
	}
	for _, tc := range cases {
		err := checkEmailDomain(tc.email, "example.com")
		assert.Equal(t, tc.wantErr, err != nil, "%q", tc.email)
	}
}

// Both SAML and social profiles share this check, so a domain stored as
// "@example.com" must keep working for both, and an empty one refuses everyone.
func TestCheckEmailDomainProfileDomainForms(t *testing.T) {
	assert.NoError(t, checkEmailDomain("user@example.com", "@example.com"))
	assert.NoError(t, checkEmailDomain("user@example.com", " example.com "))
	assert.Error(t, checkEmailDomain("user@example.com", "@"))
	assert.Error(t, checkEmailDomain("user@example.com", "  "))
}
